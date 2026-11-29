# Workbench contributor instructions

Read [README](README.md), [design](docs/superpowers/specs/workbench-design.md),
[contracts](docs/superpowers/specs/workbench-contracts.md) and the relevant
[implementation plan](docs/superpowers/plans/workbench-implementation.md).
Decisions and the reasons for them are in [docs/adr](docs/adr/).
Distinguish implemented code, observed checks and unqualified release targets.

## Development contract

- Greenfield: update canonical code, callers and docs in place. No migrations,
  compatibility readers/flags, obsolete aliases or dual paths. One exception:
  the costs ledger (`internal/agent/costs/upgrade.go`) upgrades older schema versions
  in place, in one transaction that keeps every row, because transcripts expire
  and the ledger is the only lasting record of spend; the same transaction
  fills the price tables a version 6 ledger adds from the price list files
  Workbench downloaded beside it (`<tool>/rates-official.json`), and a file
  that is missing or that it cannot read fills nothing; and it converts the
  responses and waiting tier rows of a ledger below version 7 to names
  stored once and numbers (ADR 0021), checks every converted row against its
  old one before it commits, and refuses, leaving the file as it was, a value
  it cannot convert. After that commit one `VACUUM` gives the freed pages
  back, retried by each import worker until it succeeds; nothing else
  rewrites the file. A second exception:
  numbered migrations in `internal/migrate/` may move files Workbench itself
  wrote into its runtime folders, without losing data, and delete caches,
  logs, locks and empty files Workbench itself wrote (or, in a log a running
  process keeps open, only the lines of an older format), and an old copy
  whose new copy holds the same bytes; they are idempotent, never touch other tools'
  files, never merge, and leave a file where it is when old and new data both
  exist. Migration 0005 may also move the two work-token answers
  (`jira_api_token`, `gitlab_token`) from `machine.toml` into a new
  `work.env`, whose addresses come from the `jira_url` and `gitlab_url`
  answers (empty when they are missing): it never replaces an existing `work.env`, deletes the two keys
  only once `work.env` holds the same tokens, and changes neither file when
  an existing `work.env` does not hold those same tokens; until it has run, the answers keep the two
  keys as retired ones, never asked and carried through every write.
  Migration 0006 may rename `costs-ingest` to `agent-costs-ingest` in the
  `skip`, `select` and `decided` lists of `machine.toml`, changing nothing
  else in the file; until it has run, the saved choices are read under that
  name, so a step that was turned off stays off. Migration 0008 may delete
  the price list files beside the ledger, and the tool folders they leave
  empty, only after it has opened the ledger, which takes their prices in, or
  when there is no ledger; a ledger it cannot open keeps every file. A
  migration may also swap a
  folder Workbench wrote inside its runtime folders with a small file, which
  stays at the old path until the machine restarts, and delete a socket;
  migration 0007 moves the costs and guard folders under `agent/` this way,
  and every costs and guard entry uses its folder where it is and moves it,
  without asking, when it holds the folder's lock (ADR 0019). The
  costs import worker runs the costs move itself, without asking,
  because usage left unread could be lost (ADR 0008). A third exception: a
  saved `restart_wsl_path` answer (the folder of the RestartWSL helpers
  Workbench no longer writes) is left out whenever the answers are read, so
  it never blocks a run, and dropped the next time Workbench saves a change to
  the answers or choices (migration 0005's own rewrite keeps it); `answers import` still
  refuses it in its file.
- Preserve user data and native tool interoperability. Reject unsupported state
  without deleting or converting it. One exception: the agent command guard
  moves aside a history of finished commands it cannot use
  (`history.damaged.db`, beside it, the copy already there moving to
  `history.damaged.2.db`), starts a new one, and deletes each copy once it
  is older than the time kept, when all it held would have gone anyway; at
  a third damage while both copies are younger, `history.damaged.2.db`, the
  oldest, stays and the copy at `history.damaged.db`, of a history started
  after a damage, is deleted for the new one, so the history always starts
  again (ADR 0020). A second exception: Workbench gives its own files the
  mode it makes them with. A folder of its own files that is this user's and
  that neither its group nor other users can write in, by its mode or its
  ACL, gets mode 0700 from a command that writes there (a command that only
  reads or previews uses it as it is), and one its owner cannot read or
  search, the config, data, state and cache folders themselves included,
  gets 0700 from every command that needs it, before anything in it is
  read and saying nothing: the one change a command that only reads, or is
  refused, makes. `update` gives a tool file of this user's that holds
  exactly its pinned bytes the mode it is installed with. A folder others can
  write in, a tool file with other bytes, and one another user owns, stay
  refused and untouched; at an earlier path such
  a folder is neither moved nor locked. A file or link
  Workbench or chezmoi replaces with one of its kind keeps its ACL, extended
  attributes and hidden flag; a deny ACL entry stops a plan only when the system says it binds this
  user; where a link at a target points is not checked, but a link into
  Workbench's own files is refused. ADR 0012 holds each rule and its source.
  An apply stopped after chezmoi wrote and before Workbench's pass after it
  is finished by the next apply of that destination before that writes
  anything, which its plan and `doctor` show and its digest binds: each file
  gets, in place, what it lacks of its approved image, and keeps its content.
  Revert refuses a file changed since its apply with `mv -n` to a free name
  beside it, then the revert, which writes the checkpoint's image where the
  file was, and a folder with the commands that take off what it holds beyond
  its image and give back its mode and group; a file or folder that only
  lacks an ACL, extended attributes or the hidden flag of its image holds
  nothing of a person's, and the revert writes its image over it (ADR 0006).
- Platform tests live only in `internal/platform/`: other packages read its
  facts and calls and never test `runtime.GOOS` or WSL themselves, which a
  `forbidigo` rule enforces (ADR 0012); `release.Target()` alone names the
  build's own system.
- Reuse common functionality at its existing owner. One Go/Cobra CLI, one Go
  module, focused internal packages; no public `pkg`, generic `utils`, mock-only
  interfaces, extra task runner or speculative plugin framework.
- Group code by responsibility: each file holds one job a maintainer can name,
  under a noun for that job, and stays near 600 lines. No Go file, tests
  included, passes 900 lines, which revive's `file-length-limit` enforces;
  split a file that would by responsibility, never by cutting it in pieces.
- Keep tests near zero. Add one only for concrete catastrophic data loss
  (including silent, unrecoverable corruption of the costs ledger, the only
  lasting record of spend), credential exposure or unauthorized execution.
  Explain that risk beside it.
  No coverage target, TDD mandate, per-feature suite or broad failure matrix.
- Routine gates: `golangci-lint fmt`, `golangci-lint config verify`,
  `golangci-lint run ./...`, `go build ./...`; run the tiny safeguards with
  `go test ./...`. Pins are `go.mod` and `.golangci-lint-version`.
  `python3 scripts/check-version-pins.py` names each stale runtime pin.
- Apply decides once: the first approved apply saves `skip`, `select` and
  `decided` in `machine.toml`; later applies print the plan and apply the saved
  choices without asking unless an effect is new (with something to do) or a
  Workbench-owned file (not a merged one) was edited outside it. A machine that
  has never decided asks once. `--choose` always asks, `--reset` forgets the
  choices, `--yes` never asks (refused with `--choose`, `--reset` or
  `--approve-plan`). Applying without asking needs a person at a terminal and
  no coding agent. A person is at a terminal when the run has a controlling
  terminal and one of its standard streams is a terminal too
  (`operation.AtTerminal`): `wsl.exe` gives a hidden controlling terminal even
  to a command whose three streams a script pipes, and nobody is there. A
  caller without a terminal needs `--approve-plan` or
  `--yes`, and a coding agent, even in a pseudo-terminal (`CLAUDECODE=1`, or
  `CODEX_CI`, `CODEX_THREAD_ID`, `CODEX_SANDBOX`,
  `CODEX_SANDBOX_NETWORK_DISABLED` set by Codex), always needs
  `--approve-plan` and is refused `--yes` and `--choose`. On WSL the bash file
  names those markers in `WSLENV`, so they cross `wsl.exe` into another
  distribution, and the optional `windows-agent-markers` step names them in
  the Windows user's `WSLENV`, so they cross from an agent started on Windows
  (one list, `home/.chezmoitemplates/agent-markers`). An agent started before
  either was written, or from a shell that did not read that file, is not
  marked there. A run nobody approved
  is refused (exit 3) before Workbench downloads or saves anything. The scripts
  apply runs never prompt: ticking the step is the approval (one-time helpers
  the owner runs later may prompt). The one thing the apply asks for itself is
  the Mac password, at most once per apply, at a terminal on a Mac
  (`operation.WithAdmin`). Workbench reads it itself, without echo, and
  checks it with `/usr/bin/sudo -k -S -v`: after approval and before it writes
  anything when a checked step has to install Homebrew, otherwise the first time
  a Homebrew command (an app such as Docker Desktop) or the `touch-id-sudo`
  step needs it. It lives only in Workbench's memory for that apply, in its
  redaction set, never on disk, in the environment, arguments, logs, plan or
  `--json`. The darwin scripts give
  `SUDO_ASKPASS` to Homebrew's installer, `brew` and the `touch-id-sudo` step's
  one sudo command only, pointing at a helper in a private folder made for that
  apply, which asks Workbench over a Unix socket that answers only processes the
  apply started. Homebrew drops earlier sudo approvals each time it runs, which
  is why Workbench keeps the password, not an approval. Where Touch ID for sudo
  is on (an active `auth` line naming `pam_tid.so` in `/etc/pam.d/sudo_local` or
  `/etc/pam.d/sudo`), an attended apply never reads the password and makes no
  helper: when a checked step has to install Homebrew and no sudo approval is
  valid, Workbench runs `/usr/bin/sudo -v` at the terminal before it writes
  anything, sudo asks by Touch ID (or for its own password where Touch ID cannot
  be used), and Homebrew's own sudo asks for itself later. An unattended run (no
  terminal) never asks and makes no helper, and is refused (exit 3) before any
  change only when Homebrew must be installed with no valid sudo ticket.
  Optional steps are off until ticked, each its own choice. On WSL, Windows
  setup and each of its parts (Terminal settings, PowerShell profile, font
  registry) are separate optional steps, and ticking Windows setup ticks none of
  its parts; only WSL networking is on by default. On macOS `touch-id-sudo`
  turns on Touch ID for sudo through `/etc/pam.d/sudo_local`. On every
  platform mbx publishes a build for (macOS arm64, Linux amd64 and arm64; not
  an Intel Mac) the optional `mbx` step, "Rust build cache", installs the
  `[mbx]` pin into `~/.local/bin`, runs `mbx setup` and writes the machine's
  compile budget into mbx's own config file, each key only when that file does
  not set it; it is the one optional step on Linux outside WSL. Its script
  runs on change, so once ticked and done it is listed again only when its
  check finds work. `epel`, listed only where the
  package manager is dnf (AlmaLinux), is on by default like System packages,
  and so are `env-files` and `claude-mcp` on every platform. On WSL, a
  `take-over-<step>` effect, listed when another installed distribution is
  recorded as the writer of a shared Windows file (ADR 0015), is optional and
  saved only in `decided`, never in `select`, so a tick takes over once.
- Unattended runs (agents, scripts): `workbench apply --dry-run --json` prints
  the plan with `plan_digest`; `workbench apply --approve-plan DIGEST`
  applies exactly that plan and exits 4 if the machine, release or saved
  selection changed since, having written nothing: no download, no tool
  installed, no file rewritten and no mode changed but 0700 for a folder of
  Workbench's own files its owner could not read or search. `workbench answers import FILE --dry-run --json`
  and `--approve-plan` work the same way. `--yes` is for a person who trusts
  the saved selection, not for a caller that did not read the plan; it never
  asks, so use it only when new effects may take their defaults. A coding agent
  is refused it. From a checkout, add `--local-build` to both `apply` calls.
  After a tool pin changes in its `versions.toml`, run
  `workbench update --local-build` first: it installs the new tools without
  asking (an agent may run it) and `apply --dry-run` then plans.
- Use isolated destinations and synthetic credentials for smoke checks. Never
  provision the developer's live machine to validate code.

## Ownership

| Concern | Canonical owner |
| --- | --- |
| CLI flags/output | `internal/cli/` |
| The apply steps' hidden `--probe` and `run` (`applyStep`, on `migrate` and the hidden `env-files` and `claude-mcp`) and the hidden `mcp-gate` launch gate | `internal/cli/` |
| Context, consent, locks, subprocesses, state, checkpoints | `internal/operation/` |
| Every fix and next line that names a Workbench command (`Context.WorkbenchFix`, `Context.ApplyFix`, `WorkbenchFix`, beside `WorkbenchCommand`, `ApplyCommand` and `ScopeApplyCommand`): the executable's own path, and an apply line with the `--destination` and `--local-build` of the run that prints it | `internal/operation/command.go` |
| Private file writes (`ReplacePrivateFile`, and `CreatePrivateFile`, which never replaces a file), the folder swap (`MoveFolder`) with the file it leaves at the old path, and the `Exec` that `mcp-gate` replaces itself through | `internal/operation/` |
| Native machine planning/setup/apply | `internal/machine/` |
| Role env files (`work.env`, `personal.env`), the `env-files` and `claude-mcp` effects and the dispatch server definition | `internal/machine/` (scripts `06-env-files` and `46-claude-mcp`; shell hook in `home/private_dot_bashrc.tmpl` and `home/dot_zshrc.tmpl`; read deny rules in `home/private_dot_claude/modify_private_settings.json`) |
| The role env files' format: the `work.env` names, the `<role>.env` path, `work.env` as written from the answers, the strict reading the shell hook and `mcp-gate` share, and migration 0005's read-back of a `work.env` | `internal/machine/envfile/` (it imports nothing of Workbench's, so `internal/migrate` and `internal/cli` import it) |
| Bundle verification/staging/activation | `internal/release/` |
| Bounded HTTPS downloads: the size, stall and redirect bounds, conditional requests (`ErrNotModified`), a neutral `download` answer for any status but 200 OK (`StatusError`), and one form for every failure, the address and then the cause | `internal/download/` (a release's own answers: a missing release and, from github.com or api.github.com, GitHub's refusals, in `internal/release/github.go`) |
| Existing-project discovery/planning | `internal/project/` |
| Machine questions | `home/.chezmoi.toml.tmpl` |
| Package/extension names and pins | `home/.chezmoidata/packages.toml`, `versions.toml` (including the Linux release binaries in `[linux_binaries]` and Go tools in `[linux_go_tools]`) |
| All personal VS Code settings | `home/.chezmoidata/vscode.json` plus the merge in `internal/machine/vscode.go` |
| Claude Code settings | `home/.chezmoidata/claude.json` (`defaults`, `enforced`) plus its modify template |
| Portable Python, Go and Rust project policies | `project/pythonpolicy/`, `project/gopolicy/`, `project/rustpolicy/` |
| AI-tool cost ledger, ingest, rates (the downloaded prices kept in the ledger) and reports, in `agent/costs/` of the data and state folders, and the move of those folders under the import lock (`move.go`) | `internal/agent/costs/` (hooks in `home/.chezmoidata/claude.json` and `home/.chezmoitemplates/codex-hooks.json.tmpl`) |
| The AI tools' own config: where Claude Code and Codex keep their config folders, Claude Code's settings files read in the order it merges them and skipped as it skips them (`ClaudeSettings`), a `CLAUDE_CONFIG_DIR` or `CODEX_HOME` that moves a tool away from the folder Workbench installs in (`Move`), whether a tool runs the hooks Workbench installs (`ClaudeHooks`, `CodexHooks`, with Codex's trust hash and the spellings of `hooks.json` it keys trust by, `CodexHooksFiles`) and what the apply does about them (`ApplyFixes`) | `internal/agent/toolconfig/` (the hooks themselves are `costs.IngestHooks` and `guard.Hooks`) |
| Operating-system calls and platform facts | `internal/platform/` |
| The forms a person reads: paths named from the home folder, times on the machine's clock (12-hour with AM or PM), durations, counts with their nouns, names joined in a sentence ("a, b and c"), numbers with thousands separators, and byte sizes (memory and the guard's history in binary units, downloads in decimal ones) | `internal/display/` |
| Agent command memory guard, in `agent/guard/` of the state folder, the move of that folder under the watcher's lock (`state.go`, `handover.go`), and the history of finished commands (`history.db`: its schema in `history.go`, its writes and reads in `historyrows.go`, the time kept and the trim in `historytrim.go`, moving a damaged one aside in `historydamaged.go`, the watcher's writer in `historywriter.go`, finding and following it for the view and `agent guard history` in `historyfollow.go`, and what is said of it in `historymessages.go`) | `internal/agent/guard/` (pre, post and SessionStart hooks in `home/.chezmoidata/claude.json` and `home/.chezmoitemplates/codex-hooks.json.tmpl`; the SessionStart hook runs the hidden `workbench agent guard session`; `agent guard history` in `internal/cli/agentguardhistorycmd.go`, `agent guard logs` in `agentguardlogs.go`, and the live view in `internal/cli/agentguardview.go`, with its list in `agentguardrows.go` and `agentguardtable.go`, find in `agentguardhistory.go` and the details and side panel in `agentguarddetails.go`) |
| Opening Workbench's private SQLite files (the costs ledger and the guard history): the driver, the private create before SQLite opens a file, the connection string, the switch to WAL and taking group and other access off a file its owner's checks accepted, with its `-wal` and `-shm` files (`makePrivate`), and deleting a closed database with the files beside it (`Remove`); and, because it is the one package that imports the driver, the database header check (`CheckHeader`) and the case-folded search, `contains_fold` in SQL and `HoldsFold` in Go, by one rule | `internal/sqlitefile/` (each file's own checks and schema stay with its owner) |
| Migrations of Workbench's own files | `internal/migrate/` (moves done by the package whose files move) |

`.chezmoiroot` selects `home/`; application source, project policy and docs are
not home deployment targets. Keep chezmoi naming and platform selection in
`home/.chezmoiignore`. Use derived `has_work`, `has_personal`, `is_wsl` flags;
do not duplicate the questionnaire or role logic. Employer values are
work-role answers: the Jira and GitLab addresses (`jira_url`, `gitlab_url`, no
default) and the folder in the work folder that holds the dispatch servers
(`dispatch_folder`, whose question offers `ai-devtools` as its default). Beyond
that one default, none is hard-coded in Go, templates or tests. Provisioning
stays in the
existing platform scripts, consuming shared management dependency choices.

The Go operation layer owns writes and consent. TOML Kit is a bounded private
text adapter, not another CLI; HuJSON and go-yaml own their document formats.
Native uv owns dependency resolution. Inspection/preview must not execute project
code or fetch missing dependencies. Explicitly selected native build effects
are not sandboxed and must remain visible in consent.

## Machine-source changes

`scripts/package-release.py` digests a release's machine source into its
`release.json` and stamps the same digest into its executable, which refuses
a release source that differs. Nothing is committed for this. A developer
checkout used with `--local-build` is instead bound by its actual content digest,
which the approved plan carries, so `home/` edits preview and apply without a
rebuild. Tool version pins are read at runtime from that source's
`home/.chezmoidata/versions.toml` (`--local-build`, else the active release).
Before committing `home/` changes, run the existing
`scripts/render-check.sh ROLE MODE [wsl]` for affected roles/modes. Do not
weaken the release source check or add a second renderer. The WSL argument is
static simulation, not Windows qualification.

Invalid existing configuration must fail without fallback replacement. Global VS
Code merging accepts JSONC and edits the file the way VS Code does: only values
that differ are written and new members follow the file's own layout, so
comments, key order, a byte order mark and line endings stay, and the file is
untouched when no value changes. The shared `modify_settings.json.tmpl` runs
the hidden `workbench vscode-settings` filter (`internal/machine/vscode.go`),
which refuses, with the file untouched, invalid JSONC, a non-object, duplicate
keys or an edit it cannot prove. Project
JSONC editing preserves supported syntax. Keep unowned nested settings/custom
color rules. ty and native Ruff are the editor default; basedpyright is CLI/CI
only. Do not change deferred TypeScript/import-color policy incidentally.

## Documentation and release boundaries

Use repository-relative source paths and portable runtime notation, never a
developer's absolute paths or private scratch evidence as dependencies. Describe
Workbench directly. Keep commands aligned with the built CLI and native support
claims aligned with `docs/acceptance.md`.

Releases are personal: pushing a `v*` tag publishes the four bundles and a
tag-stamped `install.sh` through `.github/workflows/release.yml`, with that
tag's changelog section as release notes, then commits the regenerated
`CHANGELOG.md` to `main`, pushed with the repository's one deploy key
(ADR 0017). `main` accepts a commit only after its `all-checks` CI check
passed: push to a `feat/**` branch or a pull request first, then
fast-forward or merge. Write conventional commit subjects, which become the
changelog; never edit `CHANGELOG.md` by hand. They are
unsigned and grant no redistribution rights; add no LICENSE. Only that
workflow passes `scripts/package-release.py --published`. A tag with a hyphen
(`v0.2.1-rc.1`) is published as a GitHub pre-release, which `update` installs
only by name and which gets no changelog section; unreleased code reaches a
real machine only as a pre-release. A local bundle is named after the next
release with a `-dev.N` suffix (`v0.2.1-dev.1` after `v0.2.0`), is installed
only in disposable homes and CI, and `update` without a VERSION replaces it
with the latest published release (ADR 0011). Only the owner
pushes release tags. Repository visibility changes, installation on a real
machine and destructive branch/worktree cleanup still need the owner's explicit
go-ahead.
