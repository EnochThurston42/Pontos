package memory

import (
	"context"
	"math"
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
	// Recall by one entity should also surface facts attached to a connected entity.
	byEntity, err := store.Recall(ctx, "Alice", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(byEntity) != 2 {
		t.Fatalf("expected graph recall to include Acme fact, got %#v", byEntity)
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


func TestRelatedIncludesRelationEvidenceAndRespectsDirection(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "graph.db"))
	if err != nil { t.Fatal(err) }
	defer store.Close()

	evidenceID, err := store.Retain(ctx, Memory{Kind: KindWorldFact, Content: "Aster founded Beacon", Source: "document", Confidence: .9})
	if err != nil { t.Fatal(err) }
	targetID, err := store.Retain(ctx, Memory{Kind: KindWorldFact, Content: "Beacon builds batteries", Source: "note", Confidence: .8})
	if err != nil { t.Fatal(err) }
	if _, err := store.AttachEntity(ctx, targetID, "Beacon", "organization"); err != nil { t.Fatal(err) }
	if err := store.AddRelation(ctx, "Aster", "founded", "Beacon", evidenceID, .95); err != nil { t.Fatal(err) }

	fromSubject, err := store.Related(ctx, "Aster", 1, 10)
	if err != nil { t.Fatal(err) }
	seen := map[int64]bool{}
	for _, item := range fromSubject { seen[item.ID] = true }
	if !seen[evidenceID] || !seen[targetID] {
		t.Fatalf("expected relation evidence and target entity memory, got %#v", fromSubject)
	}

	fromObject, err := store.Related(ctx, "Beacon", 1, 10)
	if err != nil { t.Fatal(err) }
	for _, item := range fromObject {
		if item.ID == evidenceID {
			t.Fatal("directed relation must not be traversed backwards")
		}
	}
}

func TestAddRelationRejectsNonFiniteConfidence(t *testing.T) {
	store, err := Open(context.Background(), filepath.Join(t.TempDir(), "graph.db"))
	if err != nil { t.Fatal(err) }
	defer store.Close()
	for _, confidence := range []float64{math.Inf(1), math.NaN()} {
		if err := store.AddRelation(context.Background(), "a", "related_to", "b", 0, confidence); err == nil {
			t.Fatalf("expected invalid confidence %v to be rejected", confidence)
		}
	}
}
