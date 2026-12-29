package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Entity is a canonical node shared by one or more memories.
type Entity struct {
	ID int64
	Name string
	Type string
}

// AttachEntity links an existing memory to a canonical entity. Entity names
// are normalized for stable lookup; display names can be added separately
// when the schema grows aliases.
func (s *Store) AttachEntity(ctx context.Context, memoryID int64, name, entityType string) (int64, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	entityType = strings.TrimSpace(entityType)
	if memoryID <= 0 || name == "" {
		return 0, errors.New("memory ID and entity name are required")
	}
	if entityType == "" {
		entityType = "concept"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin entity link: %w", err)
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, "SELECT 1 FROM memories WHERE id=?", memoryID).Scan(&exists); err != nil {
		return 0, fmt.Errorf("find memory %d: %w", memoryID, err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO entities(canonical_name,entity_type) VALUES(?,?)", name, entityType); err != nil {
		return 0, fmt.Errorf("create entity: %w", err)
	}
	var entityID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM entities WHERE canonical_name=?", name).Scan(&entityID); err != nil {
		return 0, fmt.Errorf("resolve entity: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO memory_entities(memory_id,entity_id) VALUES(?,?)", memoryID, entityID); err != nil {
		return 0, fmt.Errorf("link memory to entity: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit entity link: %w", err)
	}
	return entityID, nil
}

// AddRelation records a typed, directed relationship between two entities.
// The source memory is optional, but when supplied it preserves the evidence
// behind the relationship.
func (s *Store) AddRelation(ctx context.Context, subject, predicate, object string, sourceMemoryID int64, confidence float64) error {
	subject = strings.ToLower(strings.TrimSpace(subject))
	object = strings.ToLower(strings.TrimSpace(object))
	predicate = strings.TrimSpace(predicate)
	if subject == "" || object == "" || predicate == "" {
		return errors.New("subject, predicate, and object are required")
	}
	if math.IsNaN(confidence) || math.IsInf(confidence, 0) || confidence < 0 || confidence > 1 {
		return errors.New("confidence must be a finite number between 0 and 1")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin relation: %w", err)
	}
	defer tx.Rollback()

	if sourceMemoryID > 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM memories WHERE id=?", sourceMemoryID).Scan(&exists); err != nil {
			return fmt.Errorf("find source memory %d: %w", sourceMemoryID, err)
		}
	}
	for _, name := range []string{subject, object} {
		if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO entities(canonical_name,entity_type) VALUES(?,'concept')", name); err != nil {
			return fmt.Errorf("create relation entity: %w", err)
		}
	}
	var subjectID, objectID int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM entities WHERE canonical_name=?", subject).Scan(&subjectID); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "SELECT id FROM entities WHERE canonical_name=?", object).Scan(&objectID); err != nil {
		return err
	}
	var source any
	if sourceMemoryID > 0 {
		source = sourceMemoryID
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO relations(subject_entity_id,predicate,object_entity_id,source_memory_id,confidence,recorded_at) VALUES(?,?,?,?,?,?)",
		subjectID, predicate, objectID, source, confidence, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("insert relation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit relation: %w", err)
	}
	return nil
}

// Related returns memories attached to the named entity or entities reachable
// through at most depth relationship hops. Traversal is bounded to avoid
// unexpectedly large graph walks on mobile devices.
func (s *Store) Related(ctx context.Context, entityName string, depth, limit int) ([]Memory, error) {
	entityName = strings.ToLower(strings.TrimSpace(entityName))
	if entityName == "" {
		return nil, errors.New("entity name is empty")
	}
	if depth < 0 {
		depth = 0
	}
	if depth > 3 {
		depth = 3
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	rows, err := s.db.QueryContext(ctx, `
WITH RECURSIVE reachable(entity_id, hops, evidence_id) AS (
  SELECT id, 0, NULL FROM entities WHERE canonical_name=?
  UNION
  SELECT r.object_entity_id, reachable.hops+1, r.source_memory_id
  FROM relations r
  JOIN reachable ON r.subject_entity_id=reachable.entity_id
  WHERE reachable.hops < ?
)
SELECT DISTINCT m.id,m.kind,m.content,m.source,m.confidence,m.recorded_at,m.valid_from,m.valid_until
FROM reachable
JOIN memories m ON (
  m.id=reachable.evidence_id
  OR EXISTS (
    SELECT 1 FROM memory_entities me
    WHERE me.entity_id=reachable.entity_id AND me.memory_id=m.id
  )
)
ORDER BY m.recorded_at DESC
LIMIT ?`, entityName, depth, limit)
	if err != nil {
		return nil, fmt.Errorf("query related memories: %w", err)
	}
	defer rows.Close()

	var result []Memory
	for rows.Next() {
		var item Memory
		var kind, recorded string
		var validFrom, validUntil sql.NullString
		if err := rows.Scan(&item.ID, &kind, &item.Content, &item.Source, &item.Confidence, &recorded, &validFrom, &validUntil); err != nil {
			return nil, err
		}
		item.Kind = Kind(kind)
		item.RecordedAt, _ = time.Parse(time.RFC3339Nano, recorded)
		if validFrom.Valid {
			if parsed, parseErr := time.Parse(time.RFC3339Nano, validFrom.String); parseErr == nil {
				item.ValidFrom = &parsed
			}
		}
		if validUntil.Valid {
			if parsed, parseErr := time.Parse(time.RFC3339Nano, validUntil.String); parseErr == nil {
				item.ValidUntil = &parsed
			}
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
