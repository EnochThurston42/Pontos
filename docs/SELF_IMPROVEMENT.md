# Learning and self-improvement

Pontos should improve by refining compact internal models and reusable procedures—not by endlessly adding tools, prompts, dependencies, or frameworks.

## Learning loop

`Experience → Encode → Retrieve similar episodes → Detect pattern → Form hypothesis → Evaluate → Version → Adopt or reject`

A proposal must include:
- the task class and proposed procedure;
- supporting episodes and total sample size;
- successes, failures, and measured success rate;
- preconditions and known failure cases;
- evaluation method and expected improvement;
- version identifier and rollback target.

## Adoption policy

- Repeated evidence is required; thresholds depend on risk.
- Test in a sandbox or against a fixed evaluation set before adoption.
- Keep the previous known-good version.
- Require explicit approval for changes to core runtime, permissions, network access, or data handling.
- Record who/what approved a change and why.
- Roll back automatically when regression thresholds are crossed.

## What may improve

- Retrieval ranking weights.
- Domain-specific mental models with linked evidence.
- Procedures and skill recipes.
- Prompt templates and context-selection policies, after evaluation.

## What must not happen

- No self-granted permissions.
- No silent modification of executable core code.
- No deleting contradictory evidence to make a hypothesis look correct.
- No treating model-generated confidence as calibrated probability.
- No installing tools or dependencies just because a task was difficult once.
