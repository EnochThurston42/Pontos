# Roadmap

This roadmap is deliberately outcome-oriented. Each phase should produce a runnable, testable increment.

## M0 — Local foundation
- [x] Go module and CLI skeleton
- [x] SQLite memory substrate
- [x] Capability registry prototype
- [x] Evidence-gated improvement proposal prototype
- [ ] Full test run in network-enabled Go environment

## M1 — Memory becomes useful
- [ ] Schema migrations with explicit versions
- [ ] Episode records with context/action/outcome
- [ ] Source spans and contradiction links
- [ ] Entity extraction and relation management
- [ ] Explainable lexical + temporal + graph retrieval
- [ ] Inspect, correct, supersede, and export commands

## M2 — Agent loop
- [ ] Provider-neutral model contract and OpenAI-compatible adapter
- [ ] NVIDIA NIM, TokenRouter, LiteRouter presets and custom endpoint setup
- [ ] Local provider profiles and credential references
- [ ] Atomic live settings reload and provider client replacement
- [ ] Retry, timeout, OAuth2, and connection-test controls
- [ ] Termux settings navigation and soft-keyboard integration
- [ ] Conversation turn loop with cancellation
- [ ] Working context budget and attention policy
- [ ] Tool invocation with explicit permissions
- [ ] Persist interaction episodes without auto-promoting claims

## M3 — Learning
- [ ] Prediction/outcome records
- [ ] Consolidation queue and resumable jobs
- [ ] Candidate procedure extraction
- [ ] Evaluation harness and regression sets
- [ ] Versioned skills with rollback

## M4 — Termux polish
- [ ] Measure cold start, idle/active RAM, CPU, database latency, and model-call overhead on Android
- [ ] Lazy-load optional subsystems and verify unused features add no startup cost
- [ ] Add per-operation resource budgets and graceful degradation under pressure
- [ ] Benchmark staged retrieval against deeper retrieval to justify expensive paths
- [ ] Install/update script
- [ ] ARM64 build verification
- [ ] Resource and storage diagnostics
- [ ] Backup/restore and data export
- [ ] Graceful shutdown and interruption recovery

## Non-goals for the foundation
- Mandatory cloud account or hosted memory
- Mandatory vector database
- Autonomous self-rewriting
- Automatic tool installation
- Always-on background daemon
