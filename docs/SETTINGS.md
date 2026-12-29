# Settings interface

## Design intent
Settings are navigable from the running Pontos process. A user should not need to know where a config file lives, understand JSON/TOML, or exit the agent to change routine options.

## Visual language
- Main conversation/runtime surface: dark blue.
- Settings surface: light blue, with clear contrast and readable terminal colors.
- Use the same category names in terminal and any future local web surface.
- Never rely on color alone to communicate selection, errors, or status.

## Navigation model
Use a category index with a content pane. Support:
- Arrow keys and Enter.
- Tab/Shift+Tab between controls.
- Esc to go back; Ctrl+C to cancel the current edit safely.
- Number shortcuts for categories and common actions.
- / to search settings by name or description.
- ? for contextual help.
- Touch-friendly numbered rows and large tap targets if a local browser UI is enabled.
The initial terminal UI should work with a hardware keyboard and Termux's extra-keys row. Keep a simple line-oriented fallback for terminals that do not support full-screen input.

## Categories
1. **Providers & Models** — presets, custom endpoints, profiles, model selection, feature support, connection tests.
2. **Authentication** — API keys, OAuth2 flows, credential status, revoke/refresh actions.
3. **Generation** — temperature, token limits, context budget, streaming, structured output.
4. **Reliability** — timeout, maximum retries, backoff, concurrency, rate-limit handling.
5. **Memory & Privacy** — local storage, retention, what context can be sent to remote providers, export/backup.
6. **Capabilities** — enabled capabilities, permissions, per-capability limits.
7. **Interface** — theme, key bindings, compact mode, accessibility, keyboard behavior.
8. **Runtime** — resource limits, diagnostics, update channel, reload status.
9. **About & Diagnostics** — version, environment checks, provider health, redacted logs.

## Keyboard and Android input
Termux is a terminal emulator, not a conventional Android text field; do not assume the soft keyboard will appear whenever Pontos asks for input.
Provide multiple input paths:
- Standard terminal input for external/hardware keyboards.
- Optional Termux:API integration using its text-dialog facility for touch-first masked or ordinary text entry, when the Termux:API package/app is installed.
- A documented fallback that tells the user how to show the Android soft keyboard in Termux (including the extra-keys shortcut where available).
- Keep secret entry masked where the input method supports it; never echo secrets into shell history.
Termux:API is optional. Pontos must remain usable without it. Detect availability and explain how to enable it rather than failing setup.
A local web settings surface may be added later for genuine touch-first interaction, but it should be an optional local-only interface, not a mandatory server or cloud dependency.

## Live application
Saving a setting validates it, writes it transactionally, and applies it to the running process. Show whether the change was applied immediately, deferred until the current request finishes, or requires a rare restart. Failed validation must leave the previous active setting intact.

## Accessibility and usability
- Show current value, default, and a short explanation.
- Offer safe presets (e.g. conservative, balanced, fast) without hiding individual controls.
- Validate values inline and explain the valid range.
- Provide reset-to-default per setting and per category.
- Confirm destructive actions, not ordinary edits.
- Keep navigation usable on narrow Android screens and small terminal widths.