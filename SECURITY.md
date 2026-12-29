# Security policy

Pontos is an experimental local agent. Do not use it with sensitive data or grant it broad system permissions until the security model is mature.

## Reporting

Please do not publish exploitable vulnerabilities in public issues. Report them privately through GitHub's repository security reporting feature if available.

## Current security principles

- Capabilities must be explicitly registered and enabled.
- Every capability should declare narrow permissions and bounded execution.
- Model output is untrusted input, not executable authority.
- Secrets belong outside source control and logs.
- Memory is user data and must be inspectable, exportable, and deletable.
- Learning proposals cannot modify core code or permissions automatically.

These principles are design goals; they are not a claim that the current prototype is security-audited.
