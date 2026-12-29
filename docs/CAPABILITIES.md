# Capability discipline

A capability is a bounded operation the runtime can invoke. A skill is a method for reaching a goal and may combine several capabilities with reasoning and checks.

## Admission test

Before adding a capability:
1. Check whether an existing capability or composition already solves the task.
2. Define a narrow input/output contract.
3. Declare required permissions and resource limits.
4. Add tests for success, failure, malformed input, cancellation, and limits.
5. Measure maintenance cost and reliability.
6. Keep it only if it provides distinct value.

Capabilities are registered explicitly. Discovery must not execute code. Installation must never happen automatically.

## Execution contract

Every invocation should have:
- stable name and version;
- typed input and output;
- permission declaration;
- timeout and cancellation;
- bounded output;
- structured error;
- audit event.

A skill can call capabilities only through this contract. This keeps the system composable without making a sprawling integration framework.

## Initial runtime

The registry exposes enabled capability schemas to providers that support tool calls. The agent executes returned calls through the registry, appends bounded results to its working context, and asks the model to continue. The loop has a configurable step ceiling; tool execution never bypasses the registry.

Permissions are checked at execution time, not merely advertised. A capability with declared permissions cannot run until each permission is granted. Registry listings are deterministic. Handler inputs remain capability-owned and must be validated by the handler; JSON Schema is supplied to the model as guidance, not treated as a substitute for validation.

The first built-in capability is read-only `memory_recall`, requiring `memory:read`. No memory-write or arbitrary shell capability is enabled by default.
