# Acceptance record

What Workbench has been checked to do, kept current: when behavior changes,
replace its entry instead of adding history, which git keeps. Releases publish
on `v*` tags for personal use. Implemented handlers are not evidence that every
native target is qualified; the open gates are listed below.

## Verified

Checks ran on macOS 27.0 and 27.0.1 arm64 (Go 1.27.1 and 1.27.2, go.mod 1.26.8,
golangci-lint 2.14.0, Homebrew chezmoi 2.70.3, uv 0.12.3, Python 3.13.7), in an
Ubuntu 24.04 container and in GitHub Actions. Interactive checks ran under a
pseudo-terminal. Unless an entry says otherwise, changes went only to disposable
homes and destinations with
synthetic answers.

### Continuous integration

- Every push to `main` or `feat/**`, every pull request and every release tag
  (through the release workflow, which publishes only if CI passes) runs
  `go-quality` (formatting, lint on macOS and Linux targets, build, the
  safeguard tests, four cross-builds, the action pin check and shellcheck of
  `install.sh` and the scripts in `scripts/`), a full-history Gitleaks scan,
  and `scripts/render-check.sh` for every role and version mode on macOS and
  Ubuntu, plus the work/pinned WSL simulation. Rendering checks shell syntax,
  shellcheck, malformed-input preservation and leaks; it runs no provisioning.
- The safeguard tests cover a preview that tries to run a mutation, a revert
  blocked by a later edit or tampered evidence, a checkpoint that would remove,
  replace or loosen a folder holding Workbench's files, a bundle executable
  that escapes its archive, approval covering exactly the saved selection,
  credential masking in diffs and merged settings, the saved-selection rules (a
  skipped step never runs again unasked, each section of a shared script gated
  by its own step, Windows steps only when selected by name), a coding agent's
  apply refused before setup, a project marker in the home folder never making
  a project-controlled tool trusted, the Mac password staying out of files,
  sudo's arguments and environment, answered only to the apply's own processes
  and its sudo approval dropped when the apply ends, no password read or
  helper made where sudo already uses Touch ID (all macOS), the costs ledger
  keeping every response and upgrade row, every row when its folder moves
  under `agent/`, and every row and price list through its upgrade to version
  6, and the guard's history of finished commands, with SQLite's WAL and
  shared-memory files beside it, readable by its owner alone, and its
  writer keeping SQLite's lock on it through its minute check.

### Releases, install and update

- Tag pushes publish four bundles and an `install.sh` stamped with the tag.
  A tag with a hyphen (`vX.Y.Z-rc.N`) is published as a GitHub pre-release with
  notes for the commits since the tag before it, adds no changelog section and
  commits no `CHANGELOG.md` (observed for `v0.1.26-rc.1`: GitHub's latest
  stayed `v0.1.25` and the changelog job was skipped; the full release after a
  pre-release was checked locally with git-cliff). In a disposable home,
  `update v0.1.26-rc.1` and the `install.sh` one-liner with `--version
  v0.1.26-rc.1` each installed it, `update` without a version kept it, and
  `update --list` showed it on its own line as installed.
  git-cliff 2.14.2 with `cliff.toml`, run at a tag, rendered every release
  from the commit history with no unreleased section, and that tag's section
  alone for its release notes. The release workflow downloads git-cliff through
  `scripts/git-cliff.sh`, which checks a pinned SHA-256 (observed in the
  `v0.1.26-rc.1` run). The update handoff carries the proxy, CA, color
  and agent variables and nothing else of the caller's environment, a download
  fails after a minute without data instead of a fixed total time, and a
  modified staged copy of a release is replaced on rerun (target; not yet
  observed).
  The `curl` one-liner without `gh`, the `gh` one-liner, and `update`
  downloading from GitHub each installed a release.
- The rule on `main` (ADR 0017) was observed on a scratch branch under the
  same rule (Nov 18, 2026): a push of a commit without the `all-checks`
  check was refused for the repository owner (`GH013`, "Required status
  check "all-checks" is expected") and for a workflow's own token, and
  accepted from the deploy key, both from a shell and from a workflow that
  checked out with the `CHANGELOG_DEPLOY_KEY` secret as the `changelog` job
  does; a push made with the deploy key started a CI run. On `main`, a pull
  request was blocked until `all-checks` passed and reported no required
  check while the jobs `all-checks` needs were running. Not observed: the
  `changelog` job itself pushing to `main` with the key (it runs only for a
  full release), and a Dependabot pull request under the rule.
  `update --list` marks the latest and installed releases; an installed
  release missing from the list, a pre-release or local build, follows on its
  own line (observed for a local build in a disposable home). Switching to an
  older bundle and back worked, and `update 9.9.9` names the missing release.
- `update` installs the release and its pinned tools and never applies the
  machine. From an older release it installs the latest and ends `[WorkBench]
  Installed vX and its tools`, then `applied  nothing` and `next  workbench
  apply`; when that release is already active it ends `[WorkBench] vX is
  already installed` with the same two lines (those endings observed piped on
  November 28, 2026, in an Ubuntu 24.04 container in a disposable home, from a
  local bundle, for a first install and a repeat, with `~/.local/bin` off
  `PATH`, so the `next` line named `~/.local/bin/workbench apply`). At a terminal it draws its live
  view instead (ADR 18): observed on macOS (Nov 18, 2026) in pseudo-terminals
  in disposable homes from local bundles (`-dev.N`): a first install with
  every tool downloaded (`[WorkBench] Install`, `✓ Installed vX`), an update
  from one local release to another on one screen, with and without a tool
  changing version (`0.13.6 → 0.13.7`), `· Up to date` in two lines, a
  release that is not an archive and a tool download failing through a
  refused proxy (`✗ Update failed`, the reason under it once, exits 2 and 5),
  Ctrl-C at the start, in a tool download and in a release download over
  HTTPS (`· Update stopped`, exit 130, cursor restored), a rerun finishing a
  stopped install, a 4-row window keeping the whole outcome and a four-line
  reason, 40- and 30-column windows with shorter bars, `NO_COLOR`, `LANG=C`
  with the plain marks and bracket bars, and `--local-build` (`Update · this
  checkout`). Piped and `--json` output for an install, an update, an
  unchanged release and two failures was byte for byte what a build without
  the view prints, with the same exit codes; `--json`, `--non-interactive`, a
  piped stdout, `--dry-run` and `--list` at a terminal drew no view, and a
  pseudo-terminal that reports no size (0 by 0) got plain progress lines and
  the result lines. An update from a build without the view to one with it
  showed the old release's handoff line, then the view from its outcome
  line; going back, and an update to the published v0.1.32-rc.7, showed the
  header, then that release's own lines. From the published v0.1.32-rc.8,
  the `install.sh` one-liner at a terminal in a disposable home on macOS,
  and as a normal user in Ubuntu 26.04 and AlmaLinux 10 containers
  (linux/arm64), ended on `✓ Installed v0.1.32-rc.8` with the four tool
  rows; there `update` then showed `· Up to date` and a file that is not a
  release `✗ Update failed` with its reason (exit 2), and as root the view
  showed the refusal to run as root. Not observed: an interruption that
  lands between activation and the handoff, and an exec that fails at the
  handoff. `install.sh` installs through
  `update` and applies nothing, and `update --dry-run` stops before
  installing. Observed on a WSL2 Ubuntu 26.04 host from a local bundle:
  install and the already-installed line; `install.sh` was not run there.
  Without a version, `update` replaces a local build with the latest published
  release whatever their versions and says `Replacing local build vX with vY,
  the latest published release`, and a published build newer than the latest
  is kept. (observed on macOS in disposable homes from local bundles, against
  GitHub's latest)
- Installing Workbench and its pinned tools needs no separate approval: from a
  fresh home with no chezmoi or uv on `PATH`, `update` downloads chezmoi, uv,
  Python 3.12.12 and TOML Kit with a progress line and without a prompt, and
  rerunning it finishes a stage that was declined or failed. (target; observed
  from a clean macOS VM's home with standard input from `/dev/null`; the rerun
  after a declined or failed stage is not observed)
- `apply` decides once: the first approved apply shows the plan and asks, saving
  `skip`, `select` and `decided`; a later apply with nothing new prints the plan
  and applies the saved choices without asking. Observed on an isolated home with
  synthetic answers and every effect skipped (so nothing provisioned), driven
  through a terminal: the first run, with no `decided` saved, asked with no step
  marked NEW and saved `decided` without the steps that had nothing to change
  (they sit on the `Already set` line); a second run asked nothing and printed
  `Nothing to apply`; with one step removed from `skip` and `decided` the run
  asked with that step marked NEW; `--choose` asked with nothing new (q exited
  3 with `machine.toml` unchanged and no final frame printed); `--choose --yes`
  and `--reset --yes` exited 2; `--reset` asked with the defaults and q saved
  nothing; `--yes` and `--approve-plan DIGEST` applied without asking and
  recorded `decided`; a bare `apply` with no controlling terminal (`setsid -w`,
  standard input from `/dev/null`) exited 3 and did not recreate a deleted owned
  file; an owned file edited outside Workbench asked and named the replacement
  (q exited 3). A merged file (Claude Code settings) with an added key
  planned no change. Unattended, `apply --dry-run --json` prints the plan with its digest, and
  `apply --approve-plan DIGEST` applies exactly that plan or exits 4 when the
  machine, release or saved selection changed; `answers import FILE`
  works the same way. Observed on the WSL2 host: the approved digest applied
  exactly its checked effects, a digest taken before a saved-skip change exited
  4 with nothing applied and `machine.toml` byte-identical, and a stale digest
  exits 4 even when nothing would apply; `answers import` was not rerun.
- Consent is checked before setup. In a scratch home with nothing installed
  and no terminal, a bare `apply` exited 3 with `Nothing approved this plan`
  and the fix lines `workbench apply --dry-run --json` and `workbench apply
  --approve-plan DIGEST` (that form observed piped on November 28, 2026, on
  macOS 27.2 in a disposable home, each line with the run's `--destination`
  and `--local-build`), `apply --choose` exited 3 with `--choose needs a
  terminal`,
  `apply --choose --json`, `apply --yes --choose`, `apply --reset --yes` and
  `apply --choose --approve-plan` exited 2, and `update ""` exited 2 with
  `VERSION must be a release tag such as v0.2.0`; none downloaded a tool or
  changed a file in the home. `apply --bogus` exited 2 naming
  `unknown flag: --bogus` (a JSON error with `--json=1`). `version` and
  `version --json` printed the version with a malformed `state.json`, and
  `update --list` named the malformed state. With saved answers and
  `select = ["no-such-effect"]`, `apply --dry-run --local-build` exited 0 with
  the warning `Saved choice no-such-effect is not offered here`, with `result
  it is ignored` and the fix `workbench apply --reset` (that form observed for
  a saved `windows-setup` on November 28, 2026, on macOS 27.2), and the same
  digest on two runs. With
  no Workbench tools installed in an isolated home, `apply --dry-run
  --local-build` exited 3 saying to run `workbench update --local-build`, and
  without `--local-build` and with no release active it exited 3 saying to
  install one with `workbench update`.
- A fresh interactive setup asks every machine question from `apply`,
  including with standard input piped as under `curl | sh`. Esc or ctrl+c at
  a question exits 3, saves no answers and names `workbench apply`, which
  then asks every question. Setup asks only the questions the saved answers
  lack, and `answers ask KEY` asks a saved one again at a terminal without
  network access: work → personal drops the tokens and the Codex work
  servers, coderabbit and `~/repos` trust, and personal → both asks both
  emails and writes the two per-directory Git files. An unknown key, or
  `--ask` with `--dry-run` or without a terminal, is refused before installing.
  `apply --dry-run` with a missing answer asks nothing and names the fix. A
  `--local-build` apply installs the tools its checkout pins when they are
  missing and uses the saved answers without setup questions, and
  `answers import` adopts an existing chezmoi `[data]` table. It refuses a
  FILE open to other users, naming the file, its mode and `chmod 600`, and
  answers with a missing, invalid or unknown key, naming the key and never its
  value (observed in a scratch home).
  `update --local-build` installs those tools alone: in an isolated home with a
  scratch copy of the checkout, `--dry-run` listed the four tools and wrote
  nothing, the install put chezmoi, uv, Python 3.12.12 and TOML Kit in place
  without a prompt, a repeat found nothing to do, and with `CLAUDECODE=1` set a
  bumped uv pin installed only the new uv (a wrong digest was refused and kept
  nothing) after which `apply --dry-run --local-build` planned instead of
  blocking. (target; the questions were not re-asked on a real host, and
  apply's own tool install was not observed)
- Successive installs keep only the new and replaced releases, and remove
  setup contexts and tool versions that no kept release uses. An interrupted
  activation resumes. A staged release with a missing `release.json`, a changed
  file or another source digest is refused, and an unstamped build refuses any
  release source. Missing parents of Workbench's directories are created 0755,
  except `~/.config`, which is created 0700 (observed on an Ubuntu 24.04 VM).

### Planning and apply

- A plan shows each changed file with a summary, such as `+0 −2 lines` or
  `mode 0600 → 0644`, and flags files edited outside Workbench. It lists an
  effect only when chezmoi would run one of its scripts or change one of its
  files, or, as observed only in a Linux container (below), when a script
  chezmoi would skip finds something missing that its run puts right. A fresh
  home lists every effect; an up-to-date machine lists only the
  always-run apps and cleanup steps. A new CI action pin in `versions.toml`
  leaves the runtimes and global-tools scripts unchanged, while bumping a pin
  they install changes them. Each outdated app or formula in
  `packages.toml` gets an `update-<name>` effect naming what else Homebrew
  would install or update. Its starting version is Homebrew's record, as the
  upgrade prints it, even for an app that numbers itself one release behind;
  an app that updated itself past the record shows its own. Pinned packages, and the chezmoi, uv and Python
  Workbench runs, are held, and a rerun keeps the digest.
  Unchecking every effect applies files only and is saved like any other
  selection. (target; not yet observed on a real host)
- Codex and Claude Code updates, observed in Ubuntu 24.04 arm64 containers
  (1 GB memory, run as a normal user) with every other step skipped in
  `machine.toml`:
  - Pinned mode, Codex 0.162.0 from the standalone installer and Claude Code
    2.1.290 from the native installer: with `update-claude-code` unticked the
    apply (exit 0) set `minimumVersion` to 2.1.290 and left Claude Code at
    2.1.290. Ticked, the apply showed `Checking Claude Code 2.1.301's signed
    release manifest`, and `claude install 2.1.301` ran from the downloaded
    2.1.301 binary; `~/.local/bin/claude` then ran 2.1.301, whose SHA-256
    matched the manifest's `linux-arm64` value, and `minimumVersion` stayed
    2.1.290 until the next apply raised it to 2.1.301, its plan listing no
    Claude Code update. A `minimumVersion` of 2.1.400 set by hand stayed. The
    Codex update left exactly 0.163.0 selected with the `auto-update-version`
    marker removed.
  - Latest mode, Codex 0.162.0 and Claude Code 2.1.301: the apply (exit 0)
    left Codex 0.163.0 with the marker naming that release and Claude Code
    2.1.302, with `minimumVersion` still 2.1.301.
  - Pinned mode, Codex 0.162.0 and Claude Code 2.1.300 installed with npm in
    nvm's default Node 24.19.0: both planned `through npm`, and the apply left
    that Node's packages at 0.163.0 and 2.1.301 (exit 0).
  - The update script, given a checksum that does not match the downloaded
    binary, removed it before any `chmod` or `install` ran (a `bash -x` trace
    shows neither), linked nothing, left `~/.local/bin/claude` at 2.1.290,
    which still ran, and reported the step blocked. With the release manifest
    or its signature changed by one byte, the apply's check failed with
    `openpgp: invalid signature: RSA verification failure`.
  - With a `sha256sum` that reports a wrong value for the installed binary,
    the script removed the 2.1.302 `claude install` had linked and pointed the
    launcher at 2.1.301 again, which then ran. With the network cut after the
    verified download, `claude install` failed and left an empty
    `versions/2.1.302`, which the script removed, leaving the launcher at
    2.1.301. Under a `minimumVersion` above the target, `claude install`
    reported success and installed nothing, and the step was blocked as
    `claude install left no 2.1.302`. Each ended 0 with the step blocked.
  - On Alpine 3.20 (musl) the script named the platform `linux-arm64-musl`
    and blocked a manifest without it.
  - The installer's older `legacy-platform-npm` layout (Codex 0.130.0, no
    `codex-package.json`) and its `package` layout (0.150.0) both passed the
    check of the `current` link.
  - A `~/bin/claude` symlink into `versions/` was named in a warning, with no
    Claude Code update planned.
  - `claude install 2.1.301` left `autoUpdatesChannel` as it was (`stable` or
    unset); `claude install stable` and `claude install latest` saved it.
  - On macOS, `apply --dry-run` in a disposable home with stub installs laid
    out like each installer planned the same effects in both modes and both
    channels; a Codex 0.163.0-alpha.3 planned its update to 0.163.0 and a
    0.164.0-alpha.1 nothing; a Claude Code newer than its pin planned nothing;
    an nvm default of `lts/*` was followed to the Node it names; an isolated
    `--destination` planned no updates; a `~/go/bin/claude` symlink into
    `versions/` was named in a warning and left alone; an
    `autoUpdatesChannel` of `stable` in `CLAUDE_CONFIG_DIR`'s `settings.json`
    planned the stable release; a `minimumVersion` of 2.1.400 in its
    settings planned no update to 2.1.301 and named the floor in a warning,
    while one of 2.1.200 planned it. A native update on macOS, with its checks and
    roll-back, and Homebrew cask copies are not yet observed.
- On macOS, an apply not given `--approve-plan` runs `brew update` after tool
  setup and before it plans, so the update effects are current; `--dry-run`,
  `--approve-plan` and an isolated `--destination` never do, and a failed
  refresh only warns. (target; not yet observed on a real host)
- A live status line shows planning, the recheck after approval and setup.
  ctrl+c exits 130, writes nothing and leaves `stty -a` unchanged. SIGTERM
  and SIGHUP during the checklist, the checkpoint picker or the Yes/No prompt
  end it the same way (target; not yet observed).
- `revert` and `project` approve with a Yes/No prompt: `n`, Enter and esc
  refuse with exit 3. Apply wrote the planned files, and the next plan had zero
  edits.
- An `apply` whose files all match, with no effect checked and no changed
  selection to save, asks nothing and says
  `[WorkBench] Nothing to apply; this machine already matches`, unless it
  settles an unfinished apply. Observed on the WSL2 host, including the
  settling: an apply stopped by a failed step finished on the next run.
- In the Ubuntu container, the Linux bootstrap put the current `gh` and its
  man pages in `~/.local/bin` over an apt-installed one, the tmux step cloned
  TPM and installed the plugins, and without network it failed only that step.
  A VS Code extension that failed to install did not stop the rest, and the
  step exited nonzero; such a step is reported blocked (see the macOS VM
  record below).
- The Claude, Codex and VS Code merges leave a file byte for byte when no value
  changes. They keep unowned keys and VS Code's 0644, and the VS Code merge keeps
  JSONC comments, key order and layout (observed in an isolated destination). A
  changed enforced value is restored. Quarantine, Finder info and last-used-date
  attributes survive apply and revert.
- On an existing macOS 27 arm64 machine with Homebrew, a full apply completed
  every effect: app and formula updates, VS Code extensions, where only missing
  ones install, and Homebrew cleanup, whose per-formula "Skipping" warnings fold
  into one count. Updating a running app quit it, and Homebrew reopened it. The interactive apply handed the terminal to provisioning
  and took it back without stopping under a job-control shell.
- On a clean macOS 15.7.7 arm64 VM (no Homebrew, no Command Line Tools, no sudo
  ticket, `~/.local/bin` not on `PATH`), from a local bundle with synthetic
  personal/pinned answers: `update` ended `run ~/.local/bin/workbench apply`
  (this build ends with `next  ~/.local/bin/workbench apply`). The
  interactive apply's plan said `Applying at a terminal asks for your Mac
  password once, before it starts, to install Homebrew.` Every effect completed
  (exit 0, about 15 minutes); the
  runtimes step, planned before nvm and rustup existed, read `install Node … once
  nvm is in place, … the default; …; install Rust … once rustup is in place and
  make it the default`; the run ended `open a new terminal so your shell finds
  workbench and the other tools` (this build ends with `shell  a new terminal's
  shell finds workbench and the other tools` and `next  open a new
  terminal`). A second apply from a new login shell found
  `workbench` on `PATH`, applied the saved choices without asking or a password
  and changed no file (the GitHub credential helper was already written on the
  first apply, before `gh` existed). On another clean clone, with no terminal and
  no sudo ticket, `apply --dry-run --json` marked only `macos-packages`
  `needs_admin`, and `apply --approve-plan DIGEST` exited 3 with `Installing
  Homebrew needs your Mac password; run ~/.local/bin/workbench apply in a
  terminal` (this build prints the headline `Installing Homebrew needs your Mac
  password` with the fix `run ~/.local/bin/workbench apply in a terminal`),
  leaving `machine.toml` and Workbench's state byte-identical and
  nothing else written; the latest-mode plan read `install the newest Node once
  nvm is in place; …; install stable Rust once rustup is in place and make it the
  default`.
- The Mac password, on clean macOS 15.7.7 arm64 VMs with no sudo ticket:
  - An interactive apply that installs Homebrew asked for it once, without echo,
    before it changed anything. A wrong one got `Sorry, try again.` and was asked
    again.
  - Homebrew's installer, the Command Line Tools and Docker Desktop's package
    (which links into `/usr/local/bin`) then installed with no further prompt.
    Every step completed (exit 0, about 15 minutes).
  - No `wb-askpass-*` folder was left, and no sudo approval was still valid
    afterwards.
  - On a set-up VM with Docker Desktop removed, an apply of the saved choices
    asked once, when Homebrew first needed it. It asked again after a wrong
    answer, reinstalled Docker Desktop, and left no folder and no approval.
  - ctrl+c at the up-front prompt exited 130 within a second, with nothing
    changed and the terminal still echoing.
  - ctrl+c at the helper's prompt ended the apply as interrupted provisioning
    (exit 5). The terminal was still echoing, and no folder or helper process
    remained.
  - Without a terminal, `apply --approve-plan` of a plan that installs Homebrew
    exited 3. `machine.toml` and Workbench's state stayed byte-identical, and no
    folder was made.
  - Three wrong answers ending the apply blocked, and a coding agent's apply,
    were observed only with a stand-in sudo.
- The published v0.1.12 release, on clean macOS 15.7.7 arm64 VMs (no Homebrew,
  no Command Line Tools, sudo needing a password):
  - `curl -fsSL https://github.com/Sawmonabo/workbench/releases/latest/download/install.sh | sh`
    installed v0.1.12 and its tools and ended with `run ~/.local/bin/workbench
    apply` (this build ends with `next  ~/.local/bin/workbench apply`).
  - An interactive apply with the personal role, and another with both roles,
    asked for the Mac password once and completed every default step (exit 0,
    about 16 and 17 minutes). The both-roles apply wrote `~/.gitconfig-personal`
    and `~/.gitconfig-work` behind `includeIf` for `~/dev/` and `~/repos/`, and
    installed the Bitwarden CLI and the GitLab extension.
  - `apply --choose` with Homebrew cleanup turned off in the list saved
    `skip = ['brew-maintenance']`, applied the rest, and the next plan listed it
    under `Off`.
  - After a line was added to `~/.gitconfig`, revert of the first apply exited
    4 with nothing restored, naming the file. With the edit undone, it was still
    refused: folders the first apply created (`~/.config/tmux`, VS Code's
    folder) now held files later steps put there (tmux plugins, VS Code's own
    data).
  - In a work-role apply, the extension store returned truncated downloads for
    three VS Code extensions. The script exited 1, so the scripts after it did
    not run and the apply ended with exit 5 and an unclear message; the files
    were correct except for their group, so the checkpoint recorded them as
    unknown. A rerun planned normally.
- The fix for that, from a local bundle on a set-up VM:
  - With two extensions removed and the extension store blocked, the apply tried
    each one twice, reported `Mac apps and editor extensions: blocked — VS Code
    could not install foxundermoon.shell-format, timonwong.shellcheck even after
    a second try …` (this build prints a blocked step as `TITLE  blocked
    REASON`), still ran Homebrew cleanup and the usage step, and exited 3.
    With the store reachable again, the next apply installed both (exit 0).
  - With the cleanup script made to exit 1 and a managed file deleted, the apply
    rewrote the file, exited 5 with `A setup step failed (chezmoi failed (exit
    status 1)), so the steps after it did not run; what already ran is kept. …`
    (this build prints `Setup did not finish` with the cause, `kept  what the
    other steps did` and the fix lines `correct what the output above names`
    and `workbench apply`),
    and the checkpoint recorded the file as written, with the group `staff`. The
    next apply settled the unfinished apply and ran the cleanup (exit 0).
- Interrupted and crashed applies, from local bundles on a clean macOS 15.7.7
  arm64 VM (Command Line Tools present) and an Ubuntu 24.04 arm64 VM:
  - On the Mac, ctrl+c at the terminal as the Runtime managers step began ended
    the apply with exit 130 and `Interrupted; what already ran is kept, and
    running workbench apply again finishes the rest.` (this build prints
    `Interrupted`, `kept  what already ran` and the fix `workbench apply`), not
    as a failed setup step. SIGTERM to Workbench at the same point also ended it with exit 130.
    Both times the checkpoint recorded all 24 files as written, and revert
    restored them (exit 0).
  - `kill -9` of Workbench while VS Code extensions installed left the checkpoint
    `running` with all 24 outcomes unknown, and the files chezmoi wrote had the
    group `wheel` instead of `staff`. The next `apply --dry-run` planned no file
    edits. Revert said `This apply stopped before Workbench recorded every file,
    so each was checked now: …` (this build prints `This apply stopped before
    Workbench recorded every file` with `result  revert checked each one now
    and restores only those holding exactly what the apply wrote`), gave those files their approved group, removed
    the ones the apply had created and kept `~/Library/Application Support/Code`
    (exit 0).
  - On Ubuntu, a linked `~/.local/bin` stopped Workbench before planning with
    `/home/admin/.local/bin is a link; Workbench keeps its own files only in real
    folders, so make it one` (exit 2; this build prints `~/.local/bin is a
    link` with the cause `Workbench writes only in real folders, not where a
    link points` and the `rm` and `mv -n` lines that put the folder it points
    to in its place). A file of the owner's at
    `~/.local/bin/gh` made an unattended apply end with exit 3 and `System
    packages: blocked — gh was not installed: ~/.local/bin/gh already exists and
    Workbench did not make it, so it was left alone` (this build prints it as
    `System packages  blocked  …`), with the file untouched and
    everything else applied; once it was removed, the next apply installed gh
    (exit 0).
- A failed step does not stop the others, and revert keeps folders that hold
  other files, from local bundles on a clean macOS 15.7.7 arm64 VM (no Homebrew,
  no Command Line Tools, sudo needing a password) and an Ubuntu 24.04 arm64 VM:
  - On the Mac, personal role, with `raw.githubusercontent.com` unreachable, an
    interactive apply asked for the Mac password once and ran every step in
    about two minutes. Homebrew packages, Runtime managers (nvm's installer; bun
    and Go missing), Language runtimes (nvm missing), Command-line tools, tmux
    plugins (tmux missing), Mac apps and Homebrew cleanup (Homebrew missing)
    each showed `blocked` with that reason; the files and the usage step were
    applied, and the apply ended with exit 3 and `A step could not be done
    (marked blocked above); everything else was applied, and the next apply tries
    it again` (this build prints `A step could not be done (marked blocked
    above)` with `changed  everything else` and the fix `workbench apply`). The cargo tools had failed for want of the Command Line Tools,
    which that step checks for first.
  - With the host reachable, the next apply installed Homebrew, nvm, bun, Go, the
    runtimes, the tools, the tmux plugins and the apps (exit 0, about 15 minutes,
    one password prompt).
  - Revert of the first apply then restored 21 files (`~/.gitconfig` and
    `~/.zshrc`, which it had created, were removed) and kept `~/.config`,
    `~/.config/tmux` (plugins) and `~/Library/Application Support/Code` (VS
    Code's own data), each named `Stays, because it holds files Workbench did not
    write: …` in the plan and the result (exit 0; this build names each as
    `~/.config/tmux (plugins) stays` with the cause `it holds files Workbench
    did not write`).
  - On Ubuntu, with the same host unreachable, an unattended apply ended with
    exit 3: Runtime managers, Language runtimes and Command-line tools named nvm,
    and System packages, tmux plugins and the rest completed. With the host
    reachable, the same build's next apply ran the failed one-time steps again
    and installed nvm, Node 20, 22 and 24, codex, claude and pnpm (exit 0).
- Touch ID for sudo, on clean macOS 15.7.7 arm64 VMs with no sudo ticket. A
  virtual Mac has no fingerprint sensor, so sudo there always falls back to its
  password:
  - With Touch ID for sudo off and only `touch-id-sudo` ticked, an interactive
    apply asked once, when the step's sudo needed it (`A step of this apply needs
    your Mac password; Workbench asks for it once.`). With no `sudo_local` it
    created the file from Apple's template, owned by root:wheel, mode 0444, with
    only the `pam_tid.so` line switched on. With a `sudo_local` already there (the
    template plus a comment line, mode 0644) it switched on only that line and
    kept the comment and the mode. No folder or approval was left, sudo still
    took the password afterwards, and the next plan showed the step on the
    `Already set` line. Revert of the apply left `sudo_local` unchanged.
  - Without a terminal, `apply --approve-plan` with the step ticked reported it
    blocked (`sudo needs your Mac password, which only an apply at a terminal asks
    for; /etc/pam.d/sudo_local was not changed`), exited 3 after the rest, and
    left the file byte-identical.
  - With Touch ID for sudo on and a plan that installs Homebrew, the plan line
    read `Applying at a terminal asks for Touch ID (your Mac password where Touch
    ID cannot be used) before it starts, to install Homebrew.` The apply read no
    password itself: it printed its one line, and sudo asked once with its own
    prompt. Homebrew's installer then used that approval, and the apply ended
    with exit 0 after about 90 seconds, with no helper folder, the terminal
    echoing and no approval left. ctrl+c at sudo's prompt exited 130 with
    nothing installed and the terminal echoing.
  - Observed only with a stand-in sudo: three wrong passwords or a refusal ending
    the apply blocked, and an approval that was already valid left alone.
  - Target, not yet observed: an actual touch on a real Mac, and each app that
    needs administrator rights asking for its own touch.
- On November 17, 2026, on macOS, chezmoi 2.70.3 alone applied the global Git
  ignore template into throwaway destinations. With no file it wrote the eight
  entries; over a file whose last line had no newline it kept both lines,
  ended the last one and appended the eight; over a file holding all eight
  the file stayed byte-identical, and a second apply over the first result
  changed nothing; over a file holding `**/.claude/settings.local.json` it
  kept that line and appended the other seven. In a repository with that file
  as the global ignore, `git status` hid a root `tmp/`, `.agents/tmp/`,
  `.worktrees/`, `.claude/worktrees/`, `.claude/settings.local.json` and
  `CLAUDE.local.md`, and still listed `pkg/tmp/`, `.claude/settings.json`,
  `.claude/skills/`, `CLAUDE.md` and `AGENTS.override.md`. Not observed: an
  agent following the worktree instruction.
  With `.claude/tmp/` and `.tickets/` added to the entries, `git check-ignore`
  matched `.claude/tmp/plans/x` and `.tickets/a.md` and not
  `.claude/settings.json`, and the render check found both entries in the
  rendered file for every role.
- Latest mode's Node, on macOS, read-only (Nov 17): nodejs.org's release list
  began with `v27.0.0-alpha.0.1.1` and `nvm version-remote node` resolved to
  it. The runtimes step's check, rendered for latest mode, reported `Node is
  26.10.0, the default will be 26.13.1`, the newest entry without a
  pre-release suffix, and with an unreachable release list the lookup
  returned nothing. Not observed: the step installing it.
- macOS packages check, read-only (Nov 18): rendered and run with
  `WORKBENCH_PROBE=1` under bash 3.2 and bash 5, with and without
  `WORKBENCH_PROBE_RAN=1`, on a Mac that had every listed formula but the newly
  listed govulncheck, it printed `macos-packages: install govulncheck (nothing
  is upgraded)` from Homebrew's `opt` links alone, `postgresql` (an alias)
  counted as installed. Not observed: a formula removed after the step ran
  being reinstalled by an apply.
- AlmaLinux 10 container, first apply in a new home (Nov 17): System packages
  ended `blocked — oh-my-posh was not installed` (this build prints `System
  packages  blocked  oh-my-posh was not installed`), its installer refusing
  `~/.local/bin` because the folder did not exist; a second apply installed
  it. The step creates `~/.local/bin` before it runs that installer (not
  observed in a container).
- On November 28, 2026, on macOS 27.2 arm64 in a disposable home with a local
  build (after `update --local-build`), and in Ubuntu 24.04.5 and AlmaLinux
  10.3 containers (arm64) whose homes held the tools, with `chmod g+w` on
  Workbench's pinned chezmoi (mode 0720), on Go 1.27.4 and 1.26.8 builds alike:
  `apply --dry-run` exited 3 (category `prerequisites`) naming the file,
  its mode and `chmod go-w` with its path; `doctor --local-build` gave the same
  cause on its `tool-chezmoi` line. Running the `chmod go-w` it gave made the
  next plan exit 0. With the file removed instead, the plan said the pinned
  tools are not installed, the chezmoi line naming the missing file.
- On macOS 27.2 arm64, in a disposable home with a scratch `--destination`,
  the chezmoi state folder followed the rule for Workbench's own folders:
  made 0755 before the first apply, it was 0755 after `apply --dry-run`
  (exit 0) and 0700 after the approved apply; set to 0755 again, a dry run
  left it so; at 0775 a dry run exited 2 with the refusal that names the
  mode and the `find` that lists what is not the user's.
- On macOS 27.2 arm64, in a disposable home, `update --local-build` gave the
  pinned chezmoi its mode back: made 0720, and then 0600, the file was 0700
  after each `update` (exit 0, `Installed chezmoi`) and the next plan exited
  0. With one byte added to it and mode 0720, `update` exited 4 (`Existing
  private tool differs; it was retained`; this build prints `… differs from the
  tool Workbench installs` with `kept  the file as it is`) and the file kept
  its bytes and its mode.
- On macOS 27.2 arm64, on November 28, 2026, in a disposable home with a
  scratch `--destination` and a local build: `apply --local-build
  --approve-plan` with a digest that did not match exited 4, and a listing of
  Workbench's folders, the bin folder and the destination (1906 entries, with
  modes and modification times) was the same before and after: no lock file
  made, `state.json` not rewritten, no mode changed. The matching digest then
  applied (exit 0), and an approved apply with nothing to do left
  `state.json` as it was. A stale `migrate --approve-plan` and `answers import
  --approve-plan` each exited 4 with the same listing before and after.
- On macOS 27.2 arm64, on November 28, 2026, in disposable homes, Workbench's
  own folders followed one rule. The costs state folder and `state/locks` at
  0775 were refused (exit 2, `permissions`) with the mode, the `find` that
  lists what is not the user's and `chmod 700`, each a fix line, and nothing
  was made in them; for the costs folder, typed as printed, the two lines
  made the next import exit 0 (this build gives `chmod 700` first, then one
  `find` that moves aside what is not the user's). At 0755 the first lock or import
  gave them 0700. At 0300 and 0600 the import worker gave the costs folders
  0700; every other command does the same, at 0200 and 0000 too, as the entry
  on own folders their owner cannot read or search below records. An ACL
  entry `everyone allow add_file` on the costs state folder made the import
  exit 2, naming the ACL, with the `find` and `chmod -N` (this build gives
  `chmod -N` and `chmod 700` before the `find`); typed as printed, they made
  the next import exit 0. Entries that only let another
  user read, and deny entries, were accepted.
- On macOS 27.2 arm64, on November 28, 2026, in disposable homes, with
  `state/guard` and `state/costs` at their earlier paths at 0755, migration
  0007 moved both, which kept 0755 under `agent/` until the first write in
  each (the SessionStart hook, the import worker) gave it 0700. At 0775,
  `migrate --dry-run` listed 0007 blocked with the refusal of
  `state/costs`, `migrate --approve-plan` exited 3, and neither folder moved
  or got a lock file.
- On macOS 27.2 arm64, on November 28, 2026, in a disposable home whose home
  folder and `~/Library` carried the `group:everyone deny delete` entry macOS
  puts there, the import worker ran (exit 0). With an entry `everyone allow
  add_file` added to `~/Library`, it exited 2 naming `~/Library` and the fix
  `chmod '-a#' 1 ~/Library`; typed as printed, that removed only the added
  entry, and the next import exited 0.
- Own folders their owner cannot read or search, on November 28, 2026, on
  macOS 27.2 arm64 and in Ubuntu 24.04.5 LTS and AlmaLinux 10.3 containers
  (Linux 7.0.14-linuxkit, arm64, as a non-root user), with builds of commit
  86a97d79: each of the config, data, state and cache folders, `state/agent`,
  `data/tools`, `state/locks` and `data/agent/costs` was set to 0300, 0600,
  0200 and 0000. `doctor`, `apply --dry-run`, `agent costs status`, `migrate
  --dry-run`, `update`, the costs import worker, the guard SessionStart hook,
  and `apply --approve-plan` with the right and with a stale digest each gave
  a healthy home's exit code, result and standard error (288 of 288 runs per
  system), and each folder a command read was 0700 afterwards. A stale
  `--approve-plan` with the state folder at 0300 left a listing of every
  entry (type, size, mode, modification time) the same but for that folder's
  mode. A folder its group or other users can write in (0775, 0320, 0620,
  0220, 0020, or an ACL entry at 0700, 0300, 0600, 0200 and 0000), and a 0000
  folder under a 0777 parent, were refused by every command and kept their
  mode and ACL.
- On November 28, 2026, with builds of commit e5745bc7 (macOS 27.2 arm64 in a
  disposable home; Ubuntu 24.04.5 and AlmaLinux 10.3 containers, arm64): an
  own folder at 0000 with the `uchg` flag printed `has the flag uchg` with
  `chflags nouchg …`, and with `chattr +i` on Ubuntu `sudo chattr -i …`; a
  read-only mount printed its cause with no line to type; `~/.config` at 0000
  printed `Cannot read the folder ~/.config/workbench`, the cause `~/.config
  has mode 0000, so you cannot search it` and `chmod u+rwx ~/.config`;
  `~/Library/Application Support/workbench` at 0000 was given 0700; ACL
  entries denying read or search were named with `chmod '-a#' N` and cleared
  in one round. In the Ubuntu container, a file of another user's in the
  version folder of the recorded uv (`… belongs to nobody, not to you`, exit 3) was
  refused with `mv -n ~/.local/share/workbench/tools/uv/0.13.7
  ~/.local/share/workbench/tools/uv/0.13.7.moved` and `workbench update
  --local-build`, which, typed, installed the tool again; a state folder of
  mode 0777 holding a file of another user's was refused with `chmod 700 …`,
  `find … -not -user ubuntu` and `move aside what it lists` (this build prints
  the last two as one `find … -exec mv -n '{}' '{}.moved' ';'`), and the next
  `doctor` exited 0. The README's install line, typed on AlmaLinux, installed
  v0.1.31.

### On a WSL2 host

- On WSL2 with Ubuntu 26.04, from a local `v0.1.8-dev` bundle, `apply` planned
  real deltas (Go 1.27.0 → 1.27.1, the Node default 22 → 26, missing tools,
  the `.wslconfig` change) with no probe left unanswered, and probes
  wrote nothing under the home directory. The approved apply installed `fd`,
  switched the Node default, installed the missing tools, refreshed the tmux
  plugins, moved the costs hooks to `workbench agent costs ingest` and removed the
  replaced `claude-costs` script and its completion. A skipped `run_once_`
  script was not recorded by chezmoi and ran on a later apply once unchecked.
  Saved skips held under `--yes`, `apply --dry-run --reset` showed every effect checked,
  and `doctor` printed the applied release, date and saved skips. With no
  local VS Code desktop the editor step says it has nothing to do. The
  Windows-side effects were skipped; they remain unqualified (below).

- Plan view and probes, from a local checkout on the WSL2 host, read-only
  (`apply --dry-run`): the header counts files, steps that will run and, once a
  `decided` list is saved, new to decide; files carry a plain title, merged or
  owned, and +N −N counts for a line diff (a line that moves between lists
  counts as removed and added) or "N settings changed" for a merged JSON or
  TOML file, whose panel lists the changed key paths; steps show a plain name
  and one line; effects with nothing to change collapse into one `Already set` line of names; the `Off` heading is
  just "Off"; the Linux editor-extension step was not listed on WSL, since at
  the time it installed only into a local Linux desktop. WSL now lists it and
  installs into the distribution's VS Code server. The interactive list was
  rendered from a scratch harness at 120 and 80 columns with the cursor on a
  file (its diff, wrapped lines keeping their `+`/`−`) and on Windows setup, and
  a no-prompt view at 30 to 80 columns had no line wider than the terminal. With
  synthetic tokens planted in an isolated Codex config, `--dry-run --verbose`
  printed no diff text and none of the tokens through a pipe, and at a terminal
  printed the diff with every token masked. The two WSL Windows probes ran
  against the real host in about 1.2 s and 0.6 s (warm); against stand-in Windows
  tools that hang, fail or answer nothing, each step whose call did not answer
  showed the "could not check" note and the others kept their answer: all
  calls hanging took 8.6 s, `wsl.exe` and `powershell.exe` hanging 9.2 s, and
  nothing was shown as a change or as nothing to change for a call that had not
  answered. The Terminal part, run alone against stand-in Windows
  tools, registered the fonts, wrote `settings.json` once, then said it was up to
  date on a second run with no new copy, and kept a `before-workbench` copy when
  the file had been edited. A `.wslconfig` that already says `memory = 8GB`
  probed and applied as unchanged. Not observed: the 15 s limit on a cold first
  Windows call (warm only, it cannot be made cold on demand), the list in a
  graphical terminal, and any Windows-side apply on a real host. The macOS
  package probe reports what apply does without checking what is installed: a
  check made Homebrew download its formula data into the home folder, which CI's
  macOS render check caught.
- Windows calls on WSL, against stand-in `cmd.exe`, `wsl.exe`, `powershell.exe`
  and `reg.exe` in a scratch home, never the real host: with every apply-time
  call hanging, `wsl.exe --set-default`, the PATH PowerShell, the profile
  PowerShell and the font-registration PowerShell each stopped at 60 s, 120 s
  for two in a row; a hung or failing call blocked only its own step (the
  others still ran and wrote), the script named it on stderr, and through
  `apply --yes` or `--approve-plan` its result line read `blocked` with the
  reason in plain words and the apply exited 3 after finishing the rest. SIGINT,
  SIGTERM and SIGHUP sent to the script, and Ctrl-C to its whole process group,
  left no temporary folder and no stand-in process; the earlier fragment left
  both. Not observed: whether `timeout -k 1` ends the Windows side of a real
  interop call.
- Windows setup and each of its parts (Terminal settings, PowerShell profile,
  font registry) are optional steps, off until ticked, and ticking Windows
  setup ticks none of its parts; only WSL networking starts on. A Windows side
  that cannot be used at all (no interop, not x64) blocks each ticked Windows
  step instead of stopping the apply, a failed Windows download (oh-my-posh,
  fonts, ripgrep, Notepad++ themes) or kernel tuning without sudo blocks only
  the steps that need it, an interrupted oh-my-posh or font copy is repeated
  on the next run. (target; not yet observed on a real WSL host)
- Coding agents: under a pseudo-terminal in a scratch home, a bare `apply`,
  `apply --yes` and `apply --choose` with `CLAUDECODE=1`, or with `CODEX_CI`, `CODEX_THREAD_ID`,
  `CODEX_SANDBOX` or `CODEX_SANDBOX_NETWORK_DISABLED` set, exited 3 with "An
  agent runs this; use --dry-run --json then --approve-plan", as did `answers ask
  machine_role` (on November 28, 2026, piped on macOS 27.2 with `CLAUDECODE=1`
  in a disposable home, this build printed `An agent runs this` with the fix
  lines `workbench apply --dry-run --json` and `workbench apply --approve-plan
  DIGEST`, each with the run's `--destination` and `--local-build`, the same
  two lines for `answers import` and `revert`, each typed and exiting 0, and
  for `project apply`, and for `answers ask machine_role` the cause `only a person at a
  terminal answers the machine questions` and the fix `workbench answers ask
  machine_role`), leaving `machine.toml` unchanged and downloading nothing; with
  `--json`, `--choose` exits 2. With `CLAUDECODE=1`, `--dry-run --json` and then
  `--approve-plan` with its digest applied exactly that plan to an isolated
  destination, after the consent check moved ahead of setup.
  The Codex variable names were confirmed in the
  openai/codex source (`unified_exec/process_manager.rs`, `spawn.rs`,
  `shell_environment.rs`) and in the installed binary (0.159.3).
- Target, not yet observed: the VS Code extensions and Work tools steps
  installing into a real distribution's VS Code server
  (`~/.vscode-server/extensions`) through its own `code-server`, the Windows-side
  extensions left out, and VS Code on Windows then running them in that
  distribution.

### Revert and recovery

- `revert` offers checkpoints newest first as "undo the apply of …" or "redo
  the apply of …". Without a terminal it lists their IDs and exits 3. It
  restored exact files, modes and attributes, including a folder mode above
  Workbench's data. A later edit to any target blocks restoring all of them.
- In an isolated destination shaped like a Mac's folders (`Library` private,
  hidden and with the `group:everyone deny delete` ACL; `Library/Application
  Support` with the same ACL), an apply with `Application Support` at 0755 listed
  a mode-only edit to 0700 and applied it, keeping the ACL and the hidden flag;
  revert restored 0755 with both intact. With the folder already at 0700 the plan
  listed no edit for it. An inheritable ACL, a flag on the folder itself and an ACL
  on an ordinary managed folder still stopped planning. On a clean macOS 15.7.7
  VM, where the folder is 0700 by default, the first apply listed no edit for it
  and kept its mode and ACL and `Library`'s hidden flag. (target; the 0755
  tightening and its revert are not observed on a real Mac)
- On November 28, 2026, on macOS 27.2 arm64 (Go 1.27.4 and 1.26.8, go.mod
  1.26.8), in a disposable home with synthetic answers and a local build:
  with `~/.zshrc` and `~/.bashrc` links of mode 0755 into a dotfiles folder,
  `apply --dry-run` planned (exit 0), listing `~/.zshrc` to be replaced. In
  an isolated destination an apply replaced a 0755 `.zshrc` link and a 0700
  `.gitconfig` link with files, and the next plan listed no edit; revert
  restored both as links to their same targets with modes 0755 and 0700, the
  0600 files they point to unchanged, and a second revert plan listed
  nothing to restore. The same round in privileged Docker containers
  (Ubuntu 24.04.5 and AlmaLinux 10.3, kernel 7.0.14-linuxkit, arm64), where
  every link is 0777, restored both links to their targets with their files
  unchanged. From a copy of the checkout whose source adds a `symlink_`
  entry, which Workbench's own configuration does not have, an apply to an
  isolated destination created the link chezmoi made, with mode 0755 under
  umask 022 and 0700 under umask 077 on the Mac and 0777 in both containers,
  and the next plan listed no edit.
- On November 28, 2026, on macOS 27.2 (26B123) arm64, with local builds by
  Go 1.27.4 and 1.26.8 (go.mod 1.26.8), in a disposable home with synthetic
  answers and an isolated destination (`--destination`):
  - `.zshrc` with an ACL entry, a `user.*` attribute and the hidden flag: the
    apply replaced it with a file holding the same entry (its hash), the
    attribute and the flag; the next plan listed no edit, and revert put the
    earlier file back with all three. A link with the same three, which the
    apply replaced with a file, gave the file none of them, as only a
    replacement of the same kind carries them, and revert put the link back
    with all three. Killed (`SIGKILL`) right after chezmoi replaced `.zshrc`,
    the apply left chezmoi's `.zshrc` and `.gitconfig` with no entry, no
    `user.*` attribute and no flag, and the files it wrote with group `wheel`
    instead of `staff`; revert restored the earlier files with all three. A
    rerun after the kill planned no file edits, gave both files the entry
    (its hash), the attribute and the flag and every file it wrote group
    `staff`, and named them (`Apply … did not finish earlier`, `Workbench
    finished it`). The next plan listed no edit, and revert of the killed
    apply's checkpoint put back the listing from before it (mode, group,
    flags, ACL hash, attribute names). The same held with a test build killed
    after chezmoi ran and partway through the pass. Killed before chezmoi
    wrote, the rerun recorded that checkpoint as failed and applied anew.
    With `.zshrc`, or the merged `.config/git/ignore`, edited in place after
    the kill, the next apply gave each what it lacked in place, kept the
    edit's content and inode and finished the apply (exit 0); a revert of
    that checkpoint then stopped (exit 4) at the edited file with `mv -n
    ~/dest/.zshrc ~/dest/.zshrc.edited` and the revert command. From a copy
    of the checkout that changes `.zshrc`, the plan listed that one edit
    beside the stopped apply's note, and one approved apply finished the
    stopped apply and wrote the change (exit 0; observed with builds of
    commit 1f68b9a1, on Ubuntu and AlmaLinux too); the next plan listed no
    edit, and revert of each checkpoint exited 0.
  - `.zshrc` linking to a file in a `git init` folder under the home, and to
    a file outside the home, planned (exit 0); the apply replaced the link
    with a file and left the linked file byte for byte as it was, and revert
    put the link back to the same file.
  - On `~/.zshrc` a `deny delete` entry naming `nobody` planned (exit 0);
    one naming the user or `group:everyone` stopped the plan (exit 3) with
    `~/.zshrc has an ACL entry that denies you deleting it`, the cause
    `no file can replace it` and the fix `chmod '-a#' 0 ~/.zshrc`. With
    entries for `nobody` (0) and the user (1), or `nobody` (0) and
    `group:staff` (1), a group the user is in, the refusal named entry 1
    alone, `chmod '-a#' 1 ~/.zshrc`, and the next plan passed; with entries
    for the user (0), `nobody` (1) and `group:staff` (2), it named `ACL
    entries 0 and 2 that deny you deleting it` with the fix lines
    `chmod '-a#' 2 ~/.zshrc` and `chmod '-a#' 0 ~/.zshrc`, and typing both
    once let the next plan pass with the entry for `nobody` kept. On the home folder an entry denying
    `add_file` and `delete_child` to `nobody`, and on `~/Library` one denying
    `add_file` to `nobody`, planned; the same entries for the user, or one
    denying `add_subdirectory` to `group:everyone`, stopped it (exit 3). From
    a copy of the checkout whose `.chezmoiremove` lists a folder, that folder
    with a `deny delete` entry for the user stopped the plan (exit 3); with
    one for `nobody` the apply removed it and revert put it back with its
    entry.
  - A link into Workbench's config or data folder or to its entry point, and
    a hard link to the entry point, stopped the plan (exit 2) with the fix
    `move it aside` (this build prints the command, `mv -n` of the link to
    its name with `.moved`); a link whose ACL denies its owner reading it
    stopped it (exit 3) with the same fix, and a link to itself with
    `rm ~/.zshrc`.
    Planning the disposable home itself, 37 of the 38 plans the sweep
    stopped cleared in one round: each fix line was typed as printed, or
    the path moved aside where the fix says so, and the next plan passed.
    Among them a `~/.config` of mode 000 failed (exit 1) with `Cannot read
    the folder ~/.config`, the cause `it has mode 0000, so you cannot read
    or search it` and the fix `chmod u+rwx ~/.config`, and a `~/.zshrc` of
    mode 000 with `Cannot read ~/.zshrc` and `chmod u+r ~/.zshrc`; a
    `~/.config` of mode 0600 stopped it (exit 2) with `~/.config has mode
    0600, so you cannot search it` and `chmod u+rwx ~/.config`, and a file
    in its place with `~/.config is a file, not a folder` and, on November
    28, 2026, with a build of commit e5745bc7, `mv -n ~/.config
    ~/.config.moved`. With that build a link among the folders above a target
    gave `rm` of the link, then `mv -n` of the folder it points to into its
    place (`rm ~/dest/.codex`, `mv -n ~/realcodex ~/dest/.codex`), or `rm`
    alone for a link to no folder; each cleared in one round.
    Builds by Go 1.26.8 printed the same for the eleven of them they were
    given.
- On November 28, 2026, in privileged Docker containers (Docker 29.8.2,
  kernel 7.0.14-linuxkit, arm64, Ubuntu 24.04.5 and AlmaLinux 10.3), with
  linux-arm64 local builds by Go 1.27.4 and 1.26.8, disposable homes and an
  isolated destination:
  - `.bashrc` at 0640 with `setfacl -m u:nobody:r` and a `user.*` attribute:
    the apply gave the new file the configuration's 0600 and the same
    attribute value (its hash), with the ACL entry for `nobody` kept and the
    mask `chmod` sets for 0600; the next plan listed no edit, and revert put
    the earlier file back at 0640 with the earlier ACL and attribute (their
    hashes). Killed right after chezmoi replaced `.bashrc`, the apply left a
    file with neither; revert restored both. In a destination of group
    `team`, with the setgid bit, whose new files get that group, chezmoi's
    `.bashrc` and `.gitconfig` had the user's own group and neither the ACL
    entry nor the attribute. A rerun planned no file edits, gave both group
    `team`, the entry (its hash) and the attribute, and named them. The next
    plan listed no edit, and revert of the killed checkpoint put back the
    earlier listing. The other kill points and follow-ups listed for the Mac
    ended the same way, and the in-place edit was kept: the next apply gave
    `.bashrc` its ACL entry and attribute in place and kept its content and
    inode. The merged file's edit led to no
    refusal: its folder, without the setgid bit, gives a new file its
    writer's group, which chezmoi's write has.
  - `.bashrc` linking outside the home, and each of the 14 files the plan
    creates made first as a link to its own file in a `git init` folder
    under the home: the apply replaced every link with a file, each linked
    file kept its inode, mode and content, and revert put every link back.
  - With the Go 1.27.4 build, planning the disposable home itself, 23 of
    the 25 plans a sweep of flags, attributes, ACLs, modes, owners, groups
    and Workbench's own folders stopped cleared in one round on each
    distribution, each fix line typed as printed (a line led by `sudo` as
    root; Ubuntu's user `ubuntu` shown, AlmaLinux's `dev` alike):
    `~/.bashrc has group daemon`
    with `chgrp ubuntu ~/.bashrc`, a `~/.bashrc` of mode 000 with `chmod
    u+r ~/.bashrc`, a `~/.config/git` of mode 000 or 0600 with `chmod u+rwx
    ~/.config/git` and a file in its place with `move ~/.config/git aside`
    (this build: `mv -n ~/.config/git ~/.config/git.moved`),
    `~/.bashrc belongs to root, not to you`
    with `sudo chown ubuntu ~/.bashrc`, `~/.config gives new files group
    daemon, and you are not a member of it` (a set-group-ID `~/.config`)
    with `chgrp ubuntu ~/.config`, `~/.config/Code is in a project` (a
    `.git` in `~/.config`) by moving that `.git` aside, and a state folder
    of mode 0777 holding a file of another user with the lines `find …
    -not -user ubuntu`, `move aside what it lists` and `chmod 700 …` (this
    build gives `chmod 700 …` first). A ramfs mount at `~/.config/git`
    stopped it (exit 3) with `move it onto one of those`, and a link among
    the folders above a target with `put what the link points to in its
    place`, neither a line to type (this build gives the link `rm`, then
    `mv -n` of the folder it points to into its place). The Go
    1.26.8 build printed the same for the eight of them it was given on
    Ubuntu.
  - The safeguard tests of `internal/operation` passed as the home's user
    and as root, those that need a fact the container lacks skipped. A probe
    run as root, which gave a file chezmoi creates a label by hand in its
    temporary folder, as an SELinux host gives it that folder's, saw the
    pass after chezmoi write the file anew in its own folder: a new inode,
    without that label, since this kernel gives a new file none. Killed
    before that pass, the settling a rerun does gave the same created file a
    new inode without the label, and a file it replaced back the label set
    on it by hand.
- At the 20-checkpoint limit, a plan names the oldest settled checkpoint's
  removal as an effect (a fixed step, with a superseded-incomplete checkpoint
  as the fallback when none is settled). Every apply, a zero-edit one too,
  first finishes a recorded unfinished apply of its destination, as observed
  above in disposable homes; one recorded for another destination stops the
  plan of any apply (exit 3, `recovery`, a prerequisite, no digest) before
  setup, and an incomplete checkpoint of the same destination blocks a later
  apply only while one of its files lacks what its approved image holds. A
  checkpoint whose apply stopped before it started writing counts as
  settled. On November 28, 2026, on macOS 27.2 arm64 in disposable homes,
  with builds of commit 8240ee54: with an apply of `~/dest` stopped, `apply
  --dry-run` of another destination exited 3 (`recovery`) in text and
  `--json`, downloading, locking and writing nothing, and its fix line,
  typed, finished `~/dest`; after 20 applies stopped before they started
  writing, the 21st plan listed `Remove checkpoint …` of the oldest settled
  one, and the approved apply and the apply at a terminal exited 0. (target;
  the fallback and the later apply past an incomplete checkpoint are not yet
  observed)
- On November 28, 2026, with builds of commit 1f68b9a1 by Go 1.27.4 and
  1.26.8, on macOS 27.2 arm64 in a disposable home and in privileged Ubuntu
  24.04.5 and AlmaLinux 10.3 containers (kernel 7.0.14-linuxkit, arm64, no
  network): an apply killed when chezmoi replaced `~/dest/.zshrc`
  (`~/dest/.bashrc` on Linux) left a record that `apply --dry-run`, its
  `--json` and `doctor` showed as `Apply … to ~/dest did not finish`, naming
  each file and what it lacked; a dry run approved before an edit, or before
  the record went, then exited 4. The next apply removed the run's staged
  `.workbench-<operation>-<index>` file, gave each file its group, ACL,
  attribute and hidden flag in place, kept an in-place edit's content and
  inode, and cleared the record. In a set-group-ID destination the apply
  made its folders with the bit and the group, and revert put them back. A
  revert refused a file changed since its apply with `mv -n FILE
  FILE.edited` and the revert command, and a changed folder with the lines
  that take off its ACL, give back its group and mode and take off its
  attributes and hidden flag (`chmod -N` or `setfacl -b`, `chgrp`, `chmod`,
  `xattr -d` or `setfattr -x`, `chflags nohidden`); each line, typed as
  shown, ran, and the revert restored the earlier files with their metadata
  and kept the edit aside. On Linux, files whose group the user had left were
  named in one refusal with a `sudo chgrp` line each (typed as root, the
  containers having no sudo). (target; the SELinux label a settled file gets
  is not observed on an enforcing host)
- On November 28, 2026, with builds of commit 8240ee54, on macOS 27.2 arm64
  in disposable homes and in Ubuntu 24.04.5 and AlmaLinux 10.3 containers: a
  revert over a file or folder that only lacked the ACL, extended attributes
  or hidden flag its checkpoint holds went on (exit 0), its plan warning `…
  lacks its …` with `result  revert writes it as the checkpoint holds it`; a
  folder holding another value or more than its image was refused with its
  ACL removal, `chgrp`, `chmod` in five octal digits, its attribute removals
  and `chflags nohidden`, then the revert command, which cleared in one round
  on all three systems, a set-group-ID folder too, and no line printed a
  value or an ACL entry. GNU chmod kept 2755 under `chmod 0755` and cleared
  it under `chmod 00755` in both containers. A program of another user's in
  Workbench's runtime folders was refused (exit 3) with `… belongs to nobody,
  not to you` and `mv -n PATH PATH.moved`, and a folder of mode 0300 or 0100
  was named as one `you cannot read`.
- On November 28, 2026, with builds of commit 89ec9be6 by Go 1.27.4 and
  1.26.8, on macOS 27.2 arm64 in a disposable home, every apply given
  `--destination`, and in privileged Ubuntu 24.04.5 and AlmaLinux 10.3
  containers (kernel 7.0.14-linuxkit, arm64, no network), as the user and as
  root: an unfinished apply whose destination was then removed, replaced by a
  file or a link, or put under a folder of mode 000 blocked nothing. `doctor`
  and every apply's plan named it (`the destination is not there, so none of
  the files the apply wrote is left to finish`, `result  the next apply
  records it as finished and keeps its checkpoint`), `doctor` with no command
  to type; an apply of another destination exited 0 and said `~/dest is not
  there, so Workbench recorded it as finished`; a plan made while `~/dest` was
  a file, approved after the file went, exited 4; with the folder above at
  mode 000 the apply was refused (exit 2) with `chmod u+rwx`, and the typed
  line and then the apply exited 0. In a set-group-ID destination on macOS
  the settle gave `.claude` its group, then its mode, ending 2700 `staff`, and
  the next plan had no note. A staged file in a folder the user cannot open
  (0311, 0644, 0555, or root's 0700) was passed over, and the apply after the
  folder was 0755 again removed it. On Linux the plan gave a folder the
  set-group-ID bit only where the write keeps it (2755 and 2750 under umask
  022, 0755 under 077), and apply, revert and redo exited 0. A link was
  settled through the link itself, its target's metadata unchanged, and a
  file of mode 0444 that lacked an extended attribute was written anew and
  never seen at its path with its owner's write bit; in a folder of mode 0555
  the apply was refused with `Cannot give ~/sub/.zshrc its extended
  attributes` and `chmod u+w ~/sub`. A revert killed mid-write made the next
  revert of another checkpoint exit 4 (`Revert of checkpoint … did not
  finish`) with the revert command of the stopped one, which, typed, exited 0
  with `Restored the files from the checkpoint`. (target; the SELinux label
  policy gives a new file on an enforcing host is not observed: the
  containers' kernel gives a new file none)

### Linux

- Observed on November 28, 2026 in unprivileged Docker containers (Docker on
  kernel 7.0.14-linuxkit, arm64, Ubuntu 24.04.5 and AlmaLinux 10.3, a
  linux-arm64 local build), with Workbench run as a user of the container in
  its own disposable home. An ACL entry `setfacl -m u:nobody:rwx` on the
  costs state folder showed in its mode as 0770, and the import worker
  refused it (exit 2) with the `find` and `chmod 700` fix lines (this build
  gives the `chmod 700` before the `find`). With the
  mask taken down (`setfacl -m m::r-x`, mode 0750) the import accepted it and
  gave it 0700, leaving that entry no effective rights. At 0300, 0600, 0200
  and 0000 the import gave the folder 0700, and `agent costs status`, which
  only reads it, refused it with `chmod 700` as the fix and left its mode
  (with builds of commit 86a97d79 it gave the folder 0700 too, as the entry on
  own folders their owner cannot read or search records).
  The same held under a seccomp profile that refuses `fchmodat2` with
  `ENOSYS`, where the mode is changed through `/proc/self/fd`.
- Observed in privileged Docker containers on November 27, 2026 (Docker
  29.8.2, kernel 7.0.14-linuxkit, arm64, Ubuntu 24.04.5 and AlmaLinux 10.3,
  disposable homes with synthetic answers, a linux-arm64 local build), as the
  home's user. The kernel has no SELinux, so root set the labels by hand.
  - With every file and folder of the home labeled `user_home_t`, `apply
    --dry-run` planned (exit 0). On November 28, with a later build of the
    same kind, an ACL set with `setfacl` on `~/.bashrc`, with or without a
    label beside it, a `user.*` attribute on it, and an access ACL or a
    `user.*` attribute on `~/.config` or on the home folder each planned too,
    the home folder's with the same digest as a plain home. A default ACL on
    either folder, a `user.overlay.*` attribute on the home folder and a file
    capability (`setcap`) stopped it (exit 3), and `setfacl -m u:nobody:rwx
    ~`, which shows as group write, stopped it (exit 2) with `chmod go-w ~`;
    each stopped plan passed once its refusal's command ran. A `trusted.*`
    attribute was not listed to the user and planned; run with an ambient
    `CAP_SYS_ADMIN` (`setpriv`), which lists it, the plan carried it and
    planned too.
  - An apply with every step skipped but the fixed AI safety settings, over a
    labeled home, replaced `~/.bashrc` with a new inode. As the user, which
    may not set a label without SELinux, the new file had none; as the user
    with an ambient `CAP_SYS_ADMIN` (`setpriv`), which may, it kept its
    `custom_home_t` label. Both exited 0, and the next plan listed no file.
  - `project apply` replaced a labeled `.workbench.toml` as root, and the new
    inode kept the old label; `project revert --checkpoint` restored the file
    with the same label. As the user, the replacement had none.
  - `chattr +i` or `+a` on `~/.bashrc`, `+A` on it, `+A` on the home before
    `~/.bashrc` was made (inherited), and `+i` or `+a` on `~/.config` each
    stopped `apply --dry-run` (exit 3); `+d` on `~/.config` planned as without
    it. A project whose `.workbench.toml` was immutable, or whose folder was
    append-only, stopped at planning (exit 3), so nothing was applied. A
    project on a folder Docker shares from the host (`fuseblk`, where `lsattr`
    gives "Operation not supported") stopped as a foreign file system before
    its flags were read (exit 3).
  - An os-release with `ID=macOS` and `VERSION_ID=15` gave the doctor's
    platform line as blocked with the Linux support note.
  - Not observed: a host with SELinux enforcing, which these containers
    cannot show, since their kernel gives a new file no label. There a file native
    creates is written anew in its own folder after native's run, so it
    should hold the label a file made there gets, not the one native's
    scratch folder gave it: `ls -Z` of such a file and of a file `touch`
    makes beside it show the same label. The relabel permissions
    (`relabelfrom`, `relabelto`, `associate`) decide whether a label is
    carried, and a confined user may lack them; and a file native replaces is
    staged with the scratch folder's label before Workbench puts the old one
    back.

- In an Ubuntu 24.04 container, not a native host, a new user with login
  umask 0002 installed a linux-arm64 bundle and setup qualified all tools. With
  `~/.local` group-writable, the install stopped with the `chmod go-w` that
  fixes it.
- On the same umask, an apply with every effect unchecked writes files at 0644
  and folders at 0755, except `~/.config` at 0700. (target; not yet observed in
  the container)
- A folder of Workbench's own files that is the user's, that its owner can
  read and search and that neither its group nor other users may write in,
  but whose mode is not 0700, is used as it is by a command that only reads
  and set to 0700 by one that writes there through the private folder
  helpers. Observed on macOS 27.2 arm64 in disposable homes, with a local
  build of v0.1.32-rc.10 (`--local-build`, answers imported, tools
  installed): with the state folder at 0755, `doctor` (exit 3 for the
  missing release, its only blocked line), `apply --dry-run --local-build`
  and `migrate --dry-run` (both exit 0) and an `apply --local-build` nobody
  approved (exit 3) left it at 0755, and `answers import` of a changed
  answer with `--approve-plan` (exit 0) left it at 0700. With the config,
  data, state and cache folders and `agent/guard` and `agent/costs` at 0755,
  `doctor`, `apply --dry-run --local-build` and `agent guard history`
  changed none, and `agent costs status`, which reads new usage into the
  ledger and makes it when missing, set the data folder, `agent/` and
  `agent/costs/` to 0700. With the data, `tools` and `tools/tomlkit` folders
  at 0755 and TOML Kit's version folder moved aside, `update --local-build`
  installed it and left all four at 0700. With every folder of a project's
  checkpoint at 0755, `project revert --dry-run` changed none, `project
  revert --approve-plan` (exit 0) set the checkpoint's own folder, where it
  saves the journal, to 0700, and a later `project apply --approve-plan`
  (exit 0) set `checkpoints/` and the scope's folder to 0700. The state's
  `locks` folder at 2755 became 2700 under `answers import`. A state folder
  at 0775, 0757 or 1777 stayed refused (exit 2) by `doctor --json` (category
  `permissions`) and `answers import`, and a checkpoint's folder at 0775 by
  `project revert --dry-run --json` (category `permissions`), the mode
  unchanged, saying that other users can write in it and naming the
  `find … -not -user NAME` to run before the `chmod 700` (on November 28,
  2026, with builds of commit 8240ee54, the lines were the ACL removal when
  there is an ACL, the `chmod 700` that closes the folder, the `find` and
  `move aside what it lists`, each typed on macOS at 0320, 0020, 0333 and
  0777 and with an ACL at 0700 and 0300, and on Linux at 0333 and 0777);
  both commands
  refused a link there as a link and a file as not a folder (categories
  `path` and `runtime_path` in `doctor --json`). The `locks` folder at 0300
  under `answers import`, and the guard's `notes` folder at 0300 under
  `agent guard history`, stayed refused (exit 2) with the `chmod 700` that
  fixes them (this build gives such a folder 0700 in every command, observed
  for `state/locks` with builds of commit 86a97d79). The tests of
  this rule passed in Ubuntu 24.04 and AlmaLinux 10 arm64 containers, run as
  a normal user.
- On an Ubuntu 24.04 arm64 VM (not a container; login umask 0002), from a local
  linux-arm64 bundle with synthetic personal/pinned answers: saving the answers
  created `~/.config` 0700 (`~/.local` and `~/.local/share` 0755) and the plan
  listed no edit for it. A full apply without a terminal (`--approve-plan`)
  completed every step except podman, whose apt install found the package lock
  held by unattended-upgrades; the Linux scripts wait up to ten minutes for
  that lock, and in the VM `apt-get -o DPkg::Lock::Timeout=600` waited out a
  held lock and installed podman (the full apply with the wait is not yet
  observed). With `~/.config` at 0755 the plan listed `mode 0755 → 0700` as a
  folder that holds Workbench's own files, mode only; the apply made it 0700,
  and `revert --checkpoint` with `--approve-plan` restored 0755. An attended
  apply then applied the saved choices (exit 0), tightened `~/.config` again
  and left the terminal echoing.
- On October 21, 2026, in throwaway podman containers on a WSL2 host, from a
  local `v0.1.28-dev.1` linux-amd64 bundle with synthetic answers and
  credentials. The containers see the WSL kernel, so Workbench treated them as
  WSL; with no `cmd.exe` every Windows step said there is no Windows interop,
  and WSL networking was turned off by hand.
  - AlmaLinux 10.2, role work: while another process held dnf's RPMDB lock,
    the first `sudo dnf` (dnf 4.20.0, installing EPEL) printed `Waiting for
    process with pid N to finish.` and went on once the lock was released, and
    no part reported a lock failure. The apply installed `epel-release`, the
    base packages except curl (the image ships `curl`), bat and fd from EPEL,
    tmux, podman and the Nerd Font (`fc-cache` succeeded); TPM installed the
    plugins and the Dracula theme loaded. The first apply stopped Command-line
    tools on an npm registry HTTP 503 for yarn; the next completed every chosen
    step.
  - AlmaLinux 10.2, role both, with CRB turned off and non-default folders
    (the work folder a symlink): bat and fd still came from EPEL. From a
    `machine.toml` with saved tokens and no folder answers, an unattended
    `apply --dry-run` refused, and an apply at a pseudo-terminal asked only
    the two folder questions, dropped a trailing `/` and kept the tokens. The
    approved apply ran migration 0005 (`work.env` 0600 with all nine names,
    the token keys gone), removed the literal tokens from an old Codex config
    (the plan's settings view showed them as `[REDACTED]  removed`), created
    `personal.env`, and registered both dispatch servers with Claude Code
    2.1.301 at user scope through `mcp-gate`, with the same command, arguments
    and `NODE_VERSION` as the Codex entries. No synthetic value appeared in a
    plan, `--json` or apply log. That apply exited 5, `Native output differs
    from the approved images` (this build names the file in the headline,
    `… differs from what the plan approved` or `… changed after chezmoi wrote
    it`, with the apply command as its fix): Claude Code's first run, in the Claude Code
    work servers step, rewrote `~/.claude/settings.json` without
    `skipAutoPermissionPrompt`, and the next apply added it and
    `minimumVersion` (exit 0).
  - On October 22, 2026, re-run after the Claude Code work servers step began
    keeping a copy of `~/.claude/settings.json` through Claude Code's first
    run: a fresh AlmaLinux 10.2 container, role both, from the same kind of
    local bundle, with `~/wrk` and `~/per` (neither a symlink), CRB as the
    image has it and no saved tokens. The first approved apply exited 0 with
    every chosen step complete. `settings.json` kept
    `skipAutoPermissionPrompt` and its mode 0600, no
    `settings.json.workbench-first-run` copy was left beside it,
    both dispatch servers were registered with Claude Code 2.1.301 through
    `mcp-gate`, and a later `claude mcp list` left the file byte for byte the
    same. `minimumVersion` was not in the file after that apply: the first
    plan does not set it while Claude Code is not yet installed, so the
    earlier run's exit 5 came from `skipAutoPermissionPrompt` alone. The
    second apply added it (one file, exit 0), and the third plan listed no
    file.
  - The env-files plan lines named the empty names, each line that is not
    `NAME=value`, and a `work.env` left without the work role. A hand-added
    user entry with literal tokens was replaced, and a same-named local entry
    was reported and left alone. Switching to `personal` removed both agents'
    dispatch entries and warned that `work.env` is still there.
  - The folder hook, under `bash -i` and, with the rendered `.zshrc` (`zsh -n`
    clean), under zsh 5.9 on Linux: inside the work folder, through the symlink
    or by its real path, it exported the work names, and never an `export`
    line, a quoted value, an empty value or a name another file set; `cd
    <personal>/x && env` typed in the work folder showed no work name; `chmod
    640` stopped the load and `chmod 400` restored it; a last line without a
    newline loaded; leaving after deleting a line, moving the file or `chmod
    000` unset every loaded name and kept a function of the same name; names a
    parent shell passed down were dropped in the personal folder and the home
    folder; a non-interactive `bash -c` loaded nothing.
  - The non-default folders reached git's `includeIf`, Codex trust and the
    costs report's scope (`2 projects outside ~/per and ~/wrk hidden`). With
    the work folder a symlink, a repository under it got the default git
    email, and a transcript recorded under its real path counted as outside.
  - Ubuntu 24.04, role personal: the apt path installed build-essential,
    curl, unzip, git, bat, fd, tmux and podman (exit 0), with no EPEL step and
    no `work.env`, Claude Code entry or dispatch entry.
  - Not run: arm64; zsh on macOS; real agent sessions (the gate with a stub
    server, the deny rules); the real Windows writes and the writer record; the
    WSL apply path on AlmaLinux in an imported distribution; an image with
    `curl-minimal`, which AlmaLinux 10's repositories do not offer.

### Projects

- `project inspect` lists the candidate files and the projects they make.
  `project apply` applied to a synthetic uv project, with extensions,
  ignore entries, CI integration and native uv resolution. The next plan was
  unchanged; `project revert --dry-run` showed the restore plan and changed
  nothing, and `project revert` restored every file exactly. `--ci` requires
  an explicit `.python-version` and exactly one workflow. Interrupting uv
  staging exits 130 with no project file changed. `project inspect` of a
  scratch tree holding a 9 MiB `package-lock.json` completed with exit 0, and
  a selection inside a repository reported no project above the repository
  root. A `[tool.pyright]` table or a `ruff.toml` below the project root stops
  configure, and block-scalar `run:` steps are read by `--ci` (target; not yet
  observed).
- On 2026-11-18, on macOS 27.2 arm64 (Go 1.27.4, golangci-lint 2.15.0,
  actionlint 1.7.12, gitleaks 8.30.1), with a disposable home and scratch Go
  modules, using `--local-build` and the `--dry-run --json` then
  `--approve-plan` pair: a module with no lint configuration got
  `.golangci.yml`, `.workbench.toml`, `.vscode/extensions.json`, three ignore
  entries and a `workbench-go` job in its one workflow. `golangci-lint config
  verify` accepted the written file and `golangci-lint run` used it (exit 1 on a
  revive finding); actionlint passed the workflow; the job's govulncheck
  command (v1.9.0) and gitleaks command ran clean locally. The next plan had no
  files or effects, and `project revert` left every file, folder and mode as
  before. A module's own `.golangci.yml` stayed byte for byte and was listed
  as kept; a v1 file, and a v1 `.golangci.toml` in a parent folder, got the
  migrate note. A `go.work`, a `go.mod` only below the selection, no or two
  `go test` workflows, a selection below the repository root and a `go.mod`
  without a `go` line each blocked with their reason. With a release workflow
  using anchors beside the test workflow, only the test workflow changed. A
  `workbench-go` job with a bumped `uses:` ref was kept and reported; a changed
  `run` line stopped the plan. A Python and Go project at one root with every
  option applied as one checkpoint and reverted exactly; a uv project with a
  nested Go module and `go.work` still planned, with a warning. A uv project
  with `--extensions --gitignore --ci` applied and reverted exactly.
  golangci-lint 2.15.0 reads a configuration from parent folders, and rejects
  `version: 2` in `config verify` while `run` accepts it. Not observed: a CI
  run of the `workbench-go` job on GitHub (setup-go without a `go.sum`, the
  runner's tools), Linux, or a module with a real dependency graph.
- On 2026-11-18, on macOS 27.2 arm64 (Rust 1.99.0, rustup 1.29.3, cargo-deny
  0.20.2, actionlint 1.7.12, gitleaks 8.30.1), with a disposable home and
  scratch Cargo crates and workspaces, using `--local-build` and the
  `--dry-run --json` then `--approve-plan` pair: a crate with no
  configuration got the policy lints, `[profile.dev] debug =
  "line-tables-only"` and `[package.metadata.workbench]` in `Cargo.toml`,
  `rustfmt.toml` (edition 2024), `deny.toml`, `.mbx.toml`,
  `.vscode/extensions.json` and `target/` in `.gitignore`, and a warning that
  no `rust-toolchain.toml` pins the toolchain. `cargo check` printed no
  manifest warning, `cargo fmt --check` passed, rustfmt reported edition and
  style edition 2024 with the file and 2015 without it, `cargo clippy` warned
  on an added `unwrap()` and exited 0 (101 with `-D warnings`), and `cargo
  deny check advisories bans sources` passed while bare `cargo deny check`
  failed on the unlicensed crate (exit 4). A virtual workspace and one with a
  root package each got `[workspace.lints]`, `[workspace.metadata.workbench]`
  and `[lints] workspace = true` in each member without lints, including a
  member reached only through a path dependency and, for the root package,
  the root manifest; a member with its own `[lints]` was named and left
  alone, and clippy passed with no manifest warning. A workspace with its own
  `[workspace.lints]` (`unsafe_code = "forbid"`, `all = "deny"`, comments)
  kept it unchanged, got only the record, the dev profile setting and the
  three files, and named the member that does not opt in; adding the policy
  lints beside `all = "deny"` instead was observed to fail clippy's
  `lint_groups_priority`. An existing `rustfmt.toml`, `.rustfmt.toml`,
  `deny.toml`, `.cargo/deny.toml` and `.mbx.toml` each stayed byte for byte
  and was listed as kept; `rustfmt.toml` beside `.rustfmt.toml` stopped the
  plan. Selecting a member, a `members` pattern naming `vendor/*`, and
  `crates/**` or `../shared` patterns each blocked with their reason. `--ci`
  without `rust-toolchain.toml`, or with two workflows running `cargo test`,
  blocked; with one, beside a release workflow using anchors, only that
  workflow gained `workbench-rust`, which actionlint passed and whose
  commands (`rustup toolchain install`, `cargo fmt`, `cargo clippy -D
  warnings`, `cargo-deny --locked check advisories bans sources`, gitleaks)
  ran clean locally. A bumped `uses:` ref in the job was kept and reported; a
  changed `run` line stopped the plan. A repository with Go and Rust, each
  with its own test workflow, planned both jobs into their own workflows, and
  a uv project with a crate at its root planned both policies in one adapter
  call; a uv project with a crate below it planned Python with a warning. A
  uv project, and a uv project with a Go module, each applied with
  `--extensions --gitignore --ci` and reverted exactly.
  On 2026-11-18, manifests written as dotted keys (`package.name = "a"` at the
  root, `metadata.docs.x = 1` under `[package]`, `[tool]` with
  `ruff.line-length`, `tool.ruff.line-length` at the root) applied with every
  existing value at its own key in `cargo metadata` and `tomllib`, an inline
  `package.metadata` or `tool.ruff` blocked with a prerequisite naming it, an
  excluded crate (`crates/*` with `exclude = ["crates/skip"]`, an exclude
  naming the crate's `Cargo.toml`, an excluded
  parent folder, an excluded path dependency) was left untouched while a
  member named literally under an exclude was configured, each as `cargo
  metadata --no-deps` listed them, and CRLF `Cargo.toml` and `pyproject.toml`
  gained only CRLF lines.
  Every second plan had no files or effects, and every `project revert` left
  every file, folder and mode as before. Not observed: a CI run of the
  `workbench-rust` job on GitHub (the runner's rustup, the musl cargo-deny
  build), Linux, crates with registry dependencies, or `.mbx.toml` read by
  mbx.
- On 2026-11-18, on macOS 27.2 arm64 (Go 1.27.4, golangci-lint 2.15.0,
  Rust 1.99.0, cargo-deny 0.20.2, uv 0.13.7, lefthook 2.2.2, gitleaks
  8.30.1), with a disposable home and scratch Git repositories, using
  `--local-build` and the `--dry-run --json` then `--approve-plan` pair:
  `--hooks --dependabot` on a Go module, a Cargo crate and a uv project each
  wrote `lefthook.yml` and `.github/dependabot.yml` (`gomod`, `cargo` or `uv`,
  plus `github-actions`, weekly at `/`) and listed the `git-hook-checks`
  effect, and the result line named `lefthook install` (on November 28,
  2026, on macOS 27.2 in a disposable home, for a Go module, the result ended
  `Configured the project at DIR` with `hooks  lefthook install turns on the
  Git hooks in DIR/lefthook.yml, once per clone` and `next  cd DIR &&
  lefthook install`). Two and three
  languages at one root got one file of each with every language's jobs and
  one `secrets` job, and `--language go` on the three-language root wrote
  only Go's. A uv project whose dev group has no pytest got no pre-push job
  and a plan line saying so. `lefthook validate` accepted every written file,
  and the written `dependabot.yml` files passed `check-jsonschema` 0.35.0's
  Dependabot schema, which refused a made-up ecosystem. In copies of the
  applied repositories with `lefthook install` run there, `git commit` exited
  1 for a formatting difference, a lint finding and a stale dependency file
  in each language and for a staged synthetic AWS key, and
  `lefthook run pre-push` exited 1 on a failing test. Each of the fifteen
  lefthook main configuration names stayed byte for byte and was listed as
  kept, a second one was named, and a `lefthook-local.yml` was named as merged
  over the written file. An existing `dependabot.yml` stayed byte for byte
  and the plan named the ecosystems it lacked; with `dependabot.yaml` beside
  it the plan named the ignored `.yaml`, and an invalid one stopped the plan.
  Every written `dependabot.yml` has a `minor-and-patch` group per ecosystem,
  and the schema refused an `update-types` value of `tiny`. Every
  `--dependabot` run wrote `.github/workflows/dependabot-auto-merge.yml`,
  which `actionlint` 1.7.12 accepted, listed the `dependabot-auto-merge`
  effect and gave the auto-merge settings warning. Its script, run with
  a stand-in for `gh`, merged at once where checks were required, fell back
  to waiting when that merge was refused, stopped with exit 1 on no other
  check, a failed check, lookups that kept failing and checks that never
  finished, and merged after two passing polls in a row, naming the head
  commit. With gh 2.104.0 and a person's own token, its filter printed `pass`
  for a merged public pull request and `--required` listed 3 checks there and
  failed with "no required checks reported" on a pull request without a
  rule; an existing file of that
  name, and another workflow running `gh pr merge --auto` for Dependabot, were
  kept and listed, and adding the file between the dry run and
  `--approve-plan` exited 4 with nothing written. With the workflow written,
  the Python `--ci` second plan had no changes. Each Renovate
  location (`renovate.json*` at the root or in `.github/`, `.renovaterc*`, a
  `renovate` key in `package.json`) gave the two-bots warning and the file was
  still written. A selection below the repository root, and a uv project
  below the selected root, blocked with their reasons. With every option
  (`--extensions --gitignore --ci --hooks --dependabot`) each language
  applied as one checkpoint. Every second plan had no files or effects, and
  every `project revert` left every file, folder and mode as before.
  lefthook's `*` matched across folders while `go.{mod,sum}` matched at the
  root only; `go mod tidy -diff` failed offline with an empty module cache,
  and `uv lock --check` passed offline with an empty cache until a manifest
  changed. A `pyproject.toml` or `Cargo.toml` record whose `schema_version`
  is `2`, `"1"`, `1.0` or missing stopped the plan naming the record's table
  and manifest. On a public GitHub repository with no branch rule (Nov 18,
  2026), Dependabot answered the grouped configuration with one pull request
  of eight Go module updates and closed its five single ones; the auto-merge
  job (without the branch deletion) read the checks with its own token,
  waited for the 15 CI checks to pass and squash-merged it, and the merged
  branch stayed although "Automatically delete head branches" was on. Not
  observed: Linux, a Dependabot run on GitHub (grouped pull
  requests on a private repository, the workflow's token reading the checks
  there, `gh pr merge --auto` with a required check, or the job deleting the
  merged branch), a Go module
  or crate with registry dependencies in the hooks, or lefthook installed by
  the machine step.

### Costs

- On 2026-10-01, a WSL2 host's full Codex history (thousands of rollouts, tens
  of gigabytes) was ingested into an empty scratch ledger held in memory in 18
  seconds and into one on the host's disk in 24 to 26 seconds; its responses
  and tier tables were byte-identical to those of a ledger built in two runs
  whose second finished half-written rollouts. A second run with nothing new
  took 0.3 seconds. Per-model response and token counts matched an
  independent Python count for one record-era month and one legacy month,
  apart from responses timestamped on the first of the next month in UTC whose
  rollouts sit in the previous month's dated folders: the script dated them by
  folder and that run's report by UTC time. The report splits days and months
  in the machine's time zone (target; the comparison has not been repeated). The
  Codex hooks rendered from the `both` role were all `trusted` in Codex's own
  `hooks/list` (app server 0.159), with `currentHash` equal to the
  `trusted_hash` the config merge wrote, and the hash Codex had recorded for
  an existing approved `UserPromptSubmit` hook was reproduced exactly.
  Applying them to a real machine is not yet observed.
- On 2026-10-01, the same host's Claude Code transcripts and Codex rollouts,
  read through links, were ingested read-only into an empty scratch ledger, and
  an ingest without the nested-subagent root walk ingested the same files into
  another: both held the same rows, and no row's time, model, project, session,
  tool or counts differed. The Codex rows took their plan from their rollouts.
  On that first ingest every Claude Code row had email and subscription
  `unknown`, as no sign-in had been observed yet, and each Codex row carried a
  plan, an email, both or neither as its rollout named them. Rows of depth-2
  subagents of Codex 0.118 to 0.134, which that ingest stored under their parent
  thread, were stored under their root thread; no row's root names a thread that
  has a parent. Ingesting the rollouts that are not a parent of another first
  and the parents second, or the parents first, gave the same roots and
  attribution as one pass. A simulated `SessionStart` hook for a synthetic
  Claude Code session stored one `session_accounts` binding, and the session's
  rows took `session` evidence for both email and subscription; a second session
  with no hook took `observed`. The hook process returned in under a tenth of a
  second. A hook naming a Codex rollout bound a Codex session, and one naming a
  path under neither tool logged that the session was not bound. `agent costs status`
  reported Claude Code hooks as `missing (workbench apply)` for a settings file
  with the old `async` hooks and `ok` for the synchronous ones. The real Claude
  Code sign-in was not read in this run (a synthetic `oauthAccount` stood in),
  and a running session's behavior after a `/login` elsewhere is not observed.

- Fast-mode Claude Code responses are priced at `@fast` rates, a specific rate
  row beats a family row, the ledger is created 0600 in a 0700 folder, and the
  headline counts the rows the table shows (target; not yet observed on a real
  ledger).
- `workbench migrate` and the apply's **Move Workbench's files** step
  move the costs files out of the `claude-costs` folders into Workbench's
  runtime folders with every ledger row, the import worker moves them by
  itself after an update, and the old completion and `claude-costs` script
  caches are deleted (target). On 2026-10-16, in a Linux container (kernel
  7.0.14-linuxkit, Docker 29.8.2, Ubuntu 24.04 arm64) with a disposable home
  whose old files v0.1.25 wrote by ingesting a synthetic transcript,
  `workbench migrate --dry-run` listed three pending migrations, `migrate --probe`
  printed one line for each, and `migrate --dry-run --json` then
  `--approve-plan DIGEST` moved the ledger and both price caches, deleted
  the old import log and lock, the completion cache and
  the old script's cache, removed every `claude-costs` folder, and wrote
  `migrations.json`. The new folders were 0700 and the files 0600, the
  ledger's row count in every table matched the count before the move, and
  `integrity_check` returned ok. With the data folder on a tmpfs, the ledger
  took the copy path across filesystems, with the same row counts and
  `integrity_check` ok. With old and new ledgers both present, both stayed
  unchanged, the output named them, the other migrations still ran, and
  `migrate` and `migrate run` exited 4. `apply --local-build
  --dry-run` showed `checking migrations` and `migrations: 3 to run` (or `1
  needs attention` for the conflict), and with nothing pending `migrations:
  none to run` with the step under "Already set", on a home on ext4 and on
  the container's overlay root. The apply's migrations script, the import
  worker's own move and macOS were not observed.
- The costs files live in `agent/costs/` of the data and state folders and
  the guard's in `agent/guard/` of the state folder. Migration
  `0007-agent-folders`, and every costs and guard entry that holds the
  folder's lock, moves an old `costs/` or `guard/` folder there whole, in one
  swap with a 0600 file holding the identifier of the system's start, which
  stays at the old path until the machine restarts (target). On 2026-11-22,
  on macOS (APFS) in a disposable home holding `costs/` in the data folder
  and `costs/` and `guard/` (a log and an empty `notes/` folder) in the state
  folder, `migrate --dry-run` listed the three moves as pending, and
  `migrate --dry-run --json` then `--approve-plan DIGEST` moved each folder
  whole under `agent/` and left at each old path a 0600 file holding
  `kern.bootsessionuuid`; a second `migrate --dry-run` listed the migration
  done. On 2026-11-23, in a Linux container (kernel 7.0.14-linuxkit, Docker
  29.8.2, Ubuntu 26.04 arm64) whose image held the three old folders, the
  first pre hook and the first `agent costs status` each took the folder's
  lock once and met `EXDEV`; later hooks, `agent costs status` and `migrate`
  took no lock and tried no swap, and `migrate --dry-run` listed the
  migration done, naming each folder as left in use where it is. The same
  folders made at run time in that container moved under `agent/` at the
  first pre hook and `agent costs status`. On 2026-11-24, in a container of
  the same kernel, Docker and Ubuntu whose image held the old guard folder,
  the first session hook took its lock once, met `EXDEV` and marked the
  folder with its device and inode; the next took no lock and tried no
  swap; a `cp -a` copy of the marked folder, carrying the mark, put in its
  place at run time moved under `agent/` at the next session hook. On macOS
  (APFS), a folder given the mark refused to move and a `cp -R` copy of it,
  carrying the mark, moved. On 2026-11-24, on macOS (APFS)
  in a disposable home and in that container, each rebuilt from nothing
  twice with `v0.1.32-rc.9` installed by its published `install.sh`, with
  its watcher guarding a command holding 200 MB and a detached program,
  its costs hook and import worker running every second and another
  process holding the ledger open, `update` installed a local bundle of
  this build. Where the guard hooks ran the installed command, rc.9's
  watcher handed over, the new watcher moved the guard folder before its
  first tick, the first costs entry of the new build moved both costs
  folders, all within about a second of the new link (0.4 s on macOS, 1.1 s
  in the container), and each old path then held the 0600 file. Where they
  ran a copy of rc.9's executable, so its watcher never handed over, and
  another process held the import lock at the old path, the new build's
  hooks, `agent costs` and `agent costs status` used the old folders, the
  new hooks' commands joined rc.9's watcher, and `migrate --dry-run` named
  each folder as left to the import
  or the watcher running in it; once the lock was let go, the next costs
  entry moved both, and once that watcher ended, the next pre hook moved the
  guard folder and started a watcher, which took over every command noted
  in the old folder. The detached program, known only to the watcher that ended,
  was held with no call on macOS and not tracked in the container, where a
  stamp alone ties nothing. In every run the process holding the ledger
  open kept reading it, with every row, across the move, and after the
  moves rc.9's hooks exited 0 and its import worker exited 1, each meeting
  the file at the old path and writing nothing. Not observed: an old folder
  beside one in use, HFS+ and WSL2.
- The official prices an import downloads are kept in the ledger (schema
  version 6, tables `prices` and `price_lists`). A version 5 ledger is
  upgraded in place in one transaction that keeps every row and fills those
  tables from the `<tool>/rates-official.json` files beside it; a file that
  is missing or cannot be read fills nothing, and the import downloads that
  list. Migration
  `0008-price-lists` deletes the list files only after it has opened the
  ledger, or when there is none (target). On
  2026-11-22, in the same disposable home, with a price list and no ledger,
  `migrate --dry-run` listed `0008-price-lists` as pending, and the same
  `--approve-plan` run deleted the list and the tool folder it left empty.
  On 2026-11-24, in each of the four updates from `v0.1.32-rc.9` above, the
  version 5 ledger its import worker wrote from synthetic transcripts read
  as version 6 within 2 seconds of the new link, with every row of every
  table kept, compared row by row (in the two with a handover, two latest
  sign-ins moved forward, as a repeated sign-in does), and 66 prices and
  both list addresses taken from the two list files. `agent costs --until`
  a time before the update, as text, `--csv` and `--by model --csv`,
  printed the same bytes before and after. `migrate --dry-run --json` then
  `--approve-plan DIGEST` deleted both lists and their folders, a second
  `migrate --dry-run` listed the migration done, and `doctor` exited 0.
- The ledger keeps each repeated name once and each time as a number
  (schema version 7, ADR 21). A ledger of version 1, 2, 4, 5 or 6 is
  upgraded in place in one transaction that converts every row and checks
  every converted row against its old one before it commits; a value it
  cannot convert refuses the upgrade and leaves the file as it was. The
  upgrade then compacts the file once with `VACUUM`, and each import worker
  retries a compaction that failed. On 2026-11-25, on macOS (APFS) in
  disposable homes, with copies of a real version 5 ledger of 1,587,060
  responses and 106,759 rows waiting for a Codex tier, with the release
  before (`v0.1.32-rc.10`'s source) against this build:
  - `agent costs status` upgraded a version 6 copy of 980,914,176 bytes in
    23.4 to 25.8 seconds, its compaction included, using 73 MB of memory at
    its peak (timed apart on the version 5 copy: the conversion and its check
    20 to 24 seconds, the compaction 1.5 seconds). The file then held
    205,443,072 bytes, about a fifth, with no free pages, and
    `integrity_check` returned ok. Meanwhile the ledger's folder grew to
    1,367,744,512 bytes, and the volume held at most 593 MB more than
    before, `VACUUM`'s temporary copy included.
  - On 2026-11-27, at a terminal (a pseudo-terminal in a disposable home),
    the open that upgraded a copy printed on stderr a header, a status line
    naming each step (the conversion, the check of every row, the
    compaction) and then `✓ Ledger upgraded` with its time, for `agent costs
    status`, `agent costs rates` and `agent costs` before its view, and the
    same steps in the status line of `agent costs ingest --worker`. On a copy
    with one row the conversion refuses, the line ended as `✗ Ledger upgrade
    failed` before the error, and the copy kept its version. `status
    --json`, `ingest --worker --quiet`, `status` with stderr to a file and
    the worker a hook started printed none of it, and `status` with stdout
    to a file wrote there the same bytes as the build before.
  - 58 runs of `agent costs` (both tools; every `--by`; `--since` and
    `--until` cutting inside a millisecond; `--top`, `--sort`, `--all`,
    `--detail`, `--tokens`, `--no-rollup`, `--csv`, `--json`), `agent costs
    status`, `status --json`, `rates` and `rates --json`, by the release
    before on the copy before the upgrade and by this build after, in the
    same home, printed the same bytes on stdout and stderr except the
    ledger's size in `status`. The 14 report pages and 157 drill-down pages
    of the view, drawn at 140 columns with their JSON, were the same 8.0 MB.
    Windows relative to now (`10m`, today) were not compared.
  - The corrections, run by an import with no transcripts in the same
    home, left the same 1,587,060 responses and 106,759 waiting rows,
    decoded and compared row for row, from each of these starts: a copy with
    `accounts_checked` and `tiers_checked` deleted; one in which, beyond
    that, 113,619 accounts and 109,032 plans had been reset, 301,713 plans
    named by transcripts dropped, 493 tiers stripped and 21,356 set wrong,
    and 161,166 Codex subagent rows put back under their own thread (the
    import changed 576,495 rows); one where the account resolution ran
    scoped, with the Claude Code watermark moved back, three sessions and a
    Codex thread noted unresolved, a subscription missing from the owned
    list and the accounts of 404,415 rows reset; and one with an account
    mark noted and 109,031 inferred accounts reset. In the scoped runs the
    rows given back were exactly those the notes cover: the 2,570 reset rows
    of the noted sessions and none of the other 106,461, the 4,588 of the
    noted Codex thread, all 154,302 of the subscription missing from the
    list, of another subscription all 75,426 after the watermark and before
    it only the 474 in noted sessions (of 174,687), and for the mark the
    67,705 reset rows from one time on and none of the 41,326 before it, the
    cut falling between 20:42 and 21:25 UTC on the day before the mark.
  - The writes: the release before imported 210,000 synthetic responses
    into the version 6 copy; a second set of transcripts then held copies
    of 20,000 of them (half earlier, larger and naming an organization,
    half later, smaller and naming none), more lines in 100 sessions, 100
    new sessions, Codex subagents waiting for their root's tier both ways,
    forks copying a parent's response, and tier changes. The release before
    importing that set into its ledger and this build into the same ledger
    upgraded left the same 1,824,360 responses and 108,759 waiting rows,
    row for row: 10,000 rows changed, as the earlier copies decide, and
    27,300 were added.
  - Times, release before against this build, the reports the best of four
    runs: `agent costs --tool claude --all` 2.21 and 1.77 seconds, with
    `--by model` 2.25 and 1.63, `--json` 2.19 and 1.61, `--since` a month
    1.92 and 1.53, `--tool codex --all` 0.54 and 0.50, `status` 2.29 and
    1.93, `rates` 0.04 both; the 171 pages 3 min 16 s and 2 min 35 s; an
    import with nothing new 2.9 and 2.1 seconds; a full resolution 6.1 and
    3.2, of the perturbed copy 16.9 and 8.9; the scoped ones 9.3 to 9.6 and
    5.2 to 5.3, and 6.8 to 7.7 and 3.0; the second set of transcripts (635
    files, 47,305 records) 11.1 and 14.1 against 6.1 and 6.1. `EXPLAIN
    QUERY PLAN` showed every statement on the responses and the waiting
    rows that searched an index before searching one after, the account
    resolution's open rows through the partial index, and the report and
    the group scans reading the table.
  - A report of this build started 3 seconds into the upgrade waited 17.95
    seconds and printed the bytes the release before printed from the
    version 6 file; a report of the release before started at the same
    moment read the version 6 file and printed them in 2.2 seconds. After
    the upgrade the release before exited 2: `schema version "7", this tool
    needs 6`.
  - The update: in a disposable home, `v0.1.32-rc.10` installed by its
    published `install.sh` imported synthetic transcripts of both tools (a
    Claude Code session the session hook bound, a response copied into two
    more files with an earlier time and stronger evidence and with a later
    time and weaker, Codex subagents waiting for their root's tier in both
    ways, a fork whose copy of its parent's response is dropped). An import
    worker of that release that had committed rows waiting for a tier was
    paused (`SIGSTOP`) while `update --bundle` installed a local bundle of
    this build (`v0.1.32-dev.1`) and this build upgraded the ledger, then
    resumed: its next commit and its account pass failed on the missing
    `session_id` column, writing no row, and its tier check, which finds no
    row of version 7, cleared `tiers_unresolved` and stored `tiers_checked`
    `1`. The next import of this build checked every waiting row, and the
    ledger then held the same 207 responses and 40 waiting rows, row for
    row, as a home where the release before imported everything; a build
    that took `1` as checked left 10 rows at the wrong tier. The fork's copy
    crossed the upgrade unchanged and the next import dropped it.
  - With `compact_due` set on a version 7 copy and its write lock held for
    8 seconds, an import worker logged `the ledger is upgraded but not yet
    compacted: compacting the ledger: database is locked (5)
    (SQLITE_BUSY)`, finished its import (exit 0) and kept the key; the next
    worker compacted the file to no free pages and deleted the key, and
    `integrity_check` returned ok.
  Not observed: Linux, WSL2, and a ledger upgraded in place on a real
  machine.
- On 2026-11-24, on macOS and in the Linux container, Python's `sqlite3`
  (SQLite 3.50.4 and 3.46.1) opened the ledger read-write, read it and
  closed it again and again, as the `sqlite3` shell does, while an import
  worker read 1,000 synthetic transcripts (200,000 responses, in 10.8 and
  6.7 seconds) and then while a costs hook ran every second for 45
  seconds. At each of the reader's closes while the long worker held the
  ledger (77 and 603), the worker kept SQLite's shared lock and the `-wal`
  stayed at its name; a stand-in holder that drops its own locks was caught
  at every close (80 and 771). Of the closes that met a hook's worker with
  the ledger open, none of 47 on macOS and 5 of 944 in the container found
  the `-wal` gone; in a second run in the container that named the
  worker's open files, each such worker held the live `-wal` and `-shm` or
  none, and no worker ever held a deleted one.
  After one more import the ledger held all 200,000 responses, the 47 the
  hooks' session wrote and every earlier row, and `integrity_check`
  returned ok.
- An approved plan binds Workbench's runtime folders. On 2026-10-16, on macOS
  in a disposable home with synthetic answers, `apply --local-build --dry-run
  --json` gave a different `plan_digest` for each of two `WORKBENCH_DATA_DIR`
  values and the same digest for the same folder twice, and `apply
  --local-build --approve-plan DIGEST` with the digest from one folder, run
  under the other, exited 4 (`Approval digest does not match the current
  plan; review a new plan`; this build prints `The approved digest does not
  match the current plan` with the dry run and the approval of the same run
  as its two fix lines) before applying anything; `migrate
  --approve-plan` under another data folder exited 4 the same way.
- On 2026-10-16, on macOS, the Claude Code and Codex hooks rendered with
  Workbench's bin folder: `render-check.sh` with the default bin folder rendered
  byte-identical to hooks with the fixed `~/.local/bin` path, a bin folder
  holding a space planned Claude Code settings +5/−5 lines, Codex `config.toml`
  +4/−4 and `hooks.json` +4/−4, with the quoted path on every hook and Codex
  trusting each by its hash, and switching back rendered identical. Its stage
  "hooks follow a bin folder with a space" passed, and failed against hooks with
  the fixed path (9 `BIN FAIL` lines). `agent costs status` with a spaced, quoted bin
  path reported both tools' hooks `ok`, and `missing` when the Claude Code path
  was altered.
- On 2026-11-27, in disposable homes, Codex 0.163.0 and 0.172.0 (macOS arm64,
  and Linux arm64 in a container without network) listed every hook rendered
  from the `both` role as `trusted` in `codex app-server`'s `hooks/list`, with
  each `currentHash` equal to the `trusted_hash` the config merge wrote.
  Rendered with only the home chezmoi renders with, as `render-check.sh` does,
  the hooks were `untrusted` when `$HOME` reached that home through a symlink,
  or `CODEX_HOME` named `~/.codex` through one, because Codex keyed them by
  that other spelling of `hooks.json`. Rendered with the `codex_hooks_files`
  answer Workbench computed for a `$HOME` through a symlink, both releases
  listed them `trusted` with `$HOME` through the link, with `CODEX_HOME` set
  to `~/.codex` through it, and with `$HOME` the real folder, and `doctor` and
  `agent costs status` reported them `ok`; on the config rendered without the
  answer they reported them `untrusted`, as Codex did. A config Codex had
  rewritten itself (`codex mcp add`, `codex features enable`) kept every trust
  entry, and the next merge left them all `trusted`. Applying them to a real
  machine is not yet observed.
- On 2026-11-27, in disposable homes without network, the hooks rendered with
  a `workbench` that is not there: Claude Code 2.1.332 (`-p`, stream-json hook
  events) reported the ingest `SessionStart` hook as exit 127 `error` and
  printed `SessionEnd hook [...] failed: /bin/sh: ...: No such file or
  directory`, and Codex 0.172.0 (`codex exec`) printed `hook: SessionStart
  Failed`, while the guard hooks, which end in `|| true`, succeeded. With the
  ingest hooks also ending in `|| true`, every hook succeeded in both tools,
  with nothing on stderr from Claude Code, and Codex listed all five as
  `trusted`. In the same Claude Code release a `SessionStart`,
  `UserPromptSubmit` or `SessionEnd` hook that exits 0 shows no notice
  whatever its stderr, interactively or with `-p`, and a `SessionStart` hook
  that exits otherwise shows `SessionStart:startup hook failed` with its
  stderr. Run as
  the tools run them, each hook exited 0 with nothing on stdout or stderr in
  under 0.5 seconds; the ingest hook's one stderr line for a runtime folder
  that is not private also came with exit 0.

### Agent command guard

- Before the guard was built, the command-shape facts it matches on were
  recorded on macOS with Claude Code 2.1.299 (`claude -p`) and Codex 0.162.0
  (`codex exec`), using throwaway hooks: each shell command is its own process
  group directly under the agent, a post hook's text reaches the model, and
  `tool_use_id` is the same in a call's pre and post hooks (the
  [guard design](superpowers/specs/2026-10-14-agent-command-guard-design.md),
  section 2). Those probes did not run the guard.
- On 2026-10-14, the unit tests of the two pure decisions (which processes are
  an agent's command, and which processes a stop may signal) passed on macOS
  and in a Linux container, and the Linux-only readers compiled and linted for
  Linux without being run. A macOS smoke check in an isolated state folder,
  with a fake agent standing in for Claude Code and Codex and
  `WORKBENCH_GUARD=dry-run`, tracked one shell command and one single simple
  command once each, never tracked a denied call's command again, left
  `guard/` at 0700 and its files at 0600, and started a fresh watcher when the
  previous one was killed. The hooks exited 0 with no output for malformed
  input, unknown flags and a relative state override, and, under a release
  that has no `guard` command, exited 0 with `unknown command "guard"` on
  stderr (the `|| true` hides only the exit status). `render-check.sh` passed
  for the personal, work and both roles in pinned and latest modes and for the
  static WSL simulation: the rendered Claude Code settings carried the
  `PreToolUse`, `PostToolUse` and `PostToolUseFailure` hooks, the rendered
  Codex hooks carried `PreToolUse` and `PostToolUse` with trusted hashes, and
  a stale managed guard hook in an existing settings file was replaced while a
  user's own hook was kept.
- On 2026-10-17, on macOS in an isolated home with two locally built release
  bundles installed by `workbench update VERSION --bundle FILE` and
  `WORKBENCH_GUARD=dry-run`, a fake agent's `sleep` was tracked; installing
  the second release made the watcher hand over about a second after the
  update finished (`handover` in `agent guard logs`), and the new watcher tracked
  the same command. `pgrep` sampled every 20 ms showed the new watcher beside
  the old one only for the hand-off, before the old exited. A dangling
  `workbench` link, a file that is not executable and a build without
  handover each left the old watcher running with one logged line; pointing
  the link back at the running release did nothing, and a downgrade handed
  over once. A watcher started afresh matched a command that began before
  it. In a Linux container (Debian, arm64), switching the `workbench` link
  between two builds handed over the same way, the new watcher tracked the
  command, and a dangling link was logged once; there the release was not
  installed through `update`.
- On 2026-10-17, after the process, memory and machine readers the guard and
  the planner share moved into one package per system, the same commands gave
  the same output as before the move: `doctor`, `apply --local-build --dry-run
  --json` in a disposable home with synthetic answers (the same `plan_digest`)
  on macOS and in an Ubuntu 24.04 container as uid 1000, the Linux `answers
  import FILE --dry-run --json` plan, and `render-check.sh personal
  pinned wsl`; the macOS plan differed only in the answers-file path it
  quotes.
- On 2026-10-17, on macOS in disposable homes with a fake agent and
  `WORKBENCH_GUARD=dry-run`, `workbench agent guard logs` printed one line per event
  (time, level, event, then `id=`, `agent=`, `subagent=`, `project=`, `by=`,
  `dry_run=`, `took=`, `size=`, `peak=` and `cmd=` where they apply, the
  command quoted when it holds a space), a `running` line for a command still
  running after 5 s under `--follow`, the log's own records under `--json`,
  and `No guard events since …` (exit 0) for an empty `--since` window.
  `NO_COLOR` and piped output dropped the color.
- On 2026-10-17, on macOS in disposable homes, `workbench agent guard` ran
  against a fake agent's commands, dry run first. It listed four commands in
  four folders newest first with their project, the subagent of the one a
  subagent ran, their memory and peak, and kept the selection on its row as
  rows arrived above it. Tagging two rows and stopping them logged both stops
  as `by=you dry_run=true` and left the commands running. Details showed the
  folder, full ID, a memory graph and the process tree, and `k` there opened
  the same stop menu. Below 60 columns the view asked to be widened; at 60 it
  showed ID, status, time, memory and command, at 75 also agent and peak, and
  at 90 every column. `NO_COLOR` dropped the color and kept bold and faint,
  and an ASCII locale replaced the marks. Live, a polite stop of a command
  that ignores SIGTERM showed `◌ stopping`, then `✗ stopped` after the SIGKILL
  5 s later; a forced stop showed `✗ stopped` within two seconds; `k` on a
  finished row answered `already finished`; and each post hook returned
  `Stopped by you (workbench agent guard).` as `additionalContext`. A stop
  sent by a command the agent ran was refused (`not allowed`). A client that
  stopped reading was disconnected while another kept receiving one snapshot a
  second. The view stayed connected through a handover, in which the socket
  was passed to the new watcher rather than recreated. When the watcher was
  killed it showed `○ not running` with the last rows dimmed and reconnected
  by itself when the next hook started a watcher. Against a stand-in watcher
  that speaks another protocol version, the view said to run `workbench
  update`. With `CLAUDECODE=1`, without a terminal, with `--non-interactive`
  or with `--json`, it exited 3 before opening the screen.
- On 2026-10-18, on macOS in a disposable home with a fake agent under
  `WORKBENCH_GUARD=dry-run`, `workbench agent guard` drew the four-line
  header: the brand, `● watching` and the clock on the first line, the counts
  with `mem 7.9/16 GB`, the largest peak and `swap 4.5/6.0 GB` on the third,
  and the dry-run notice on the fourth. The `mem` figure matched `vm_stat`
  (anonymous less purgeable plus wired plus compressor pages, times the page
  size) read a second apart. `→` and `l` opened the selected command's
  details, `←` and `h` closed them, `←` closed the stop menu, and the key
  lines read `enter/→ details` and `esc/← back`. At 60 columns the count line
  dropped the swap; at 60×11 the stop menu drew below the header, and at 10
  lines the view asked for 11. The escape codes carried the pinned colors
  (the running mark and the INFO label green, the dry-run notice gold, the
  agent clay) at 24-bit and 256-color depth, `agent guard logs` colored the level
  label alone with the agent in its hue and the event and `id` plain, and
  `NO_COLOR` printed plain text.
- On 2026-10-18, in a Debian container (`python:3-slim`, arm64) capped at
  2 GiB as uid 1000 with the same fake agent, the view's header read `mem 63
  MB/2.0 GB`, the container's `memory.current` less its `inactive_file`
  over its limit, and `→`, `h`, the 60-column count line, the pinned colors
  and `NO_COLOR` behaved as on macOS; `agent guard logs` colored the level and the
  agent the same way.
- On 2026-10-17, in an Ubuntu 24.04 container (Docker 29.8.2, kernel
  7.0.14-linuxkit, arm64) capped at 2 GiB, as uid 1000 with a disposable home
  and Python added to the container for the stand-in agent, whose commands ran
  in Claude Code's bash shape, `workbench agent guard` ran through `docker
  exec -it` with the same results as on macOS: four dry-run rows with project
  and subagent, a tagged pair stopped as `by=you dry_run=true` with the
  commands still running, details with the process tree, the narrow layouts,
  then a live polite stop of a command that ignores SIGTERM (`◌ stopping`,
  `forced` 5 s later, `✗ stopped`), a forced stop, `already finished` on a
  finished row, and the stop reason from both post hooks. The header showed
  the machine's figures on the first screen (`11 GB of 11 GB available`) and
  the container's limit after that (`1.9 GB of 1.9 GB available`). Pointing
  the home's `workbench` link at a second build while four commands ran and
  three finished rows were shown handed over about a second later: the
  header's release changed, every row, peak and the largest peak stayed, a
  running row's memory graph kept its earlier readings, and `agent guard logs`
  showed one `handover` line naming both releases. Killing that watcher showed
  `○ not running`; the next hook started a fresh watcher and the view
  reconnected by itself. Without a terminal and with `CLAUDECODE=1` it
  exited 3.
- On 2026-10-17, with ten tracked `sleep 60` commands, sampling `ps` every 10
  s for a minute, the watcher used 0.41 s of CPU (about 0.7 %) at 30–31 MB
  resident on macOS and 0.39 s (about 0.6 %) at 22–24 MB in the Linux
  container above; the open view used 0.42 s (about 0.7 %) at 28–31 MB on
  macOS and 1.15 s (about 1.9 %) at 26–27 MB in the container.
- On 2026-10-16, on a Mac (macOS 27.0) with 42 % of memory free and swap in
  use, `kern.memorystatus_vm_pressure_level` read 2 (warning) on 6 of 6
  samples over about 9 seconds, and a dry-run watcher that called for a
  polite stop at warning logged memory as low on its first tick, so the
  guard stops at critical (4) only. With Claude Code 2.1.300 on macOS a
  background `Bash` call ran as `/bin/zsh -c '<export and setopt lines> && eval '…' < /dev/null
  && pwd -P >| /tmp/claude-…-cwd'`, a direct child of `claude` leading its
  own group, and the tool returned while it ran; a dry run of the hooks with
  that shape tracked the command, the background post hook marked the note
  posted, and the watcher dropped it when the command ended.
- On 2026-10-16, in a Debian container with the agents signed in through
  short-lived access tokens only and `WORKBENCH_GUARD=dry-run`, each agent
  ran four shell calls: `sleep 2`, `sleep 5` in the background (Claude Code
  `run_in_background`; Codex polling it with `write_stdin`), `bash -c 'sleep
  3; true'`, and an executable `#!/bin/sh` script that `exec`s `sleep 3`.
  Claude Code 2.1.301 (`claude -p`) had all four tracked and left no notes.
  Codex ran with its sandbox off (`--dangerously-bypass-approvals-and-sandbox`)
  and on (`-s workspace-write`, through `codex-linux-sandbox` and `bwrap`):
  Codex 0.163.0, which sets `CODEX_TOOL_CALL_ID`, had 8 of 8 calls tracked,
  and Codex 0.162.0, which does not, 6 of 8, both misses the script, logged
  `ended unmatched`. Without the sandbox chain in the match (section 2), none
  of the sandboxed Codex 0.162.0 calls was tracked. `versions.toml` pins
  Codex 0.163.0 and Claude Code 2.1.301, the versions observed here.
- On 2026-10-16, a stop under real memory pressure was observed on Linux in
  a Docker 29.8.2 container (kernel 7.0.14-linuxkit, arm64,
  `python:3.12-slim`) limited to a 1 GiB cgroup v2 with no swap. A stand-in
  agent ran the real pre and post hooks in Claude Code's spawn shape, with a
  64 MiB unmatched child, a 96 MiB background command and a command growing
  by 32 MiB every 0.2, 0.1, 0.05 or 0.01 s. The guard read the cgroup's
  figures and stopped the growing command with SIGTERM alone at "0.1 GB of
  1.0 GB available, no swap" in every run (four at 0.05 s). The kernel killed
  nothing (`oom_kill 0`), the other two processes stayed alive, the post hook
  returned the stop reason as `additionalContext`, and the cgroup's peak was
  989–1057 MB of 1074 MB. With `WORKBENCH_GUARD=dry-run` the watcher logged
  the stop it would make and the kernel then killed the command (`oom_kill
  1`). Without the cgroup reading, on machine-wide figures only, the watcher
  logged no stop and the kernel killed the command. A command allocating without pause
  filled the last 10% faster than the 100 ms minimum tick and was killed by
  the kernel. That is a limit of any polling guard, not of the threshold.
  The 10% available line is settled for a confined cgroup; the 5% forced
  line, the swap conditions, the pressure condition with its 20 s hold and
  the machine-wide Linux figures were not exercised. With the stand-in agent
  as the container's PID 1, the guard stopped the command as above; a hook
  that took no PID 1 for an agent found none, and the kernel killed the
  command.
- On 2026-11-14, on macOS, detached work was checked with Claude Code
  2.1.325 (`claude -p`) in throwaway sessions whose settings held only the
  guard's hooks, with an isolated state folder, and `workbench agent guard`
  driven in a private terminal. A command that double-forked a sleeper gave
  a `detached` row naming its agent and the call that started it, and,
  through a subagent, the subagent too; a person's stop from the view ended
  it (`◌ stopping`, then `✗ stopped`), and the session's reply quoted
  `Stopped by you (workbench agent guard)`, from the main session and from
  the subagent. A command that left `/bin/sleep` running when it returned
  gave a row with its call, held `young` for ten seconds and `unread` after;
  its details read "The guard will not stop this itself: its setting cannot be
  read. You can stop it here.", and a person's stop ended it.
- On 2026-11-14, on macOS, in Claude Code 2.1.325 sessions set up the same
  way, a detached program whose root exited while its child kept running
  stayed one row with its call and peak (9 MB) and was measured
  from the child (1 MB); the ID column moved to the live child's PID, the
  log and the details' "In the log" line kept the first label, and a
  person's stop from the view ended it. A command that returned at once,
  leaving a sleeper, gave a row with its call, in the main session and
  through a subagent with its subagent, and the call was neither logged nor
  shown as `unmatched`. With a fake agent, a `sleep 4` call under `/bin/ksh`,
  a shell no matching rule knows, was still logged `unmatched`, while the
  same text under zsh was tracked and ended. When an agent exited while a
  unit whose program hides its environment and one whose program shows it
  were tracked, both ended at the same tick with no reason and showed
  `✓ done`, in a real session and with a fake agent; the processes kept
  running, forgotten, not stopped.
- On 2026-11-14, on macOS, an app a command opened with `open -gj -a
  Calculator` and a sleeper a second `PreToolUse` hook double-forked, carrying
  `CLAUDE_PID` and no call stamp, gave no row and no log record, under a real
  Claude Code session and under a fake agent. A real nested Claude Code
  session a fake agent's command started with `nohup … &` was detached work
  in no snapshot, whether the command stayed four seconds or
  returned at once; when it returned at once, the log held the session for
  one second as detached work that ended with "its root is an agent", and
  the call, which ended before the watcher its own pre hook started was up,
  was never tracked. With a stand-in nested session, a readable sleeper it
  left detached before its session hook ran was a `detached` row of the
  outer call, held `young`, and ended in the log with "what started its root
  is not this call's work" once the session registered, while the sleeper
  kept running.
- On 2026-11-16, on macOS, with a fake agent and a watcher on a state folder
  of its own, a command that left `sleep 600` detached and ended after four
  seconds was in the snapshots 20 and 75 seconds after it ended, as `done`,
  with the sleeper as detached work naming its call; 30 seconds after the
  sleeper was ended both were still there, finished, and 72 seconds after
  it both were gone while another command of the agent still ran. No
  snapshot held a row for the agent or a split of the memory in use. The
  view drew sample rows with each detached program under its command, in a
  132-column and a 60-column window and with `LC_ALL=C` (`|-` and `` `- ``
  for the tree marks). A watcher built from `v0.1.32-rc.1`, tracking such a
  sleeper 20 seconds after its command ended, handed over to this build when
  the installed file was replaced: the new watcher showed the sleeper once,
  with its call, and still held the command's row 90 seconds after the
  command ended, with no row for the agent, and the log held no error.
- On 2026-11-14, on macOS, under bash, with a fake
  agent, a program left detached by a call with `WORKBENCH_GUARD=off` as a
  command prefix and three arguments, which then rewrote its title, gave no
  row, while the same program without the prefix gave a `detached` row with
  its call.
- On 2026-11-14, on macOS with fake agents, a watcher running from a copy of
  the binary handed over to a build of another version while a detached unit
  was tracked: the new watcher showed the unit once, with its call and the
  peak measured before the handover (69,681,704 to 69,714,448 bytes, its
  memory then 6,586,848 to 6,734,304), logged `tracking` for it once, and
  held it `young` for ten seconds after the adoption. A session without
  hooks, protected only by a readable child's stamp inside a tracked call,
  was never signalled by a person's stop of that call sent right after a
  handover, in three runs; the stop reached the new watcher's second tick,
  and the first tick is pinned by the
  `aStampNamedAgentIsProtectedFromTheFirstTickAfterAHandover` row of
  `TestWatcherKeepsWhatNoCallStartedOutOfItsOwnStop`. Detached work a
  nested session left before it registered was carried across a handover
  with its call and ended with "what started its root is not this call's
  work" when the session registered.
- On 2026-11-14, on macOS with a fake agent, in a handover with the
  ancestry store full, measured with timing lines added to the handover, the
  old watcher wrote 4,054,865 bytes for 16,012 entries in 9.1 ms and the
  next watcher's read ended 1 ms after the write, with no `error` record;
  and 50 fake agents, each timed to exit in the 36 ms before the tick at
  which the watcher first looks at it, left no "cannot follow an agent's
  forks" record and no `WARN` or `ERROR` record. How many of the 50 exits
  fell in the moment macOS no longer hands out an exiting process was not
  counted.
- On 2026-11-14, on macOS with Codex 0.169.0 (`codex exec`) and a throwaway
  Codex home holding the guard's hooks, a sub-second command that left a
  sleeper in a session of its own (`setsid`) gave a `detached` row with the
  call's ID, held `young` and then cleared, and the unit ended once the agent
  was gone; the session's agent file existed while it ran and was removed
  after. A plain `&` sleeper, in its command's process group, was gone at the
  end with no `stopping` record: inferred to be ended by Codex itself, not
  observed.
- On 2026-11-14, on macOS with a fake agent, a watcher tracking one command
  that held 1,400 `sleep` processes, and one running 650 shell loops of
  `/bin/sleep 1` for 75 s (about 650 new processes a second), logged no
  `error` record and ticked once a second; the counted figure below was read
  from a build with a memory readout added. The memory the Go runtime counts, which is what its
  32 MiB limit bounds, peaked at 15.3 MiB under the held processes and
  22.8 MiB under the churn; its resident size, which that limit does not
  bound, peaked at 27.5 MiB and 32.1 MiB. The release before,
  under the same two loads, peaked at 17.3 and 18.8 MiB counted and 31.7 and
  26.1 MiB resident.
- On 2026-11-24, with the history of finished commands written, on macOS
  27.2 arm64 in a disposable home and in a Linux container (kernel
  7.0.14-linuxkit, Ubuntu 26.04 arm64), a fake agent's watcher ran the same
  two loads one after the other: 650 shell loops of `/bin/sleep 1` for 75 s,
  then one command whose bash started 1,400 `/bin/sleep 75` and waited for
  them (bash, since zsh's job table holds about 1,000 jobs). The history
  held a few finished commands, and each load's command was written to it
  as it ended, the churn's 45,800 to 48,900 processes as 10,000 process
  rows. The watcher logged no `WARN` or `ERROR` record. The memory the Go
  runtime counts against the 32 MiB limit, its total less what it
  released, read once a second by a build of the same source with a memory
  readout added, peaked at 24.1 MiB under the churn and 24.4 MiB under the
  held processes on macOS, and at 15.5 and 12.8 MiB in the container. The
  resident size of the installed build, read once a second with `ps`,
  peaked at 37.3 and 38.6 MiB on macOS and at 33.3 and 30.7 MiB in the
  container. The release before, which writes no history, run the same
  way in the same two homes, peaked at 22.6 and 23.6 MiB
  counted and 33.4 and 34.4 MiB resident on macOS, and at 14.2 and
  12.5 MiB counted and 29.0 and 27.7 MiB resident in the container.
  SQLite's own allocations are outside the counted figure and the limit:
  the driver's C library takes them from memory it maps itself
  (`modernc.org/memory`), so only the resident size holds them.
- On 2026-11-14, on macOS with stand-in agents, the scenarios of the
  [detached work design](superpowers/specs/2026-11-13-guard-detached-work-design.md)
  (sections 5 and 10) gave what it says. Opt-out and hidden programs: a
  hidden leftover of `WORKBENCH_GUARD=off` was held `unread`, a readable one
  gave no row, a root that ran itself again with the guard off ended with
  "its root turned the guard off", a hidden orphan of an opted-out root gave
  no row, and a program that strips the variable stayed one the guard may
  choose. Nested sessions: work a session left before it was known ended
  with "what started its root is not this call's work", or, tied by stamp
  alone, lost its call (`no call`), and a session without hooks was kept out
  of the call's tree once a readable process named it. Sub-second calls
  under Homebrew bash that left a subshell gave a row with the call and its
  subagent in 30 of 30 runs in each of two series, and a `/bin/sleep` left
  behind a row with its call, held `young` then `unread`. Two subagents
  starting the same command at the same moment, in one folder or two, had
  each leftover tied to its own call (40 of 40 and 20 of 20 in two series),
  none to the other. A person's stop of an outer call never reached a nested
  session known only by its agent file, nor its helper. A detached subshell that ran
  a program with the guard off ended with "its root turned the guard off",
  and one without kept its ID and call through the new program, also when
  its call returned at once; such work of a call that returned at once and
  whose own pre hook started the watcher was not seen. The session hook, run
  for a stand-in agent, added its line to the env file once, and not again
  when it ran again for a resumed session.
- The watcher keeps the commands that finished, detached work included, in
  `history.db` in the guard folder, private like the folder's other files,
  for 24 hours or the time `agent guard history --keep` sets (1h to 30d), and
  at most 20,000 commands and 256 MiB; a history it cannot use is moved aside
  to `history.damaged.db` by the watcher alone, a copy already there to
  `history.damaged.2.db`, a new one is started, and each copy is deleted once
  it is older than the time kept; at a third damage within that time the
  copy at `history.damaged.db` is deleted for the new one and
  `history.damaged.2.db`, the oldest, stays (target). On 2026-11-24, on
  macOS and in the Linux container, in disposable homes with no watcher:
  `agent guard history` with no history printed `none kept yet` and the
  file's path and exited 0, and with `--json` gave `keep_seconds` 86400,
  `commands` 0 and `bytes` 0. `--keep` with `0h`, `31d` or `90m` exited 2.
  `--keep 12h` made `history.db` at 0600 in 0700 folders and said that none
  was older; `--keep 1w` said that those already deleted do not come back,
  and, run again, `as before`; `--keep 3d --json` gave `was_seconds` 604800
  and `deleted` 0. With the file overwritten by other bytes, `agent guard
  history` and `--keep 12h` each exited 2, saying the history is
  unreadable, and left the file's bytes as they were; with that file
  unreadable (mode 000), `agent guard history` said permission denied and
  exited 1. A watcher started on it moved it, bytes unchanged, to
  `history.damaged.db`, started a new `history.db` (it and its `-wal` and
  `-shm` at 0600 while open) and logged both paths, and that it keeps 24
  hours since the time kept was never read. On 2026-11-22, on macOS, with
  three commands that ended two days before and one recent, `--keep 1d`
  with no watcher said that 3 older ones were deleted, and one stayed. On
  2026-11-24, after each of the four updates of the agent folders entry, on
  macOS and in the Linux container: `history.db` appeared under
  `agent/guard` within 30 ms of the guard folder's move there, and never at
  the old path. The serving watcher wrote each command as it finished, one
  stopped by hand as `stopped` by you with its graph and processes; `agent
  guard history` and its `--json` counted them, and `--keep 12h` said that
  none was older, after which `agent guard history` gave 12 hours. The view
  listed running and finished commands together and showed a finished one's
  details. With the file's first 8 KiB overwritten under the serving
  watcher, it moved the file to `history.damaged.db` within about a second,
  logged both paths, and started a new history that took the next writes;
  the watcher's snapshot and `agent guard history` named the copy. That
  damage came less than a minute after `--keep 12h`, before the watcher's
  minute read of the time kept, and the old file no longer answered: the
  new history kept 24 hours, and the log said it keeps 24 hours, the time
  kept the old one had when last read, and when that was. A second such
  damage, found 18 to 21 seconds later at the watcher's minute check, moved
  the first copy to `history.damaged.2.db` and the damaged file to
  `history.damaged.db`, the log saying the new history keeps 24 hours, as
  the old one did, and `doctor` still exited 0. In separate runs in the
  same two homes, a `--keep 12h` set 20 seconds before the same damage was
  lost the same way and logged so; with the file replaced at its path by a
  copy of it instead, the watcher's minute check found it 35 to 37 seconds
  later, and the new history kept 12 hours, as the log said. Python's
  `sqlite3` (SQLite 3.50.4 on macOS, 3.46.1 in the container) opened, read
  and closed the history right after the watcher's first check, and, in
  another run, with the watcher idle for a minute after its minute check;
  each time two more commands finished and the watcher was killed with
  SIGKILL: the `-wal` and `-shm` stayed at their names and in the watcher's
  open files, and the next watcher found all 4 commands. `agent guard
  history --keep 12h` or the view in place of Python's reader left the same
  files and the same 4 commands. Not yet observed: the view's find and side
  panel, a trim, a watcher handing over commands it has not written, a
  write that fails, the copy's deletion, and WSL2.
- Not yet observed: a stop under real memory pressure on macOS or WSL2, or on
  Linux outside a memory-limited cgroup; either agent's interactive session,
  Claude Code's own sandbox and either agent on WSL2 with the guard enabled,
  where a command whose shape differs would go unguarded and be logged, not
  stopped wrongly; and a stop the guard itself chose reaching a real agent,
  or a person's stop reaching Codex. `workbench agent guard` has been run
  against real Claude Code commands only (detached rows, through a
  subagent, and a person's stop of the chosen row), not against Codex's or
  the same command in two worktrees of one repository at once; nor has it
  shown a stop the guard chose under memory pressure, or a watcher of an
  older release holding the socket. Applying the hooks to a real machine is
  not yet observed.
- Not yet observed for detached work: the guard's own stop of it under real
  memory pressure, which was never forced. That it never chooses a unit with
  no proved call, one younger than ten seconds or one whose setting was not
  read rests on the `held` reason the snapshots showed (`no call`, `young`,
  `unread`) and on `TestGuardChoosesOnlyWhatACallProvablyStarted` and
  `TestTargetsStayInsideTheCommandTree`; that it never names a nested
  session rests on the `rootIsAKnownAgentTiedByStamp`
  and `rootIsAKnownAgentTiedByParent` rows of
  `TestUnitRootOnlyForWhatAnAgentCommandForked`. None of these checks ran on
  Linux or WSL2, and the Linux container check was not run. Also not
  observed: the editor's command-line launcher starting the editor, and a
  real session resuming with the same env file.
- A moved agent config folder is reported, not written. On 2026-10-16, on
  macOS in a disposable home with synthetic answers, with `CLAUDE_CONFIG_DIR`
  unset, set to `~/.claude` or `~/.claude/`, `apply --local-build --dry-run
  --json` had no config-folder warning, `doctor` no `claude-config-dir` line
  and `agent costs status` the `(workbench apply)` hint; set to `~/alt`, the plan
  warned that it points Claude Code elsewhere, `doctor` reported it as
  `claude-config-dir: conflict` (exit 0) and
  `agent costs status` showed the hooks of `~/alt` as missing without the hint, plus
  a `config claude` line. The variable in `~/.claude/settings.json`'s `env` was
  named the same way with `remove it from that file`, and `CODEX_HOME` set to
  `~/codex-alt` gave `codex-home: conflict` and a `config codex` line. The
  ingest hook, with the variable unset and a transcript under
  `~/alt/projects`, recorded that transcript's response. Managed settings files
  and a real Claude Code or Codex session were not observed. On November 28,
  2026, on macOS 27.2 (26B123) arm64 with a local build by Go 1.27.4, the plan
  with the variable set to `~/alt` in a disposable home warned
  `CLAUDE_CONFIG_DIR in the environment points Claude Code at ~/alt`, with the
  cause `Claude Code does not read the settings, instructions and costs and
  guard hooks Workbench installs in ~/.claude` and the fix lines
  `unset CLAUDE_CONFIG_DIR` and `or set it to ~/.claude` (this build prints
  the `unset` line alone).

### Output

- `workbench version` prints the `--version` line, ending `(local build)` for a
  build the release workflow did not publish. At a terminal, each result
  line carries a colored ✓, · or ✗, where · marks a step that changed nothing,
  such as tools already in place. Plans shown at a prompt are not repeated,
  and a successful run ends with a green ✓ summary. Piped output and
  `TERM=dumb` print plain lines, `NO_COLOR` drops color but keeps bold and
  faint, and a non-UTF-8 locale gets ASCII in place of ─ … → ✓ ✗. Tables fit
  the terminal from 20 columns up.
- On November 17, 2026, on macOS with a local build in a disposable home,
  `--help` printed a short description with examples for the root, `agent`,
  `agent costs` and its `ingest`, `rates` and `status`, `agent guard`,
  `agent guard logs`, `answers`, `answers import`, `answers ask`, `project
  apply`, `migrate`, `update` and `version`; bare `agent` and `answers` print
  their help. Bare `agent guard` with standard input from `/dev/null`
  exited 3 with `agent guard needs a terminal`, with `--json` exited 3
  pointing at `agent guard logs --json`, and `agent guard logs --json` in an
  empty home exited 0. Bare `migrate` without a terminal exited 3 with
  `Nothing approved this plan; read it with workbench migrate --dry-run
  --json` (on November 28, 2026, piped on macOS 27.2 in a disposable home,
  `Nothing approved this plan` with the fix lines `workbench migrate
  --dry-run --json` and `workbench migrate --approve-plan DIGEST`, both
  typed and exiting 0), and under a coding agent exited 3 for bare `migrate`, `--yes` and
  `-y`; `migrate --dry-run --json` listed the five migrations with a
  `plan_digest`, and `migrate --approve-plan` with that digest exited 0 with
  nothing to migrate. `update --list` with a VERSION or `--dry-run` exited 2.
  `render-check.sh` passed for the personal, work and both roles in pinned
  mode: the Claude Code settings merge replaced copies of the managed hooks
  from another folder with the current `workbench agent costs ingest` and
  `workbench agent guard pre`, keeping the user's own hooks.
- On November 17, 2026, on macOS with a local build, `doctor` in a disposable
  home holding every Claude Code hook printed `agent-hooks-claude: ok`;
  with three of them removed it printed `absent`, naming `1 of 2 agent costs
  hooks (SessionEnd) and 2 of 4 agent guard hooks (PreToolUse, PostToolUse)`
  (this build gives each its own line, `agent costs  1 of 2 hooks missing
  (SessionEnd)` and `agent guard  2 of 4 hooks missing (PreToolUse,
  PostToolUse)`);
  with none it printed `has no agent costs or agent guard hooks`. Node, Python
  and Rust, not installed there, read `absent` on their `runtime-` lines, and
  `runtime-go` and `runtime-bun` showed the Homebrew versions. Pinned mode,
  the Linux pin comparisons and Codex's untrusted and disabled hooks were not
  observed.
- On November 17, 2026, in an Ubuntu 24.04 arm64 container (Docker 29.8.2),
  uv 0.13.9 installed Python 3.12.16, 3.13.18, 3.14.10 and 3.15.2, and
  `cargo install --locked` built cargo-audit 0.22.2 and cargo-deny 0.20.2
  with Rust 1.100.0.
- On November 17, 2026, in an Ubuntu 24.04 arm64 container as a sudo user
  with a disposable home, in pinned mode with golangci-lint 2.14.0 installed
  and its pin at 2.15.0, the packages probe printed `linux-packages:
  golangci-lint 2.14.0 → 2.15.0`, the step replaced it, and a second run
  skipped every part. Latest mode kept an installed 2.14.0. A pin with no
  release exited 1 and kept the working copy, and a lefthook that reported no
  version was replaced. With chezmoi 2.70.3 alone, a run-on-change script ran
  again when its content went back to one it had run before, which a run-once
  script did not.
- On November 17, 2026, in an Ubuntu 24.04 arm64 container (Docker 29.8.2) as
  a sudo user with a disposable home, from a local build with synthetic
  personal/pinned answers, through `--dry-run --json` and `--approve-plan`,
  first with every step unticked but System packages, Runtime managers, Move
  Workbench's files and Credential files: after the first apply,
  `~/.local/bin/lefthook` (the run-on-change packages script) and `~/.nvm`
  (the run-once runtime managers script) were deleted. The plan listed
  `linux-packages: install lefthook 2.2.2` and `runtime-managers: install
  nvm`, the approved apply ran both scripts and put both back, and the next
  plan listed neither step and its apply ran only the migrations and
  credential files scripts, which run on every apply. With only `~/.nvm`
  deleted, the apply ran the runtime managers script and not the packages
  script, whose probe found nothing to do; with Runtime managers unticked,
  the plan showed it off with `install nvm` and the apply did not run its
  script. With Language runtimes, Command-line tools and tmux plugins ticked
  too and applied, the next plan listed none of the five steps and its apply
  ran no step script. Deleting ruff, gofumpt and cargo-deny listed
  `global-tools: install ruff, cargo-deny, gofumpt`, the apply put all
  three back (uv reinstalling ruff), and the next plan did not list the
  step. With chezmoi 2.70.3 alone, a run-once and a run-on-change script that
  had run both ran again as plain `run_` scripts with the same content, and
  then under their own names neither ran. `scripts/render-check.sh` linted
  the Linux scripts there for personal, work and both pinned and both latest.
  Latest mode, macOS (whose probes changed too), WSL, AlmaLinux and a shared
  script with an unticked step were not observed.

- On November 18, 2026, the optional Rust build cache step (`mbx`, mbx
  1.30.0), in Ubuntu 24.04 and AlmaLinux 10.3 arm64 containers (Docker
  29.8.2) as a sudo user with a disposable home, from a local build with
  synthetic personal/pinned answers, through `--dry-run --json` and
  `--approve-plan`. The plan listed `Rust build cache` under `Optional`,
  unticked, and an apply without the tick installed nothing of mbx's. With
  `select = ['mbx']` in `machine.toml` the apply installed mbx and ran
  `mbx setup`; `bash -lc`, `bash -ic` and `bash -lic` then found `cargo` at
  `~/.local/share/mbx/bin/cargo`, `mbx setup --status` exited 0, `mbx doctor`
  called the shim active, and `~/.config/mbx/config.toml` held exactly
  `memory = "3GiB"` and `reserve_cpus = 2` under `[scheduler]` (60% of
  `MemTotal` 6064496 kB, rounded down), in both containers; the next plan
  did not list the step. From here on in Ubuntu only: the next apply did not
  run the script; with `~/.local/bin/mbx` deleted it
  was listed and the apply put it back. A `scheduler.memory 2GiB` set with
  `mbx settings set` and a comment survived that apply, which added only the
  unset `reserve_cpus`; a dotted `scheduler.memory` key counted as set; an
  invalid file blocked the step (exit 3) and was left as it was. An mbx
  reporting 1.29.0 was replaced (`mbx 1.29.0 → 1.30.0`). A wrong pinned
  hash blocked the step (exit 3) with `the downloaded
  mbx-aarch64-unknown-linux-gnu.tar.gz does not match its pinned SHA-256, so
  it was removed without being unpacked`, and no mbx was left in
  `~/.local/bin`. A pin without a Linux arm64 hash left the step out of the
  plan, warned about the saved tick, and `doctor` read `mbx publishes no
  build for linux-arm64`. After `mbx setup --uninstall` and deleting
  `~/.local/bin/mbx`, plain `cargo` failed through the shim (exit 127) until
  the shim folder was deleted too. Both Linux builds ran `mbx --version` on
  Ubuntu 22.04, 24.04 and 26.04 and AlmaLinux 10.3 (amd64 under
  emulation), and `scripts/render-check.sh` linted the Linux scripts there
  for personal, work and both pinned, both latest and both pinned wsl. On
  macOS the script was rendered and linted, and its check, run under bash
  3.2 and 5 in an empty home, printed `scheduler.memory 9GiB (60% of
  memory)` on a 16 GiB Mac. Not observed: the step applied on macOS, on WSL
  or on amd64; an Intel Mac's plan and its `doctor` line; zsh startup; a
  coding agent's shell finding the shim; a newer mbx kept.
- On November 28, 2026, with builds of commit 1fc39dd3, in Ubuntu 24.04 and
  AlmaLinux 10 containers and on macOS 27.2 in a disposable home: printed
  output breaks text only at the spaces between words, keeping each path and
  each fix command whole, so a fix line copied from the terminal pastes as
  one command; the live checklist and the guard view break a long fix line
  with ` \`, and 18 commands drawn at three widths and pasted into bash and
  zsh ran the same as typed whole (108 runs). GitHub's request limit, with no
  `gh` installed, gave `wait until` the time GitHub named, then `or sudo
  apt-get install gh` (on AlmaLinux `or sudo dnf install epel-release` and
  `then sudo dnf install gh`) and `then gh auth login`, and the printed lines
  installed gh (this build names the time in a cause line and prints each
  command alone, without `or` and `then`). Network failures caused for real were named in words with
  the host (`cannot look up api.github.com: network is unreachable`, `the
  proxy at 127.0.0.1:9 refused the connection`, a certificate not signed by
  a trusted authority, expired or for another name), each with a fix line
  such as `check the network` or `check this computer's date and time`. A
  stale `--approve-plan` of `apply`, `migrate` and `answers import` gave `The
  approved digest does not match the current plan` with the dry run and the
  approval of the same run as fix lines, which, typed, made and applied a new
  plan (exit 0).
- On November 28, 2026, with builds of commit c531d1b5, piped at 80 and 100
  columns on macOS 27.2 in a disposable home and in an Ubuntu 24.04
  container: a summary carries what to type next on a `next` line, and
  `--json` carries it as `next` beside `summary`; an apply ends with its
  `shell` line and `next  exec bash`, or `next  open a new terminal` while
  `~/.local/bin` is off `PATH`; `doctor` with nothing to fix ends `[WorkBench]
  Nothing blocks Workbench` with a `look at` line; a project apply ends with
  `checkpoint ID saved to undo this apply` and `next  workbench project
  revert … --checkpoint ID`. A No at `answers import`, `migrate`, `revert`,
  `project apply` and `project revert` ended `✗ Plan was not approved` with
  `changed  nothing` (exit 3), the plan printed once; a prerequisite that the
  error repeats was printed once; the guard view drew a refused folder as
  headline, cause and fix lines, which, copied and typed, exited 0 and left
  the folder 0700; a flag conflict gave the run without the flag that
  conflicts, and an invocation error `workbench SUBCOMMAND --help`. Fix lines
  that name `workbench` in `internal/cli` named `~/.local/bin/workbench`
  while that folder was off `PATH`.
- On November 28, 2026, with builds of commit ff8f949c, on macOS 27.2 in a
  disposable home and in Ubuntu 24.04 containers: every fix line that names
  `workbench` named `~/.local/bin/workbench` while that folder was off
  `PATH`, with `--local-build` from a checkout; a refusal printed a command
  on each fix line that has one, and each, typed as printed with only the
  tested build on `PATH`, exited 0, after which the command passed or named
  its next cause: `chmod 700`, then the `find … -exec mv -n` for another
  user's entries in an own folder; `mv -n` for a project marker above a
  target and for an unrelated `workbench` command; `cp -p` and `mv` for a
  target with other hard links. A target folder at mode 0777 that
  holds the checkout was refused for its mode (exit 2, `permissions`) with
  `chmod go-w`, which cleared it. A TOML Kit file another user could change
  stopped the plan (exit 3, `tool`) with `mv -n` of its version folder and
  the update that installs it again, which, typed, let the plan pass. A
  failed `migrate --approve-plan --json` gave one result per refusal, each
  with its cause and fix lines (exit 3). Ctrl-C during a plan printed
  `workbench doctor`, which ran.
- On November 28, 2026, with a build of commit dce31666 on macOS 27.2 in a
  disposable home: a file put in a destination's checkpoint folder stopped
  `revert --dry-run` (exit 2) with `mv -n` of the file to the home folder,
  which, typed, let it list no checkpoints (exit 0); the launch gate, given
  an env file that is not there, printed `Cannot read the env file: ~/work.env
  does not exist; fix: workbench apply` (exit 1).
- On November 28, 2026, with builds of commit 2678dbf5 by Go 1.27.4 and Go
  1.26.8, whose screens were identical, on macOS 27.2 in a disposable home
  with every apply given `--destination`, and in Ubuntu 24.04 and AlmaLinux
  10 containers with no network: 52 target cases on macOS and 39 on each
  distribution ended as expected; the own-folder matrix matched a healthy
  home in 288 of 288 rows on each system; no capture held a token, an
  attribute's value or an ACL entry. After an apply was stopped, a file it
  wrote was edited in place and the apply was run again, the revert of the
  second apply passed (exit 0); the revert of the first was refused for the
  edit (exit 4), reverted once its `mv -n` line was typed (exit 0), and the
  destination planned again (exit 0). A folder given another group after
  an apply stopped the revert (exit 4) with `sudo chgrp` and `sudo chmod
  02700` lines for a group the user is not in, which, run as root on both
  distributions, let the revert finish (exit 0). A file the revert had to
  write with such a group, in a folder that no longer gave it, stopped it
  (exit 3, `~/dest/.bashrc needs group daemon`) with `sudo chgrp daemon
  ~/dest` and `sudo chmod g+s ~/dest`, which, run as root, let it plan (exit
  0); macOS printed the same refusals with `sudo chgrp wheel`, and no `sudo`
  line was run there. A tool program in a version folder that was gone gave
  the cause `~/.local/share/workbench/tools/uv/0.13.7 does not exist`.
- On November 28, 2026, with builds of commit 1abd8156, on macOS 27.2 in a
  disposable home and in Ubuntu 24.04 and AlmaLinux 10 containers: a
  `workbench migrate` whose folders other users could write in printed each
  refusal's headline once as it ran, then each refusal with its cause and
  fix lines and `the next apply tries again, once the fixes above are done`
  (exit 3); the fix lines, typed, let it finish (exit 0). On macOS, after a
  stopped apply, a file holding its earlier content without the ACL entry,
  extended attribute and hidden flag it had: the revert planned `~/dest/.zshrc
  lacks its ACL, extended attributes and hidden flag`, gave all three back
  (exit 0), planned again (exit 0), and the destination planned (exit 0).
  The checkpoint each of these two reverts made, the one after the edit in
  place and the one after the lacking file, planned its own revert (exit 0).
- On November 28, 2026, with builds of commit b14aafda by Go 1.26.8 and Go
  1.27.4, which hold `modernc.org/libc` v1.80.1 and `modernc.org/memory`
  v1.12.1, the versions `modernc.org/sqlite` v1.62.0 names, on macOS 27.2 in
  disposable homes: each build upgraded a copy of a real version 5 ledger to
  one identical to the reference build's (integrity check `ok`, 205,443,072
  bytes); of 113 report forms, 109 printed the same bytes as the reference
  build and four the same text wrapped at other columns; the account and
  tier corrections left identical ledgers. The 585 macOS and 438 Ubuntu
  24.04 captures of the target cases were the same as those of commit
  2678dbf5, built with the earlier terminal libraries.
- On November 28, 2026, with a build of commit 5f7f83bf by Go 1.26.8, which
  holds `modernc.org/sqlite` v1.63.0 and the `modernc.org/libc` v1.80.1 and
  `modernc.org/memory` v1.12.1 it names, on macOS 27.2 in disposable homes:
  the build and the v0.1.32-rc.11 release (`modernc.org/sqlite` v1.62.0)
  each upgraded a copy of a real version 6 ledger to version 7 (integrity
  check `ok`, 206,794,752 bytes each). The two ledgers held the same rows
  but for the times of the run itself (four `meta` rows and the `at` of two
  `sign_ins` rows), and the eight totals reports (each tool by month, model,
  account and project) printed the same bytes. With Bubble Tea v2.1.3 the
  build drew the same 120 by 40 screens as the release with v2.1.2: the
  costs tables of each tool (`agent costs --all`) and the Agent Guard view,
  which differed only in its clock and the folder it named.
- On November 28, 2026, on macOS 27.2 with a uv 0.13.9 from Homebrew and
  Workbench's own uv 0.13.7: a zsh whose startup file held the two changed
  lines, started in a project whose `pyproject.toml` requires uv 0.13.9, ran
  Homebrew's uv, printed no error, defined uv's completion and held the
  folder of Workbench's uv last on its path (entry 35 of 35); a uv command
  that reads the project's settings exited 0. With the earlier lines the
  same shell ran uv 0.13.7 and printed uv's refusal at its start (exit 2).

## Unqualified release gates

| Area | Remaining evidence or decision |
| --- | --- |
| macOS | Intel runs. Clean macOS 15.7.7 arm64 VMs (the minimum OS) installed the published v0.1.12 with `install.sh` and completed personal and both-roles provisioning; a later-edit revert conflict, a step turned off in the list, failed downloads that left the other steps running, a revert of a first apply that kept the folders other files filled, and reverts of applies stopped by ctrl+c, SIGTERM and `kill -9` were observed. |
| Ubuntu | Native 22.04/24.04/26.04 amd64/arm64 bundle/provisioning checks. A container, cross-builds and CI rendering are insufficient. A 24.04 arm64 VM ran full provisioning from a local bundle once, with one step failed on the apt lock (since fixed), and later completed it from another local bundle after a blocked nvm download was reported and retried. |
| WSL/Windows | Real WSL2.6+/Windows11 24H2+ x64 path/ACL, Terminal/PowerShell preservation and individually approved external-effect checks. Full provisioning is enabled but unqualified: Windows setup, Terminal and PowerShell adoption, the font registry, PATH, default distribution and sysctl are optional effects that start off (only WSL networking starts on), and no real host run is recorded. |
| Editor | Deliberately apply to an intended local profile, then confirm project-tool selection and only ty/native Ruff active. Linux/WSL editor hosts remain unchecked, including the WSL VS Code server install. |
| Agent command guard | A stop under real memory pressure on macOS, WSL2 and Linux without a limiting cgroup (settling the remaining thresholds), and among detached work the guard's own choice under that pressure; detached work on Linux and WSL2; Claude Code and Codex command shapes on WSL2 and in their interactive sessions, Claude Code's sandbox, a real Codex session showing a stop reason, and a real Claude Code session showing the reason of a stop the guard chose; the history of finished commands drawn in the view and kept by a serving watcher on each platform, and the guard folder moved under `agent/` while a watcher of the release before runs (both observed only in a disposable macOS home and a Linux container). |
| Costs | A real version 5 or 6 ledger upgraded in place to version 7, with its price lists and report totals unchanged, on each platform (observed only on copies of a real version 5 ledger and in an update from `v0.1.32-rc.10` with synthetic transcripts, in disposable macOS homes), and the costs folders moved under `agent/` while an import runs (observed only with synthetic transcripts in a disposable macOS home and a Linux container). |
| Release | A one-liner run on a clean machine through full provisioning; native capacity qualification. Releases stay unsigned with no redistribution license by decision. |

Windows ARM integration, native Windows, arbitrary Linux distributions and
additional project package managers/language configurators are not implemented
support commitments. No silent platform waiver is implied.

## Short qualification procedure

Use a disposable user/VM and synthetic credentials. Install a release with
`install.sh` and without a checkout; run `doctor`; preview with `apply
--dry-run`; apply configuration twice and compare; exercise unchanged recovery
and a later-edit conflict. Full provisioning additionally checks actual
shell/Git/editor/theme, runtime/tool outcomes, denied privilege and
optional-effect denial. WSL requires real host paths with spaces/non-default
drives and Windows permissions.

Never restart WSL just to test a `.wslconfig` change. Record OS/CPU,
tool versions, commands, outcome and known limits here. Reuse existing render,
lint and leak checks; do not add a new lifecycle or benchmark framework.
