package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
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
	if m.Confidence==0 && m.Kind!=KindInference {m.Confidence=1}
	if m.Confidence<0||m.Confidence>1{return 0,errors.New("confidence must be between 0 and 1")}
	if m.RecordedAt.IsZero(){m.RecordedAt=time.Now().UTC()}
	var vf,vu any
	if m.ValidFrom!=nil{vf=m.ValidFrom.UTC().Format(time.RFC3339Nano)}
	if m.ValidUntil!=nil{vu=m.ValidUntil.UTC().Format(time.RFC3339Nano)}
	res,err:=s.db.ExecContext(ctx,`INSERT INTO memories(kind,content,source,confidence,recorded_at,valid_from,valid_until) VALUES(?,?,?,?,?,?,?)`,m.Kind,m.Content,m.Source,m.Confidence,m.RecordedAt.UTC().Format(time.RFC3339Nano),vf,vu)
	if err!=nil{return 0,fmt.Errorf("retain memory: %w",err)};return res.LastInsertId()
}
// Recall is intentionally lexical and transparent; ranking can be expanded without hiding signals.
func(s *Store)Recall(ctx context.Context,q string,limit int)([]Memory,error){
	q=strings.TrimSpace(q);if q==""{return nil,errors.New("query is empty")};if limit<1||limit>100{limit=10}
	terms:=strings.Fields(q);clauses:=make([]string,0,len(terms));args:=make([]any,0,len(terms)+1)
	for _,t:=range terms{clauses=append(clauses,"LOWER(content) LIKE ?");args=append(args,"%"+strings.ToLower(t)+"%")}
	args=append(args,limit)
	rows,err:=s.db.QueryContext(ctx,`SELECT id,kind,content,source,confidence,recorded_at,valid_from,valid_until FROM memories WHERE `+strings.Join(clauses," OR ")+` ORDER BY recorded_at DESC LIMIT ?`,args...)
	if err!=nil{return nil,fmt.Errorf("recall: %w",err)};defer rows.Close()
	var out []Memory
	for rows.Next(){var m Memory;var k,ts string;var vf,vu sql.NullString
		if err:=rows.Scan(&m.ID,&k,&m.Content,&m.Source,&m.Confidence,&ts,&vf,&vu);err!=nil{return nil,err}
		m.Kind=Kind(k);m.RecordedAt,_=time.Parse(time.RFC3339Nano,ts)
		if vf.Valid{t,e:=time.Parse(time.RFC3339Nano,vf.String);if e==nil{m.ValidFrom=&t}}
		if vu.Valid{t,e:=time.Parse(time.RFC3339Nano,vu.String);if e==nil{m.ValidUntil=&t}}
		out=append(out,m)
	};return out,rows.Err()
}
