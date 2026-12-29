# Architecture

Pontos is a local cognitive runtime with a terminal interface. The CLI is the first client, not the architecture.

## Runtime layers

1. **Interaction:** CLI first; future TUI or local API can reuse the same core.
2. **Cognitive loop:** goal selection, attention, context assembly, reasoning, action, outcome evaluation.
3. **Model adapters:** provider-independent interface; network models are optional and replaceable.
4. **Capability runtime:** explicit registry, schemas, bounded execution, permissions, and audit trail.
5. **Memory engine:** encode, retrieve, associate, reflect, consolidate, and inspect.
6. **Persistence:** SQLite in the user's Termux home directory.

## Cognitive cycle

`Observe → Encode → Attend → Retrieve → Predict → Act → Compare outcome → Learn → Consolidate`

The cycle is iterative. A model response is not automatically a memory or a verified fact. The runtime should retain observations and outcomes separately from interpretations.

## Android constraints

- Foreground operation must remain correct if Android suspends or kills the process.
- Background consolidation is opportunistic, resumable, and bounded.
- Avoid mandatory daemons, Docker, large browser runtimes, and CGO.
- Keep embedding models and local inference optional.
- Use context cancellation, deadlines, and resource limits for every external or expensive operation.

## Implementation order

1. Memory schema, migrations, tests, and CLI.
2. Search/ranking and associative recall.
3. Conversation loop and model adapter.
4. Evidence-grounded extraction.
5. Consolidation and prediction-error tracking.
6. Evaluated procedural memory and skill versioning.
7. Minimal capability execution and permissions.
8. Termux packaging, diagnostics, and backup/export.

Each milestone should leave a useful, testable program. Avoid introducing abstractions before a real use case requires them.
