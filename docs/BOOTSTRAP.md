# Start a product

## Option A · One-command cross-agent skill (recommended)

Install the bundled `native-client-starter` skill once into all detected local agent tools (`.agents`, `.claude`, `.codex`, `.workbuddy`, `.dsh`, `.gemini`, etc.):

```powershell
.\scripts\install-skill.ps1
```

```bash
bash scripts/install-skill.sh
```

After installation, ask any local Agent tool (Antigravity, Codex, Claude Code, WorkBuddy, DeepSeek Harness, etc.) to create a new native client app, or invoke `skill/native-client-starter/scripts/create-app.ps1` / `create-app.sh` directly. For web-only tools (ChatGPT Projects, Doubao Web), copy `skill/native-client-starter/PORTABLE_PROMPT.md`.

## Option B · Manual copy & bootstrap

1. Make a clean, disposable copy. Keep a backup or local commit. Install the Go toolchain and populate the module cache before offline work. The scripts only use the standard library.
2. Pick a display name (letters, digits, spaces, dots or hyphens), lowercase slug, domain-based Go module, lowercase dotted package and uppercase environment prefix ending in an underscore. Use one of these previews.

```powershell
.\scripts\bootstrap.ps1 -Name "North Star" -Slug north-star -Module example.org/northstar -Bundle org.example.northstar -Prefix NORTH_STAR_ -DryRun
```

```bash
bash scripts/bootstrap.sh --name "North Star" --slug north-star --module example.org/northstar --bundle org.example.northstar --prefix NORTH_STAR_ --dry-run
```

3. Review paths, remove the dry-run flag and repeat. The helper rewrites text and moves daemon and Kotlin files. The Xcode target/module names MyClientApp and MyClientTests remain stable. Keep the generated .bootstrap.json to make retries with identical inputs a no-op. Different inputs are rejected. Writes are atomic per file only. Restore the copy if interrupted.
4. Review the diff, package paths, application labels, configuration paths, workflow artifact names and copyright attribution. Run the README checks and both entry points. Create Xcode targets per mobile/ios/README.md and configure Android per mobile/android/README.md.
5. Configure private reporting, bundle registration, signing and release permissions. Replace sample acceptance rows. Agree on the first user outcome before adding dependencies.

## AI Agent Kickoff Prompt

```text
Read AGENTS.md, HANDOFF.MD if present, DESIGN.md, docs/adr and docs/postmortem.
Product: [name]. User: [audience]. First outcome: [observable task].
Platforms: [targets]. Constraints: [offline, privacy, accessibility].
Check the initialized identifiers and current tests. Identify the smallest
end-to-end implementation, its state owner and acceptance cases. Preserve
native boundaries and existing user edits. Implement the agreed scope with
regression tests, update parity and report exact verification and gaps.
Do not publish or add external services without my approval.
```
