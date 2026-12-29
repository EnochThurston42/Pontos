# Contributing

Pontos is early-stage. Small, testable changes are more valuable than broad frameworks.

## Before proposing a feature

- Explain the concrete task or failure it addresses.
- Check whether existing primitives can be composed.
- Consider Android memory, storage, battery, and process-lifecycle constraints.
- Prefer standard-library code and small dependencies.
- Keep network access and model providers optional.

## Engineering expectations

- Add tests for behavior and failure cases.
- Preserve evidence provenance and epistemic distinctions.
- Make migrations explicit and backward-compatible.
- Bound execution time, output size, and memory use.
- Never silently grant permissions or self-modify executable code.
- Run `gofmt`, `go test ./...`, and `go vet ./...`.

## Pull requests

Describe the problem, design, alternatives considered, tests run, and any migration or data implications. Avoid bundling unrelated refactors.
