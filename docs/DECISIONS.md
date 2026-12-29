# Architecture decision notes

## Local SQLite first

**Decision:** SQLite is the default persistence layer.

**Reason:** single-file deployment, transactions, mature tooling, and a good fit for Termux. A server database would add operational overhead without solving a current problem.

## No mandatory vector database

**Decision:** begin with lexical, temporal, and relational retrieval.

**Reason:** predictable behavior, small footprint, and inspectable ranking. Embeddings can be evaluated later as an optional candidate-generation layer.

## Capabilities are not skills

**Decision:** keep atomic operations separate from goal-oriented procedures.

**Reason:** adding integrations is not the same as learning. Skills should encode reusable methods and verification steps, potentially composing a small set of capabilities.

## No autonomous self-rewriting

**Decision:** learning produces proposals and versioned artifacts; core code changes remain reviewed.

**Reason:** a self-modifying system without reliable evaluation, rollback, and permission boundaries can make itself less reliable while appearing more capable.

## Foreground-first Android operation

**Decision:** correctness cannot depend on an always-running background process.

**Reason:** Android process lifecycle is controlled by the OS. Work must be resumable and safe to interrupt.
