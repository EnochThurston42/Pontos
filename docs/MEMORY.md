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
- source and source location where available;
- observed/recorded timestamps and valid-time interval;
- confidence with an explanation, not false precision;
- links to supporting and contradicting memories;
- status (active, challenged, superseded, retracted).

Do not silently promote an inference to an observation. Conflicting evidence should coexist until resolved.

## Retrieval

Retrieval should be explainable. Candidate ranking can combine lexical match, temporal relevance, confidence, source reliability, entity overlap, and graph distance. Keep ranking signals inspectable. Embeddings may later be an optional candidate generator, never the only route to recall.

## Consolidation

Consolidation is a bounded, resumable pass over recent and relevant episodes:
1. cluster related experiences;
2. extract candidate claims and procedures;
3. find supporting and contradictory evidence;
4. detect repeated outcomes and prediction errors;
5. propose revisions with links to evidence;
6. preserve prior versions and allow rollback.

Never rewrite raw episodes during consolidation.
