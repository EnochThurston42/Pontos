package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/EnochThurston42/Pontos/internal/agent"
	"github.com/EnochThurston42/Pontos/internal/contextbudget"
	"github.com/EnochThurston42/Pontos/internal/memory"
	"github.com/EnochThurston42/Pontos/internal/provider/openai"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "help", "--help", "-h":
		usage()
	case "memory":
		memoryCommand(ctx, os.Args[2:])
	case "ask":
		askCommand(ctx, os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`Pontos — local-first cognitive agent

Usage:
  pontos memory retain --type fact|user|experience|inference --content TEXT [--source LABEL] [--confidence 0.8]
  pontos memory recall QUERY

Environment:
  PONTOS_HOME  Data directory (default: ~/.pontos)
`)
}

func openStore(ctx context.Context) (*memory.Store, error) {
	home := os.Getenv("PONTOS_HOME")
	if home == "" {
		u, err := os.UserHomeDir()
		if err != nil { return nil, err }
		home = filepath.Join(u, ".pontos")
	}
	if err := os.MkdirAll(home, 0700); err != nil { return nil, err }
	return memory.Open(ctx, filepath.Join(home, "pontos.db"))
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
	task := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if task == "" { fatal("ask requires a question") }
	if strings.TrimSpace(*modelID) == "" { fatal("set PONTOS_MODEL or pass --model MODEL") }
	if *contextLimit < 2048 { fatal("context limit must be at least 2048 tokens") }
	provider, err := openai.New(openai.Config{BaseURL:*baseURL, APIKey:os.Getenv("PONTOS_API_KEY")})
	if err != nil { fatal("configure provider: %v", err) }
	store, err := openStore(ctx)
	if err != nil { fatal("open memory: %v", err) }
	defer store.Close()
	outputLimit := envInt("PONTOS_OUTPUT_LIMIT", *maxOutput)
	known := os.Getenv("PONTOS_CONTEXT_LIMIT") != "" || *contextLimit != 32768
	worker, err := agent.New(provider, store, agent.Config{
		Model:*modelID,
		Limits:contextbudget.Limits{InputTokens:*contextLimit, OutputTokens:outputLimit, Known:known},
		Budget:contextbudget.Policy{InitialTokens:envInt("PONTOS_WORKING_BUDGET",32768), MaximumTokens:envInt("PONTOS_MAX_WORKING_BUDGET",256000), OutputReserve:*maxOutput, ProtocolOverhead:1024, SafetyMargin:1024},
		MaxOutputTokens:*maxOutput,
	})
	if err != nil { fatal("initialize agent: %v", err) }
	result, err := worker.Run(ctx, task)
	if err != nil { fatal("%v", err) }
	fmt.Println(result.Response.Text)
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
