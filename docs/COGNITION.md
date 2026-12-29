# Cognitive architecture

Pontos borrows useful functional ideas from cognitive science without claiming to reproduce a biological brain.

## Core processes

- **Attention:** allocate a limited context budget to the current goal, salient evidence, unresolved contradictions, and relevant intentions.
- **Working context:** hold only what is needed for the current step; long-term storage remains separate.
- **Associative retrieval:** follow shared entities, relations, time, and causal links to surface non-obvious relevant memories.
- **Prediction:** make explicit expectations before actions when useful.
- **Error monitoring:** compare predicted and observed outcomes; preserve the discrepancy as learning evidence.
- **Reflection:** examine a bounded set of episodes to identify recurring success, failure, and uncertainty.
- **Goal management:** represent goals, subgoals, blockers, and completion criteria independently of chat turns.

## A practical loop

1. Parse the user's intent and constraints.
2. Select a goal and define what success looks like.
3. Retrieve evidence, related episodes, procedures, and relevant intentions.
4. Identify uncertainty and competing explanations.
5. Choose the smallest useful action.
6. Execute within explicit capability permissions.
7. compare outcome with expectation.
8. Store the episode and update confidence only when evidence warrants it.
9. Periodically consolidate repeated experience into reviewed procedures.


## Model-aware attention and context budgets

Attention operates under a model-specific working context budget, not the model's advertised maximum window. The runtime discovers the selected deployment's actual context and output limits, tokenizer behavior, and provider constraints. It then chooses a smaller initial working budget when appropriate and expands it only when the task requires more evidence.

Context assembly is a cognitive operation, not transcript copying:
- maintain durable knowledge outside the prompt;
- retrieve only memories relevant to the active goal and its dependencies;
- preserve provenance, uncertainty, and contradictions during compression;
- reserve capacity for instructions, tool schemas, tool results, and the model's response;
- learn from actual token usage and task outcomes.

A model with a very large context window may begin with a modest working budget, such as 32K tokens. A model with a smaller true limit must remain within that hard limit. Working budget and maximum context capacity are distinct values.

## Guardrails on cognition

- The model proposes interpretations; the memory engine stores their provenance and status.
- A fluent explanation is not evidence.
- A single success does not establish a reliable procedure.
- Recency is not the same as truth.
- Memory should be inspectable and correctable by the user.
