package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/EnochThurston42/Pontos/internal/memory"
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
