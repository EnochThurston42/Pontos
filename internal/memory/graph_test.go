package memory

import (
	"context"
	"path/filepath"
	"testing"
)

func TestEntityLinksAndBoundedGraphRecall(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "graph.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	aliceMemory, err := store.Retain(ctx, Memory{Kind: KindWorldFact, Content: "Alice works as an engineer", Source: "profile", Confidence: .9})
	if err != nil {
		t.Fatal(err)
	}
	orgMemory, err := store.Retain(ctx, Memory{Kind: KindWorldFact, Content: "Acme builds solar controllers", Source: "company-note", Confidence: .8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.AttachEntity(ctx, aliceMemory, "Alice", "person"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AttachEntity(ctx, orgMemory, "Acme", "organization"); err != nil {
		t.Fatal(err)
	}
	if err := store.AddRelation(ctx, "Alice", "works_at", "Acme", aliceMemory, .95); err != nil {
		t.Fatal(err)
	}

	related, err := store.Related(ctx, "ALICE", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(related) != 2 {
		t.Fatalf("expected both directly and indirectly linked memories, got %#v", related)
	}
	if _, err := store.Related(ctx, "Alice", 99, 10); err != nil {
		t.Fatalf("bounded traversal failed: %v", err)
	}
}

func TestGraphRejectsMissingEvidence(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "graph.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.AttachEntity(ctx, 999, "missing", "concept"); err == nil {
		t.Fatal("expected missing memory error")
	}
	if err := store.AddRelation(ctx, "a", "related_to", "b", 999, .8); err == nil {
		t.Fatal("expected missing source evidence error")
	}
}
