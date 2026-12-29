# Model providers and runtime configuration

## Goals
Pontos must not bind cognition, memory, or capability execution to one model vendor. A provider is a transport/API adapter selected by configuration; a model is a selectable deployment exposed by that provider. Provider setup must be possible from the running settings interface, with no hand-editing of source files.

## Provider architecture
The cognitive runtime depends on a small internal model contract, not vendor SDKs:
- Generate a response from normalized messages and generation options.
- Stream response events where the provider supports streaming.
- Report supported features (streaming, tool calls, JSON/schema output, vision, embeddings) explicitly.
- Normalize provider errors, usage, finish reasons, and model metadata.
- Accept context cancellation and per-request deadlines.
Adapters translate between this contract and remote APIs. Keep vendor-specific request/response types inside each adapter. Do not leak vendor types into memory or cognition packages.

### Initial compatibility strategy
1. **OpenAI-compatible adapter:** configurable base URL, API path mode, model ID, authentication, headers, and timeout. This is the first broad compatibility layer.
2. **Named presets:** NVIDIA NIM, TokenRouter, and LiteRouter are setup presets that prefill documented endpoint conventions and sensible labels. They remain ordinary provider configurations and must be overrideable.
3. **Custom endpoint:** allow a user to enter a base URL, API style, model ID, and authentication without adding code.
4. **Native adapters:** add only when a provider materially differs from supported compatibility protocols or exposes useful features that cannot be represented cleanly.
Never assume that every service called OpenAI-compatible implements every endpoint or feature identically. Probe or let users explicitly select supported API mode and feature flags. A failed feature probe must not prevent basic text generation.
A provider profile should contain: stable ID, display name, adapter kind, base URL, API mode, model ID, auth reference, extra headers, enabled state, feature overrides, and timestamps. Secrets are stored separately from ordinary profile fields and never printed in logs.

The first implemented adapter is `internal/provider/openai`, using the Chat Completions wire format with configurable endpoint path, bearer key, organization, extra headers, timeout, and `max_tokens`/`max_completion_tokens` selection. It currently performs non-streaming text generation and tool-call normalization; streaming remains subsequent work.\n\n## Configuration and setup UX
The settings interface is the primary configuration path. First-run setup should guide a user through:
1. Choose a preset or custom provider.
2. Enter endpoint/model details (pre-filled for presets).
3. Choose authentication (API key, OAuth2 where supported, or no auth for local endpoints).
4. Enter the credential using a masked input.
5. Test connection and display a useful, sanitized error.
6. Choose the default model and save.
Users can add multiple profiles, test them independently, set a default, and switch models without editing files. Advanced settings remain available but are not required for a basic setup.
The planned full provider-profile manager will persist non-secret configuration locally with schema migrations, while secrets remain in a protected secret store. **Current prototype behavior:** provider connection settings are supplied through environment variables; per-model input/output limits and adaptive working budgets are stored atomically in `$PONTOS_HOME/models.json` with restrictive file permissions. API keys are read from the environment and are not written to that file. The interactive settings manager is not implemented yet.


## Model-aware context management

Context capacity is discovered per selected model and provider deployment. It is not a single global setting and must never be inferred solely from a provider brand.

For each model profile, maintain a capability record with:
- provider-reported model identity and resolved model ID/alias;
- maximum input/context tokens when authoritatively documented or reported;
- maximum output tokens and any combined input/output constraint;
- tokenizer identity or token-counting method;
- context-window metadata source, observation time, and confidence;
- feature support and provider-specific deployment limits.

Use sources in this order: explicit deployment metadata/API response, user-confirmed per-model override, then maintained provider/model catalog. If capacity remains unknown, use a conservative configurable estimate and label it as estimated. If capacity is unknown, use a conservative configurable estimate and label it as estimated. Never silently assume a large context window from a model name. Model aliases and provider-specific deployments can have different limits.

### Context window versus working budget

The advertised maximum context window is a hard capacity ceiling, not a target. Pontos maintains a separate **working context budget** for each model profile and task.

For example, a model with a documented 1M-token window may initially receive a 32K-token working budget. Pontos can increase that budget when the task genuinely benefits from more evidence and the available resources justify it. A model whose actual limit is 32K must never be sent a 1M-token request.

The usable input budget is calculated for each request, accounting for:
- the model/deployment input limit;
- output-token reservation;
- system and protocol overhead;
- tool schemas and expected tool results;
- safety margin for tokenizer/counting uncertainty;
- task-specific working budget and resource policy.

Conceptually:

`usable_input = min(model_input_limit, deployment_input_limit, working_budget) - reserved_overhead - output_reserve - safety_margin`

The exact accounting must respect whether a provider defines its limit as input-only or combined input-plus-output.

### Adaptive context assembly

Do not append the full conversation or dump the memory database into a prompt. Build context from the current goal:
1. Identify task, constraints, active subgoals, and unresolved questions.
2. Retrieve candidate memories, evidence, episodes, and procedures.
3. Rank by task relevance, evidential quality, recency where meaningful, dependencies, and diversity.
4. Deduplicate and compress without discarding provenance or uncertainty.
5. Count tokens using the model's tokenizer when available; otherwise use a conservative estimator.
6. Fit the result within the current working budget, reserving space for generation and tool activity.
7. Expand the working budget only when useful evidence cannot fit and the model's true limit allows it.
8. Record actual provider usage and adjust estimates for future requests.

The working budget should be a soft, adaptive control. The provider/model limit is a hard boundary. A context overflow should trigger one controlled reassembly with a smaller budget where safe, not an unbounded retry loop.

### Context policy and learning

Keep per-model working budgets and tokenization calibration separate. Different models may have different tokenizer behavior, context limits, output ceilings, and performance/cost tradeoffs. Track actual usage, truncation, latency, errors, and task outcomes to improve budgeting. Do not assume that a larger prompt improves results.

Users can inspect and override working-budget policies in settings, but routine context sizing should be automatic. The user should not need to manually select 32K versus 128K for every request.

## Authentication
Represent authentication as a strategy, not a provider-specific string:
- none
- API key (header name and prefix configurable)
- OAuth2 authorization code with PKCE where an interactive redirect is possible
- OAuth2 device authorization grant where the provider supports it
- OAuth2 client credentials for machine-to-machine providers that support it
OAuth2 settings include issuer/token endpoints, client ID, scopes, redirect/device flow metadata, and token expiry. Client secrets and access/refresh tokens are secret material. Refresh must be serialized per credential to avoid concurrent refresh races. Persist expiry and refresh state safely; never log tokens. Do not claim OAuth2 support for a provider unless its service actually supports a compatible flow.
On Android/Termux, interactive OAuth callbacks need a documented local redirect strategy. Device authorization is often a better fit when available.

## Reliability controls
Per-provider and global defaults should include:
- Request timeout.
- Maximum retries (including zero).
- Initial and maximum backoff.
- Retryable status/error classes.
- Optional concurrency limit.
- Connection test timeout.
Retry only transient failures and requests safe to replay. Handle rate limiting and Retry-After. Use bounded exponential backoff with jitter. Do not retry ordinary authentication, validation, or unsupported-feature errors. Streaming retries are only safe before user-visible output has been emitted; after that, surface the interruption rather than silently replaying the request.
Expose retry attempts and final failure reason in diagnostics without exposing credentials or sensitive prompt content.

## Live reload and restart semantics
Settings changes are validated and applied as an atomic new configuration snapshot. New requests use the new snapshot; in-flight requests finish with the snapshot they started with unless cancelled. Provider clients are rebuilt only when their relevant configuration changes. Unchanged clients can be reused.
The running agent must not require process exit for ordinary changes such as endpoint, model, timeout, retry policy, theme, or default provider. Changes that genuinely require process restart must be identified explicitly and should be rare.
Use a single configuration manager with immutable snapshots for readers, serialized writes and validation, change notifications, version numbers for diagnostics, and rollback to the previous valid snapshot if reload fails.
A file watcher is optional, not the primary UX. UI-driven settings changes should apply immediately. If external config import is supported, validate then atomically activate it.

## Security and privacy
- Restrict local data directory and secret-file permissions.
- Redact authorization headers, API keys, OAuth tokens, and sensitive query parameters from logs and errors.
- Do not sync secrets in plain-text exports.
- Keep provider network access explicit and visible.
- Never send memory to a provider merely because a profile was configured; context assembly controls what leaves the device.

## Testing requirements
Every adapter needs request-shape tests, response normalization tests, cancellation tests, timeout tests, and error classification tests using local fixtures. Provider integration tests must be opt-in and must not require real credentials in CI. The generic compatibility adapter should be tested against a local mock HTTP server.