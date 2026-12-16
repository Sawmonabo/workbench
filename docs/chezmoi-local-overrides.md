# Configuration ownership and local overrides

Workbench uses chezmoi as its machine engine with explicit source, destination,
answers, cache and persistent-state paths. Use Workbench lifecycle commands for
Workbench-managed state; an unrelated default chezmoi context does not share
Workbench consent/checkpoints or release identity.

## Machine answers

`home/.chezmoi.toml.tmpl` owns the native questionnaire. Approved setup saves
validated private `[data]` answers, not arbitrary native hooks, source overrides
or Git auto-push configuration. Complete unattended inputs include identity,
role, editor, version mode, derived role/platform flags and conditional fields.

| Role | Identity and integration |
| --- | --- |
| `personal` | Default Git email; personal folder as trust root; no work credentials, servers or hooks. |
| `work` | Default Git email; work folder as trust root and selected work integration. |
| `both` | Personal email in the personal folder, work email in the work folder (defaults `~/dev` and `~/repos`); both roots. |

Roles derive `has_personal` and `has_work`; native host detection derives
`is_wsl`. Editor choices are `code`/`vim`; version mode is `pinned`/`latest`.
Mixed role asks for both emails, each role for its folder (`work_folder`,
`personal_folder`), the work role for its Jira and GitLab addresses and the
dispatch servers' checkout (`jira_url`, `gitlab_url`, `dispatch_folder`), and
WSL for its sizing inputs and Windows Terminal's color scheme
(`terminal_theme`: `kanagawa-dragon` or `catppuccin-mocha`). Answers hold
no credentials: those go in the role env files (see
[usage](usage.md#roles-folders-and-credentials)). Secrets never belong in source,
public plans or project provenance. Change the role, or any answer, with
`workbench answers ask machine_role`, then `workbench apply`. Role changes remove the files and the
Codex entries only the old role used, such as the work MCP servers and the
default work folder's trust; the checklist lists those removals and they are
checkpointed like any other file change, even with every effect unchecked.
Claude Code's work servers go through the `claude-mcp` step instead, which is
not checkpointed, and a role env file stays until you delete it (the plan says
so).

A minimal personal answer file for macOS or native Linux is:

```toml
[data]
name = "Developer"
email = "developer@example.invalid"
machine_role = "personal"
personal_folder = "~/dev"
has_personal = true
has_work = false
is_wsl = false
editor = "code"
versions_mode = "pinned"
```

Save private runtime answers outside the repository with mode `0600`, replace
the sample identity deliberately, and save it with
`workbench answers import FILE`. This example is not a WSL/work-role input
and does not authorize application.

## Local versus managed data

- `.zshrc.local` and `.bash_aliases` remain unmanaged shell overrides.
- Global VS Code preferences are owned by `home/.chezmoidata/vscode.json`.
  The shared merge preserves unrelated nested values and custom color rules
  and accepts JSONC. It edits the file the way VS Code does: when it changes no
  value it leaves the file exactly as VS Code wrote it, and otherwise it writes
  only the values that differ, keeping comments, key order and layout.
- Codex's managed body and application-owned state use the existing native
  modify target; malformed TOML fails rather than replacing unrelated state.
  Tables the managed body writes only for another role are removed.
  Codex keeps each machine's model and reasoning effort, including subagent
  defaults. Workbench removes its deprecated `features.multi_agent = true`
  setting so Codex can select the subagent version. An explicit opt-out stays.
  Keys you add to a table the managed body declares are kept, such as
  `allowed_domains` under `[tools.web_search]` (a table, so it can hold them),
  and so are your own `[[hooks.*]]` rules. When the merge cannot place a value of
  yours, it fails and leaves the file as it was rather than drop the value.
- Claude Code settings are owned by `home/.chezmoidata/claude.json`. Its
  `defaults` (output style, theme and other `/config` choices; no model or
  effort, which Claude Code keeps per machine)
  are written only when missing, so what you pick in a session survives apply.
  Its `enforced` policy (env, permissions, hooks, plugins, marketplaces, status
  line) wins every apply. Permission lists keep entries granted in a session, and
  so do the hook lists of the enforced events (`SessionStart`, `SessionEnd`,
  `PreToolUse`, `PostToolUse`, `PostToolUseFailure`): a hook you add survives
  next to the managed one. The managed hooks run the installed `workbench` in
  the apply's bin folder (`WORKBENCH_BIN_DIR`). A hook group that runs
  `workbench agent costs` or `workbench agent guard`, by any path or quoting, counts
  as a copy of the managed hook and is replaced by it, so editing the managed
  entry itself, for example its timeout, is undone. Keys
  the repo doesn't know are left alone, and malformed JSON fails the apply.
  Apply only adds and overwrites: an entry or key you drop from `enforced`
  stays in the live `~/.claude/settings.json` until you delete it there.
- All three merges leave a file untouched when they would change no value, so
  an app saving its settings in its own key order is not a change to apply.
- Portable project policy belongs in `project/pythonpolicy/`, not global settings.
  Project editing preserves supported comments/order through format-aware
  libraries and rejects unsupported round trips.

The machine policy includes security-sensitive AI trust/permission settings,
including Codex full-access/no-approval defaults, Claude's permission-related
wrapper, executable hooks and work-session handling. These must remain visible
in the machine plan; applying a role is a deliberate trust decision, not a
claim that disabling safeguards is universally appropriate. The shell wrapper
stays a single `claude()` function in each native shell, not an IDE-routing layer.
VS Code is the editor integration; no alternative-IDE routing is introduced.

## Edits and recovery

Do not treat a managed file as an unmanaged override: a future approved apply
can replace its owned content. Update canonical source when changing shared
policy. Keep local-only values in their
intended override/configuration owner.

Recovery restores recorded pre-images only after all post-images still match.
A later manual edit blocks the whole restore. Do not delete checkpoints or
reset native state to bypass a conflict. File recovery does not roll back
packages, extension installations, registry state or executed hooks. See
[usage](usage.md#recovery-and-runtime-storage) for supported limits.
