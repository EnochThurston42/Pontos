package builtin

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/EnochThurston42/Pontos/internal/capability"
	"github.com/EnochThurston42/Pontos/internal/memory"
)

type memoryReader interface {
	Recall(context.Context,string,int)([]memory.Memory,error)
}

func RegisterMemoryTools(registry *capability.Registry, store memoryReader) error {
	if registry==nil||store==nil{return errors.New("capability registry and memory store are required")}
	schema:=json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","minLength":1},"limit":{"type":"integer","minimum":1,"maximum":20}},"required":["query"],"additionalProperties":false}`)
	return registry.Register(capability.Spec{
		Name:"memory_recall",
		Description:"Search Pontos' local memories for evidence relevant to a query.",
		Version:"1",
		Timeout:5*time.Second,
		Enabled:true,
		Permissions:[]string{"memory:read"},
		InputSchema:schema,
		Run:func(ctx context.Context,input []byte)([]byte,error){
			var args struct{Query string `json:"query"`;Limit int `json:"limit"`}
			decoder:=json.NewDecoder(strings.NewReader(string(input)));decoder.DisallowUnknownFields()
			if err:=decoder.Decode(&args);err!=nil{return nil,err}
			args.Query=strings.TrimSpace(args.Query)
			if args.Query==""{return nil,errors.New("query is required")}
			if args.Limit==0{args.Limit=5}
			if args.Limit<1||args.Limit>20{return nil,errors.New("limit must be between 1 and 20")}
			items,err:=store.Recall(ctx,args.Query,args.Limit);if err!=nil{return nil,err}
			type record struct{ID int64 `json:"id"`;Kind memory.Kind `json:"kind"`;Content string `json:"content"`;Source string `json:"source"`;Confidence float64 `json:"confidence"`}
			out:=make([]record,0,len(items))
			for _,item:=range items{out=append(out,record{item.ID,item.Kind,item.Content,item.Source,item.Confidence})}
			return json.Marshal(out)
		},
	})
}
