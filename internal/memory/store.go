package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"time"

	_ "modernc.org/sqlite"
)

type Kind string
const (
	KindWorldFact Kind = "world"
	KindUserFact Kind = "user"
	KindExperience Kind = "experience"
	KindInference Kind = "inference"
)

type Memory struct {
	ID int64
	Kind Kind
	Content string
	Source string
	Confidence float64
	RecordedAt time.Time
	ValidFrom *time.Time
	ValidUntil *time.Time
}
type Store struct { db *sql.DB }

func Open(ctx context.Context, path string) (*Store,error) {
	if strings.TrimSpace(path)=="" { return nil, errors.New("database path is empty") }
	if path != ":memory:" { path = filepath.Clean(path) }
	db,err:=sql.Open("sqlite",path); if err!=nil{return nil,fmt.Errorf("open sqlite: %w",err)}
	db.SetMaxOpenConns(1)
	if _,err=db.ExecContext(ctx,"PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;");err!=nil{db.Close();return nil,fmt.Errorf("configure sqlite: %w",err)}
	s:=&Store{db:db}; if err=s.migrate(ctx);err!=nil{db.Close();return nil,err};return s,nil
}
func(s *Store)Close()error{return s.db.Close()}
func(s *Store)migrate(ctx context.Context)error{
	const schema=`
CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS memories(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 kind TEXT NOT NULL CHECK(kind IN ('world','user','experience','inference')),
 content TEXT NOT NULL CHECK(length(trim(content))>0),
 source TEXT NOT NULL DEFAULT 'unspecified',
 confidence REAL NOT NULL CHECK(confidence>=0 AND confidence<=1),
 recorded_at TEXT NOT NULL,
 valid_from TEXT,
 valid_until TEXT,
 superseded_by INTEGER REFERENCES memories(id)
);
CREATE INDEX IF NOT EXISTS memories_recorded_idx ON memories(recorded_at DESC);
CREATE INDEX IF NOT EXISTS memories_kind_idx ON memories(kind);
CREATE TABLE IF NOT EXISTS entities(id INTEGER PRIMARY KEY AUTOINCREMENT, canonical_name TEXT NOT NULL UNIQUE, entity_type TEXT NOT NULL DEFAULT 'concept');
CREATE TABLE IF NOT EXISTS memory_entities(memory_id INTEGER NOT NULL REFERENCES memories(id) ON DELETE CASCADE, entity_id INTEGER NOT NULL REFERENCES entities(id) ON DELETE CASCADE, PRIMARY KEY(memory_id,entity_id));
CREATE TABLE IF NOT EXISTS relations(id INTEGER PRIMARY KEY AUTOINCREMENT, subject_entity_id INTEGER NOT NULL REFERENCES entities(id), predicate TEXT NOT NULL, object_entity_id INTEGER NOT NULL REFERENCES entities(id), source_memory_id INTEGER REFERENCES memories(id), confidence REAL NOT NULL CHECK(confidence>=0 AND confidence<=1), recorded_at TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS relations_subject_idx ON relations(subject_entity_id);
CREATE INDEX IF NOT EXISTS relations_object_idx ON relations(object_entity_id);
INSERT OR IGNORE INTO schema_migrations(version,applied_at) VALUES(1,CURRENT_TIMESTAMP);
`
	_,err:=s.db.ExecContext(ctx,schema);if err!=nil{return fmt.Errorf("migrate memory: %w",err)};return nil
}
func(s *Store)Retain(ctx context.Context,m Memory)(int64,error){
	m.Content=strings.TrimSpace(m.Content);if m.Content==""{return 0,errors.New("memory content is empty")}
	if m.Kind==""{m.Kind=KindWorldFact}
	switch m.Kind{case KindWorldFact,KindUserFact,KindExperience,KindInference:default:return 0,fmt.Errorf("unsupported memory kind %q",m.Kind)}
	if strings.TrimSpace(m.Source)==""{m.Source="unspecified"}
	if math.IsNaN(m.Confidence)||math.IsInf(m.Confidence,0)||m.Confidence<0||m.Confidence>1{return 0,errors.New("confidence must be a finite number between 0 and 1")}
	if m.ValidFrom!=nil&&m.ValidUntil!=nil&&m.ValidUntil.Before(*m.ValidFrom){return 0,errors.New("valid-until cannot be before valid-from")}
	if m.RecordedAt.IsZero(){m.RecordedAt=time.Now().UTC()}
	var vf,vu any
	if m.ValidFrom!=nil{vf=m.ValidFrom.UTC().Format(time.RFC3339Nano)}
	if m.ValidUntil!=nil{vu=m.ValidUntil.UTC().Format(time.RFC3339Nano)}
	res,err:=s.db.ExecContext(ctx,`INSERT INTO memories(kind,content,source,confidence,recorded_at,valid_from,valid_until) VALUES(?,?,?,?,?,?,?)`,m.Kind,m.Content,m.Source,m.Confidence,m.RecordedAt.UTC().Format(time.RFC3339Nano),vf,vu)
	if err!=nil{return 0,fmt.Errorf("retain memory: %w",err)};return res.LastInsertId()
}
// Recall is intentionally lexical and transparent; ranking can be expanded without hiding signals.
func(s *Store)Recall(ctx context.Context,q string,limit int)([]Memory,error){
	q=strings.TrimSpace(q)
	if q==""{return nil,errors.New("query is empty")}
	if limit<1||limit>100{limit=10}
	terms:=searchTerms(q)
	if len(terms)==0{return nil,errors.New("query contains no searchable terms")}
	clauses:=make([]string,0,len(terms))
	args:=make([]any,0,len(terms)+1)
	for _,term:=range terms{clauses=append(clauses,"LOWER(content) LIKE ?");args=append(args,"%"+term+"%")}
	candidateLimit:=limit*20
	if candidateLimit>500{candidateLimit=500}
	args=append(args,candidateLimit)
	rows,err:=s.db.QueryContext(ctx,`SELECT id,kind,content,source,confidence,recorded_at,valid_from,valid_until FROM memories WHERE `+strings.Join(clauses," OR ")+` ORDER BY recorded_at DESC LIMIT ?`,args...)
	if err!=nil{return nil,fmt.Errorf("recall: %w",err)}
	defer rows.Close()
	type candidate struct{memory Memory;score float64}
	var ranked []candidate
	now:=time.Now().UTC()
	for rows.Next(){
		var m Memory
		var kind,recorded string
		var validFrom,validUntil sql.NullString
		if err:=rows.Scan(&m.ID,&kind,&m.Content,&m.Source,&m.Confidence,&recorded,&validFrom,&validUntil);err!=nil{return nil,err}
		m.Kind=Kind(kind)
		m.RecordedAt,_=time.Parse(time.RFC3339Nano,recorded)
		if validFrom.Valid{if parsed,e:=time.Parse(time.RFC3339Nano,validFrom.String);e==nil{m.ValidFrom=&parsed}}
		if validUntil.Valid{if parsed,e:=time.Parse(time.RFC3339Nano,validUntil.String);e==nil{m.ValidUntil=&parsed}}
		score:=memoryRelevance(q,terms,m,now)
		if score>0{ranked=append(ranked,candidate{memory:m,score:score})}
	}
	if err:=rows.Err();err!=nil{return nil,err}
	if err:=rows.Close();err!=nil{return nil,err}

	// Resolve query terms to entities, then use a bounded graph walk to add
	// connected memories that have no lexical overlap with the query.
	positions:=make(map[int64]int,len(ranked))
	for i:=range ranked { positions[ranked[i].memory.ID]=i }
	graphScores:=make(map[int64]float64)
	for _,term:=range terms {
		entityRows,queryErr:=s.db.QueryContext(ctx,"SELECT canonical_name FROM entities WHERE canonical_name LIKE ? ORDER BY length(canonical_name) LIMIT 8","%"+term+"%")
		if queryErr!=nil{return nil,fmt.Errorf("resolve recall entities: %w",queryErr)}
		var names []string
		for entityRows.Next() {
			var name string
			if scanErr:=entityRows.Scan(&name);scanErr!=nil{entityRows.Close();return nil,scanErr}
			names=append(names,name)
		}
		if queryErr=entityRows.Err();queryErr!=nil{entityRows.Close();return nil,queryErr}
		entityRows.Close()
		for _,name:=range names {
			related,relatedErr:=s.Related(ctx,name,2,candidateLimit)
			if relatedErr!=nil{return nil,fmt.Errorf("graph recall for %q: %w",name,relatedErr)}
			for _,item:=range related {
				graphScores[item.ID]+=1.5
				if _,exists:=positions[item.ID];!exists {
					positions[item.ID]=len(ranked)
					ageDays:=now.Sub(item.RecordedAt).Hours()/24
					if ageDays<0{ageDays=0}
					base:=2.0+item.Confidence*2+0.5/(1+ageDays/60)
					ranked=append(ranked,candidate{memory:item,score:base})
				}
			}
		}
	}
	for id,boost:=range graphScores { if index,exists:=positions[id];exists { ranked[index].score+=boost } }
	sort.SliceStable(ranked,func(i,j int)bool{
		if ranked[i].score==ranked[j].score{return ranked[i].memory.RecordedAt.After(ranked[j].memory.RecordedAt)}
		return ranked[i].score>ranked[j].score
	})
	if len(ranked)>limit{ranked=ranked[:limit]}
	out:=make([]Memory,0,len(ranked))
	for _,item:=range ranked{out=append(out,item.memory)}
	return out,nil
}

func searchTerms(query string)[]string{
	stop:=map[string]bool{"the":true,"and":true,"for":true,"with":true,"that":true,"this":true,"from":true,"into":true,"about":true,"what":true,"when":true,"where":true,"how":true,"why":true,"are":true,"was":true,"were":true,"you":true,"your":true}
	seen:=map[string]bool{}
	var terms []string
	for _,raw:=range strings.Fields(strings.ToLower(query)){
		term:=strings.TrimFunc(raw,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsNumber(r)})
		if len([]rune(term))<2||stop[term]||seen[term]{continue}
		seen[term]=true
		terms=append(terms,term)
	}
	return terms
}

func memoryRelevance(query string,terms []string,m Memory,now time.Time)float64{
	content:=strings.ToLower(m.Content)
	wordSet:=map[string]bool{}
	for _,word:=range strings.Fields(content){
		word=strings.TrimFunc(word,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsNumber(r)})
		wordSet[word]=true
	}
	matches:=0
	for _,term:=range terms{
		if wordSet[term]{matches++;continue}
		if strings.Contains(content,term){matches++}
	}
	if matches==0{return 0}
	score:=float64(matches)*10 + m.Confidence*2
	if strings.Contains(content,strings.ToLower(strings.TrimSpace(query))){score+=3}
	if !m.RecordedAt.IsZero(){
		ageDays:=now.Sub(m.RecordedAt).Hours()/24
		if ageDays<0{ageDays=0}
		score+=0.5/(1+ageDays/60)
	}
	if m.ValidFrom!=nil&&now.Before(*m.ValidFrom){score-=1}
	if m.ValidUntil!=nil&&now.After(*m.ValidUntil){score-=0.5}
	return score
}
