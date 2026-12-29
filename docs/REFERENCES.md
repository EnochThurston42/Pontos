# Design references

These projects are references for specific ideas, not dependencies or templates to copy wholesale.

## Hindsight

Hindsight is the primary reference for Pontos' long-term memory subsystem. Its public architecture documents a useful separation between retaining experience, recalling evidence, and reflecting over accumulated knowledge.

Patterns worth adapting:

- **Typed memory extraction:** distinguish facts about the outside world from the agent's own experiences. Preserve speaker/observer context so first-person statements are not automatically attributed to the agent.
- **Entity-linked memories:** connect facts through canonical entities and typed relationships, with cautious entity resolution and explicit provenance.
- **Multiple retrieval paths:** combine lexical matching, semantic similarity, graph traversal, and temporal retrieval. Fuse ranked lists rather than comparing raw scores from unrelated systems.
- **Evidence-backed consolidation:** derive observations from multiple memories, retain supporting and contradicting evidence, and version beliefs instead of overwriting them.
- **Hierarchical knowledge:** keep raw memories as evidence; build higher-level observations and curated mental models/pages as derived, refreshable views.
- **Reflective reasoning:** distinguish direct recall from a bounded evidence-gathering loop that can ask follow-up retrieval questions and cite only evidence it actually retrieved.
- **Token-budgeted retrieval:** select evidence to fit the current model's available context, not an arbitrary number of memories.
- **Small decision models:** reserve expensive generative calls for synthesis where possible; use cheap typed judgments for ranking, novelty, or sufficiency only when evaluation shows a net benefit.

Pontos adaptations and constraints:

- Keep SQLite and CGO-free Go as the default storage/runtime path for Termux. Do not import Hindsight's Postgres/pgvector deployment assumptions into the Android core.
- Make embeddings and rerankers optional. Lexical, temporal, and graph retrieval must still work offline without model downloads.
- Keep every derived observation traceable to source memories, with timestamps, confidence, contradiction links, and revision history.
- Consolidation must be resumable and opportunistic rather than requiring a permanent background service.
- Keep recall deterministic and evidence-oriented; let a separate bounded reflect operation reason over evidence.
- Treat token budget as a first-class retrieval input, using the active model's tokenizer when available and a clearly marked estimate otherwise.

Primary sources:
- Hindsight architecture overview: https://hindsight.ai/oss/
- Retain and extraction: https://hindsight.ai/oss/developer/retain
- Multi-strategy recall: https://hindsight.ai/oss/developer/retrieval
- Reflective reasoning: https://hindsight.ai/oss/developer/reflect
- Open-source implementation (MIT): https://github.com/hindsightai/hindsight

## Other references

- **Hermes:** useful ideas around reusable skills and learning workflows. Avoid importing a large framework when a small Go primitive is sufficient.
- **Crush:** useful reference for a Go-native terminal agent, session handling, and provider flexibility.
- **OpenClaw:** useful reference for extensibility and integrations. Pontos deliberately keeps integrations peripheral to its memory and cognition.

The governing question is not "How many features can be integrated?" but "Does this mechanism make the agent more capable, reliable, or economical over repeated experience?"
