# Architecture

Pontos is a local cognitive runtime with a terminal interface. The CLI is the first client, not the architecture.

## Runtime layers

1. **Interaction:** CLI first; future TUI or local API can reuse the same core.
2. **Cognitive loop:** goal selection, attention, context assembly, reasoning, action, outcome evaluation.
3. **Model adapters:** provider-independent interface; network models are optional and replaceable.
4. **Capability runtime:** explicit registry, schemas, bounded execution, permissions, and audit trail.
5. **Memory engine:** retain, retrieve, associate, reflect, consolidate, and inspect.
6. **Persistence:** SQLite in the user's Termux home directory.

## Memory pipeline

Pontos adopts the useful separation in Hindsight's retain/recall/reflect design while keeping its own runtime and local-first constraints:

- **Retain:** turn incoming events, observations, documents, and agent actions into typed memory records. Preserve source, speaker, event time, learned time, confidence, and entity links.
- **Recall:** gather candidates through lexical, temporal, semantic (optional), and graph (incremental) paths. Fuse rankings, optionally rerank, and select by token budget.
- **Reflect:** run a bounded evidence-seeking loop over memory. It may issue follow-up retrieval queries, but it must cite only retrieved evidence and distinguish facts from interpretation.
- **Consolidate:** opportunistically derive observations and reusable mental models from raw memories. Preserve evidence links, contradictions, staleness, and revision history.

Raw memories remain immutable. Observations and mental models are derived, versioned views that can be refreshed or rolled back. They never replace the evidence they summarize.

## Cognitive cycle

Observe → Encode → Attend → Retrieve → Predict → Act → Compare outcome → Learn → Consolidate

The cycle is iterative. A model response is not automatically a memory or a verified fact. The runtime should retain observations and outcomes separately from interpretations.

## Context is a runtime resource

The model's hard context ceiling, Pontos' adaptive working budget, and long-term memory are separate things. Context assembly should retrieve evidence for the active goal and fit it to the current model's usable input budget. It must not append the entire transcript or dump the memory database into a prompt. Start with a modest working budget and expand only when measured task needs justify it.


## Resource-aware execution

Versatility must not require every subsystem to run on every turn. Pontos should use **complexity on demand**:

- Keep the core runtime small and start only the services required for the current task.
- Load optional capabilities, retrieval paths, model adapters, and local inference components lazily.
- Prefer deterministic local operations for routing, filtering, ranking, validation, and simple transformations; spend model calls on tasks that actually need reasoning or generation.
- Bound every operation by time, memory, output size, recursion/step count, and cancellation.
- Use staged retrieval: begin with inexpensive lexical, temporal, and indexed graph lookup; invoke semantic search, reranking, or deeper reflection only when expected value justifies their cost.
- Consolidation and maintenance are opportunistic, resumable jobs. They must not block an interactive turn or require an always-on daemon.
- Cache reusable metadata and derived indexes with explicit invalidation; never let caches become the source of truth.
- Measure startup time, resident memory, CPU time, database work, model calls, tokens, and latency. Optimize against representative Android workloads rather than assuming a design is lightweight.

Efficiency is a first-class cognitive property, not merely a small binary or low idle-RAM target. Pontos should seek high useful work per unit of latency, tokens, memory, CPU, energy, and external calls. Apply selective computation:

- Activate only the memories, capabilities, and reasoning stages relevant to the current goal; keep the rest dormant.
- Use the cheapest adequate method first, then escalate effort when uncertainty, task complexity, or observed failure warrants it.
- Reuse validated procedures and intermediate results when their assumptions still hold; invalidate them when context or evidence changes.
- Stop when the goal's success criteria are met or when additional computation has low expected value. Make uncertainty visible rather than spending indefinitely to manufacture confidence.
- Parallelize independent work only when the latency benefit outweighs scheduling, memory, and coordination costs.
- Adapt effort to the task: a simple lookup should stay simple, while a difficult task may justify deeper retrieval, reflection, or a stronger model.

A capability is not free merely because it is optional. Its activation cost, steady-state cost, dependency footprint, and measured benefit belong in its admission decision. Resource ceilings should be configurable, with conservative Android defaults and graceful degradation when a budget is exhausted.

## Android constraints

- Foreground operation must remain correct if Android suspends or kills the process.
- Background consolidation is opportunistic, resumable, and bounded.
- Avoid mandatory daemons, Docker, large browser runtimes, and CGO.
- Keep embedding models and local inference optional.
- Use context cancellation, deadlines, and resource limits for every external or expensive operation.

## Implementation order

1. Memory schema, migrations, tests, and CLI.
2. Multi-path retrieval and token-budget selection.
3. Conversation loop and model adapter.
4. Evidence-grounded extraction and entity resolution.
5. Observation consolidation and prediction-error tracking.
6. Reflective retrieval and derived mental models/pages.
7. Evaluated procedural memory and skill versioning.
8. Termux packaging, diagnostics, and backup/export.

Each milestone should leave a useful, testable program. Avoid introducing abstractions before a real use case requires them.
