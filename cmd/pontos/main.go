package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"syscall"

	"github.com/EnochThurston42/Pontos/internal/agent"
	"github.com/EnochThurston42/Pontos/internal/builtin"
	"github.com/EnochThurston42/Pontos/internal/capability"
	"github.com/EnochThurston42/Pontos/internal/contextbudget"
	"github.com/EnochThurston42/Pontos/internal/memory"
	"github.com/EnochThurston42/Pontos/internal/model"
	"github.com/EnochThurston42/Pontos/internal/provider/openai"
	"github.com/EnochThurston42/Pontos/internal/terminal"
)

func main() {
	if len(os.Args) < 2 {
		terminal.PrintBanner(os.Stdout)
		fmt.Println("A local-first cognitive agent.")
		fmt.Println("Run \"pontos --help\" to see what I can do.")
		return
	}
	ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
	defer cancel()
	switch os.Args[1] {
	case "help", "--help", "-h":
		terminal.PrintBanner(os.Stdout)
		usage()
	case "memory":
		memoryCommand(ctx, os.Args[2:])
	case "ask":
		askCommand(ctx, os.Args[2:])
	case "model":
		modelCommand(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`Pontos — local-first cognitive agent

Usage:
  pontos ask [--model ID] [--base-url URL] [--context-limit TOKENS] QUESTION
  pontos memory retain --type fact|user|experience|inference --content TEXT [--source LABEL] [--confidence 0.8]
  pontos memory recall QUERY
  pontos model set-limits --provider NAME --model ID --input TOKENS [--output TOKENS] [--combined TOKENS]
  pontos model show --provider NAME --model ID

Environment:
  PONTOS_HOME             Data directory (default: ~/.pontos)
  PONTOS_BASE_URL         OpenAI-compatible API base URL
  PONTOS_API_PATH         API path (default: /chat/completions)
  PONTOS_MODEL            Default model ID
  PONTOS_API_KEY          Provider API key
  PONTOS_EXTRA_HEADERS    JSON object containing custom HTTP headers
  PONTOS_TOKEN_FIELD      max_tokens or max_completion_tokens
  PONTOS_CONTEXT_LIMIT    Conservative input limit (default: 32768)
  PONTOS_WORKING_BUDGET   Initial working context budget (default: 32768)
`)
}

func dataHome() (string,error) {
	home:=strings.TrimSpace(os.Getenv("PONTOS_HOME"))
	if home=="" { u,err:=os.UserHomeDir();if err!=nil{return "",err};home=filepath.Join(u,".pontos") }
	if err:=os.MkdirAll(home,0700);err!=nil{return "",err}
	return home,nil
}

func openStore(ctx context.Context) (*memory.Store, error) {
	home,err:=dataHome();if err!=nil{return nil,err}
	return memory.Open(ctx,filepath.Join(home,"pontos.db"))
}

func memoryCommand(ctx context.Context, args []string) {
	if len(args) == 0 { fatal("expected retain or recall") }
	switch args[0] {
	case "retain":
		fs := flag.NewFlagSet("memory retain", flag.ExitOnError)
		kind := fs.String("type", "fact", "memory type")
		content := fs.String("content", "", "memory content")
		source := fs.String("source", "manual", "evidence source")
		confidence := fs.Float64("confidence", 1, "confidence from 0 to 1")
		_ = fs.Parse(args[1:])
		kinds := map[string]memory.Kind{"fact": memory.KindWorldFact, "user": memory.KindUserFact, "experience": memory.KindExperience, "inference": memory.KindInference}
		k, ok := kinds[*kind]; if !ok { fatal("invalid memory type %q", *kind) }
		s, err := openStore(ctx); if err != nil { fatal("open memory: %v", err) }; defer s.Close()
		id, err := s.Retain(ctx, memory.Memory{Kind:k, Content:*content, Source:*source, Confidence:*confidence})
		if err != nil { fatal("retain: %v", err) }
		fmt.Printf("Retained memory #%d\n", id)
	case "recall":
		q := strings.Join(args[1:], " ")
		s, err := openStore(ctx); if err != nil { fatal("open memory: %v", err) }; defer s.Close()
		items, err := s.Recall(ctx, q, 10); if err != nil { fatal("recall: %v", err) }
		if len(items)==0 { fmt.Println("No matching memories."); return }
		for _, m := range items { fmt.Printf("#%d [%s] confidence=%.2f source=%s %s\n", m.ID,m.Kind,m.Confidence,m.Source,m.Content) }
	default: fatal("unknown memory command %q", args[0])
	}
}
func fatal(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...); os.Exit(1) }

func askCommand(ctx context.Context, args []string) {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	modelID := fs.String("model", os.Getenv("PONTOS_MODEL"), "model ID")
	baseURL := fs.String("base-url", envOr("PONTOS_BASE_URL", "https://api.openai.com/v1"), "OpenAI-compatible API base URL")
	contextLimit := fs.Int("context-limit", envInt("PONTOS_CONTEXT_LIMIT", 32768), "input context limit or conservative fallback")
	maxOutput := fs.Int("max-output", envInt("PONTOS_MAX_OUTPUT", 2048), "maximum generated tokens")
	_ = fs.Parse(args)
	contextFlagSet:=false
	fs.Visit(func(f *flag.Flag){if f.Name=="context-limit"{contextFlagSet=true}})
	task := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if task == "" { fatal("ask requires a question") }
	if strings.TrimSpace(*modelID) == "" { fatal("set PONTOS_MODEL or pass --model MODEL") }
	if *contextLimit < 2048 { fatal("context limit must be at least 2048 tokens") }
	if *maxOutput < 1 { fatal("max-output must be positive") }
	headers,err:=extraHeaders();if err!=nil{fatal("parse PONTOS_EXTRA_HEADERS: %v",err)}
	provider, err := openai.New(openai.Config{BaseURL:*baseURL,APIPath:envOr("PONTOS_API_PATH","/chat/completions"),APIKey:os.Getenv("PONTOS_API_KEY"),Organization:os.Getenv("PONTOS_ORGANIZATION"),TokenField:envOr("PONTOS_TOKEN_FIELD","max_tokens"),Timeout:time.Duration(envInt("PONTOS_TIMEOUT_SECONDS",90))*time.Second,ExtraHeaders:headers})
	if err != nil { fatal("configure provider: %v", err) }
	store, err := openStore(ctx)
	if err != nil { fatal("open memory: %v", err) }
	defer store.Close()
	registry:=capability.New()
	if err:=builtin.RegisterMemoryTools(registry,store);err!=nil{fatal("register built-in capabilities: %v",err)}
	if err:=registry.SetPermission("memory:read",true);err!=nil{fatal("grant local memory read: %v",err)}
	home,err:=dataHome();if err!=nil{fatal("resolve data directory: %v",err)}
	profiles:=model.ProfileStore{Path:filepath.Join(home,"models.json")}
	profile,profileFound,err:=profiles.Get("openai-compatible",*modelID);if err!=nil{fatal("load model profile: %v",err)}
	inputLimit:=*contextLimit
	if profileFound { inputLimit=profile.InputLimit }
	if os.Getenv("PONTOS_CONTEXT_LIMIT")!="" { inputLimit=envInt("PONTOS_CONTEXT_LIMIT",inputLimit) }
	if contextFlagSet { inputLimit=*contextLimit }
	outputLimit:=envInt("PONTOS_OUTPUT_LIMIT",*maxOutput)
	combinedLimit:=0
	if profileFound {
		if profile.OutputLimit>0 && os.Getenv("PONTOS_OUTPUT_LIMIT")=="" { outputLimit=profile.OutputLimit }
		combinedLimit=profile.CombinedLimit
	}
	workingBudget:=envInt("PONTOS_WORKING_BUDGET",32768)
	if profileFound && profile.WorkingBudget>0 && os.Getenv("PONTOS_WORKING_BUDGET")=="" { workingBudget=profile.WorkingBudget }
	known:=(profileFound && profile.MetadataSource!="estimated")||os.Getenv("PONTOS_CONTEXT_LIMIT")!=""||contextFlagSet
	worker, err := agent.New(provider, store, agent.Config{
		Model:*modelID,
		Limits:contextbudget.Limits{InputTokens:inputLimit,OutputTokens:outputLimit,CombinedTokens:combinedLimit,Known:known},
		Budget:contextbudget.Policy{InitialTokens:workingBudget,MaximumTokens:envInt("PONTOS_MAX_WORKING_BUDGET",256000),OutputReserve:*maxOutput,ProtocolOverhead:1024,SafetyMargin:1024},
		MaxOutputTokens:*maxOutput,
		Capabilities:registry,
	})
	if err != nil { fatal("initialize agent: %v", err) }
	result, err := worker.Run(ctx, task)
	if err != nil { fatal("%v", err) }
	fmt.Println(result.Response.Text)
	if result.Response.Usage.InputTokens>0 {
		next:=contextbudget.Adjust(result.Context.WorkingBudget,2048,envInt("PONTOS_MAX_WORKING_BUDGET",256000),result.Response.Usage.InputTokens,false)
		source:="estimated"
		if profileFound { source=profile.MetadataSource }
		_ = profiles.Put(model.Profile{Provider:"openai-compatible",Model:*modelID,InputLimit:inputLimit,OutputLimit:outputLimit,CombinedLimit:combinedLimit,WorkingBudget:next,MetadataSource:source})
	}
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" { return value }
	return fallback
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" { return fallback }
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 { return fallback }
	return parsed
}

func modelCommand(args []string) {
	if len(args)==0 { fatal("expected set-limits or show") }
	fs:=flag.NewFlagSet("model "+args[0],flag.ExitOnError)
	provider:=fs.String("provider","openai-compatible","provider profile name")
	modelID:=fs.String("model","","model ID")
	input:=fs.Int("input",0,"maximum input tokens")
	output:=fs.Int("output",0,"maximum output tokens")
	combined:=fs.Int("combined",0,"combined input/output token ceiling")
	_ = fs.Parse(args[1:])
	home,err:=dataHome();if err!=nil{fatal("resolve data directory: %v",err)}
	store:=model.ProfileStore{Path:filepath.Join(home,"models.json")}
	switch args[0] {
	case "set-limits":
		if err:=store.Put(model.Profile{Provider:*provider,Model:*modelID,InputLimit:*input,OutputLimit:*output,CombinedLimit:*combined,MetadataSource:string(model.SourceUserOverride)});err!=nil{fatal("save model limits: %v",err)}
		fmt.Printf("Saved context limits for %s/%s.\n",*provider,*modelID)
	case "show":
		p,ok,err:=store.Get(*provider,*modelID);if err!=nil{fatal("read model profile: %v",err)}
		if !ok { fmt.Println("No model profile saved; Pontos will use its conservative fallback.");return }
		fmt.Printf("Provider: %s\nModel: %s\nInput limit: %d\nOutput limit: %d\nCombined limit: %d\nWorking budget: %d\nMetadata source: %s\n",p.Provider,p.Model,p.InputLimit,p.OutputLimit,p.CombinedLimit,p.WorkingBudget,p.MetadataSource)
	default: fatal("unknown model command %q",args[0])
	}
}

func extraHeaders()(map[string]string,error){
	raw:=strings.TrimSpace(os.Getenv("PONTOS_EXTRA_HEADERS"))
	if raw==""{return nil,nil}
	var headers map[string]string
	if err:=json.Unmarshal([]byte(raw),&headers);err!=nil{return nil,err}
	for key:=range headers{if strings.TrimSpace(key)==""{return nil,fmt.Errorf("header name is empty")}}
	return headers,nil
}
