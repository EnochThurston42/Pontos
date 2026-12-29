# Memory model

Memory is not a transcript archive. It is a structured record of what happened, what was observed, what was inferred, and what was learned.

## Memory systems

- **Episodic:** time-ordered events with context, action, and outcome.
- **Semantic:** durable claims, concepts, entities, and relationships.
- **Procedural:** tested methods and skills, including preconditions and failure modes.
- **Working:** temporary context needed for the current goal; expires or is summarized deliberately.
- **Prospective:** intentions, reminders, pending commitments, and trigger conditions.
- **Associative:** links between memories through entities, causes, topics, temporal proximity, and shared outcomes.

These are functional distinctions, not necessarily separate databases.

## Evidence record

A claim should retain:
- content and epistemic type (observation, user-stated fact, external source, inference);
- speaker/observer context, so a user's first-person statement is not confused with the agent's own experience;
- source and source location where available;
- observed/recorded timestamps and valid-time interval;
- confidence with an explanation, not false precision;
- links to supporting and contradicting memories;
- status (active, challenged, superseded, retracted).

Do not silently promote an inference to an observation. Conflicting evidence should coexist until resolved.

## Derived knowledge

Raw memories are evidence and should remain immutable. Higher-level knowledge is derived:

- **Observation:** a consolidated belief supported by one or more raw memories. It records its evidence set, proof count, freshness, confidence, and revision history.
- **Mental model:** a reusable answer to a recurring question (for example, a project's architecture or an agent's current understanding of a domain). It is a cache of derived knowledge, not primary evidence.
- **Page:** a browsable, incrementally refreshed collection of mental models, organized by topic. Pages must not cite other pages as evidence; derive them from observations and raw memories to avoid circular self-confirmation.

When new evidence arrives, mark affected observations/models stale. Until consolidation catches up, retrieval must verify stale derived knowledge against current raw memories.

## Retrieval

Retrieval should combine complementary candidate sources rather than expect one search algorithm to solve every query:

1. **Lexical:** exact names, technical terms, identifiers, and phrases.
2. **Semantic:** paraphrases and conceptual similarity; optional when a local embedding model or remote embedding provider is configured.
3. **Associative graph:** shared entities and typed relations, including causal links.
4. **Temporal:** explicit event-time ranges, before/after constraints, and coverage across a requested interval.

Fuse ranked candidate lists with a rank-based method such as reciprocal rank fusion; do not compare raw scores from incomparable retrievers. An optional reranker may then compare each candidate directly with the query. All stages must retain explainable provenance.

Retrieval should accept a token budget. It should return the strongest diverse evidence that fits, not a fixed top-k count. Token counting must use the active model's tokenizer when available, otherwise a conservative estimate whose status is visible.

## Consolidation

Consolidation is a bounded, resumable pass over recent and relevant episodes:

1. cluster related experiences;
2. extract candidate claims and procedures;
3. find supporting and contradictory evidence;
4. deduplicate overlapping claims without deleting raw records;
5. detect repeated outcomes and prediction errors;
6. propose revisions with links to evidence;
7. preserve prior versions and allow rollback.

Consolidation may create or refresh observations and mental models, but never rewrite raw episodes. It should run opportunistically on Android and resume after interruption; no permanent daemon is required.

## Recall versus reflection

- **Recall** returns ranked evidence and provenance. It should be fast, inspectable, and should not invent an answer.
- **Reflect** performs a bounded agentic retrieval loop: identify missing evidence, retrieve more, check freshness/contradictions, then synthesize an answer with citations to retrieved memory IDs. It must stop at a configured step and token budget.

The agent must not cite a memory it did not retrieve, and must not present derived beliefs as direct observations.
