# Changelog

Every Workbench release, newest first, generated from its commit messages when
the release is tagged.

## [v0.1.36](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.36) - 2026-12-05

### Fixes

- Show the tokens in context on the status line

### Maintenance

- Bump the minor-and-patch group with 2 updates (#10)

## [v0.1.35](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.35) - 2026-11-29

### Fixes

- Stop replacing Windows Terminal settings that Terminal only reformatted

## [v0.1.34](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.34) - 2026-11-29

### Features

- Recognize a coding agent started on Windows

### Fixes

- Refuse a run with every stream piped instead of asking where nobody is
- Keep other tools' hooks in hooks.json
- Keep a hook of your own that shares a group with a managed one

## [v0.1.33](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.33) - 2026-11-29

### Fixes

- Open the guard folder where it is when it moved under a hook
- Open the folder being written close-on-exec
- Quote the group name in a refused revert's chgrp line
- Say what the sysctl step does when vm.swappiness is already 10
- Hand the coding-agent markers on through wsl.exe
- Stamp every published executable as built from an unmodified checkout

## [v0.1.32](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.32) - 2026-11-29

### Features

- Put what to type next on its own line under a summary
- Tell whether an ACL entry applies to this user
- Say each project plan step in one short clause
- Say the project, setup and migration lines in one short clause
- Say each effect's fields in one short clause
- Say each recovery limit in one short clause
- Give each migration check a headline and a body under it
- Say project apply's inventory refusal changed nothing in two lines
- Give migration 0005's conflict refusal its fix line
- Give a ledger conflict and the slim refusal their fix and cause lines
- Say the CLI's refusals as headline, cause and fix
- Split the costs move's and the ledger's two-clause lines
- Name the address in a headline and the cause under it
- Say the release refusals as headline, cause and fix
- Say the operation layer's refusals as headline, cause and fix
- Say the project's refusals and warnings as headline, cause and fix
- Say the machine's refusals and warnings as headline, cause and fix
- Give what chezmoi wrote the ACL, attributes and hidden flag it replaced
- Say errors, warnings and plan notes as headline, cause and fix
- Say each check as a short headline with its cause and fix
- Give errors, result lines and warnings a headline and a body
- Keep a target's ACL, attributes and hidden flag
- Name a file's flags and attributes as the system's tools do
- Show the ledger's upgrade at a terminal while an open runs it
- Store each name once and each time as a number
- Delete the guard log's records older than the history's time kept
- Show the history, find in it, and open long parts in a side panel
- Show and set how long finished commands are kept
- Keep finished commands, their processes and their memory graph
- A history store for finished commands
- Keep downloaded prices in the ledger and drop the overrides file
- Move the costs and guard folders under agent/
- Keep the costs files in agent/costs and move them under the import lock
- Keep the guard's files in agent/guard and move them under the watcher's lock
- Swap a folder with a file that closes its old path
- Draw update as one live view at a terminal
- Title the guard view Agent Guard
- Group Dependabot updates and auto-merge its patch and minor pull requests
- Write lefthook.yml and dependabot.yml with --hooks and --dependabot
- Rename the saved choice for Record AI usage (0006)
- Configure Cargo packages and workspaces with the rust-v1 policy
- Mark a turned-off step's finding as skipped and wrap long findings
- Put mbx's Cargo shim ahead of rustup's cargo
- Offer an optional Rust build cache step that installs mbx
- Configure Go modules with the go-v1 policy
- Show what a step's check found in place of its summary
- Let an explicit instruction override the worktree folder
- Cut the worktree instruction to one sentence
- Give Codex the scope, autonomy, reporting and time rules Claude Code has
- Stop loading promptctl's aliases in the work role
- Ignore a project's .tickets folder everywhere
- Stop installing the prompt hook for the work role
- Ignore Claude Code's plans folder everywhere
- Tell Claude Code and Codex to keep worktrees in the project's .worktrees folder
- Ignore agent scratch, worktree and local files everywhere
- Name the usage step agent-costs-ingest
- Check runtimes against their pins, the agent hooks and the guard watcher
- Set push, fetch, rerere and conflict-style defaults and a global ignore
- Install the Mac's developer tools on every Linux distribution
- Group the agent commands under agent and rename init, project configure and migrate --apply
- Show a detached program under its command in the memory view
- Learn a call's shell when it starts
- Follow a process's forks and execs
- Show each agent, its helpers and where memory is
- Track work that detached from an agent's command
- Keep a record of every call and know agents from their start
- Decide which orphaned processes an agent command forked
- Add the record kept of each call
- Stamp each command with its agent and shell
- Show detached, agent and helper rows in the memory view
- Add row kinds, the launching call and memory sums to the protocol
- Report a process's user, original parent and environment

### Fixes

- End the plain prompt of a TERM=dumb terminal on ctrl+c and a stop signal
- Put Workbench's own uv after the user's on a shell's path
- Keep uv's completion from reading the project in the start folder
- Keep the SQLite driver's C library on the version the driver names
- Say a refused agent folder once
- Pair a target that holds its earlier image as not written
- Say a missing tool folder does not exist
- Check a saved group only for an image the revert writes, after the edited check
- Pair a moved-aside target with its approved image, and check a saved group where a revert writes it
- Record the attributes of a target a revert finds as it should be
- Give the move-aside refusals the command, and each stray line a cause
- Point a migration in conflict at its warnings, and say the by-hand token steps in one line
- Point a stopped run at doctor, which names what it left
- Write move-aside, delete and own-name fixes as the commands that do them
- Give GitHub's limit and token refusals causes and fix lines that run
- Say that no watcher runs as a headline with its cause, in doctor and the view alike
- Keep a plain result line that fits on one line, and give a checkout's missing answers answers import
- Point a blocked project plan at its prerequisites, and replan a project that changed
- Go on under a result line's text when it wraps in plain output
- Give each migration a run did not finish its own result, with its headline, cause and fix
- Move aside another user's entries in a folder others could write in, with one find
- Write every fix line that names Workbench through one owner, so it runs what the person ran
- Judge a folder as a container only for an own path that is there
- Refuse another user's tool file by name in an update, not with a chmod error
- Refuse a project that is or lies in the checkout, with the command that plans it
- Close the lock uv leaves in Python's folder, so a new Python runs
- Import TOML Kit only from files no other user can change
- Give a private file that is not one, or has other names, a fix that keeps it
- Name what is wrong with a folder that holds the source, not the overlap
- Settle a link in place through the link itself, and name the folder a rewrite needs
- Give each refusal of a stopped write a command to type
- Write a link's metadata through the link itself, and settle a read-only file anew
- Say a new file may lack its folder's label, and compare it
- Read an unfinished apply whose destination is gone
- Plan a set-group-ID bit only where the write keeps it
- Read a folder's mode after giving it its group
- Pass over a staged file in a folder the user cannot open
- Print a named plan prerequisite once when the refusal says it too
- Lead every workbench fix line with the command that runs it
- Write every path in a project message from home
- List doctor's lines to look at as a line under the summary
- Give exec SHELL as the one next line after an apply
- Say what Workbench found of an agent it leaves to you
- Draw a refused guard folder in the guard view as doctor does
- Print a plan prerequisite once when the refusal says it too
- Give a refused prompt the commands to run, and end a No as apply does
- List the releases before the line that says to install another
- Give an unreadable folder of a tool 0700 before walking it
- Leave the guard log of a folder others can write in as it is
- Give README's install command as the fix of a missing release
- Name the cause and the fix of every own-folder refusal
- Run a tool only when no other user can change a file of its folder
- Name a component's folder from home, with why it is left as a cause
- Keep each version change on one line when text wraps
- Name the command that brings back the previous Codex release
- Name a network failure in words, with the host that failed
- Give the commands that make a new plan when an approval no longer matches
- Print a fix command whole so it copies and types as one
- Say when GitHub takes requests again and how to raise its limit
- Break lines only between words and keep each path whole
- Give a recorded tool that is not there the command that installs it
- Remove a prepared checkpoint at the limit, and give recovery refusals commands to type
- Say which of read and search a folder's mode keeps from you
- Close an own folder others can write in before listing it, and run only your programs from it
- Let a revert go on over what only lacks metadata, and give every changed folder its lines
- Refuse another destination's unfinished apply in the plan, before setup
- Give the find that lists another user's files as its own fix line
- Name the folder a target or the source overlaps, with its fix
- Name what keeps a plan from reading a target, with its fix
- Give each refusal of a target a headline, a cause and its fix
- Name every file a group refusal of a stopped apply covers
- Order a changed folder's fixes so each works when typed
- Wrap a fix line only between the words a shell reads
- Name the apply that finishes another destination's stopped apply
- Name a fix that keeps a changed file and lets the revert go on
- Plan an unfinished apply's settling, and settle a file in place
- Keep the setgid bit Linux gives a folder made in a setgid folder
- Remove what a stopped apply or revert staged beside its targets
- Check Workbench's tool folders before a program in them is used
- Check the guard and costs folders before reading in them
- Give an own folder its owner cannot read or search 0700 in every command
- Keep what revert leaves and who runs build code in the short fields
- End answers ask and import with what to run next
- Leave the install fix off the line of an active release
- Say how to repair an active release that has no release.json
- Point the workbench command back at the active release with ln
- Draw the view's banners as headline, cause and fix, paths whole
- Open a private tree from the root down and name the ACL entry
- Let a write fix an own folder, never one others can write in
- Make a lock's folder private as every own folder is
- Refuse an approval that does not match before setup writes anything
- Finish an interrupted apply's pass before settling it
- Name the command an update cannot replace and the fix
- Name the flags that pick the plan in the no-approval fix lines
- Say what is off, not what the fix does, and say the silent watcher once
- Write a labeled file chezmoi created anew even when its content matches
- Name a target that is the entry point under another name, with moving it aside
- End the refusals of unreadable flags and ACL checks with moving the file aside
- End the refusals of an ACL or attributes Workbench cannot read with moving the file aside
- Carry a Linux access ACL as the new mode leaves it
- End the refusals of a link that cannot be read with moving it aside
- Leave unchecked where a target link points, but into Workbench's own files
- Admit an access ACL and user attributes on a Linux folder above a target
- Refuse a deny ACL entry only when it binds this user
- Head a result with its name and status, and keep every fix
- End a stopped compaction as a stopped upgrade
- Refuse at planning what the checkpoint would refuse
- Hold the chezmoi state folder to the rule for Workbench's own folders
- Set the checkpoint folders a write uses to 0700
- Refuse a folder of Workbench's own files its owner cannot read
- Set a folder of Workbench's own files to 0700 on a write
- Give a pinned tool that holds its bytes the mode it is installed with
- Name a pinned tool Workbench refuses to run, not a missing one
- Keep a link's own mode, set on the link itself
- Name chezmoi, not native, in the refusals of what it wrote
- Say why a mode that favors the group is refused, without a promise
- Say which group the written file would get, not what native's replacement does
- Give a Workbench folder's own refusal before the chmod that sets its mode
- Name a link's own mode, and say a deny ACL is what stops the write
- End a write failure that stops part way with one plain sentence
- Say a default ACL passes to new files, and how to end a hard link
- Give a link's refusal the command that changes the link itself
- Name the file and its one cause in each refusal of what it holds
- Say why a file a migration would move cannot be read
- Say why a new runtime refused its release
- Say why Workbench can't read a work.env
- Word GitHub's refusals only for a download from GitHub
- Let one timer own a server that sends nothing for a minute
- End an interrupted ledger upgrade as one line that says what stopped
- Say that a cancel stopped the upgraded ledger's compaction
- Tell a ledger upgrade's wait and stop apart from a failure
- Read and write the ledger and the guard history with the caller's context
- Carry a file's SELinux label through a replace instead of refusing every labeled target
- Refuse Linux inode flags at planning that a replace loses or that stop it
- Count a release name as supported only on its own system
- Name the address, then the cause, in every download error
- Name the private file a refused read was reading
- Name release.json and what is wrong with it in each refusal
- Answer a failed download that is not a release's neutrally
- Report Codex's hooks as skipped while its config.toml cannot be parsed
- End the costs ingest hooks in || true like the guard hooks
- Trust the Codex hooks under the path Codex keys them by
- Leave a zero smaller unit out of a duration
- Stop the ledger's open when its command is cancelled
- Look up Claude Code's rc channel under its own name, as its updater does
- Report Claude Code's hooks as skipped while it skips their settings file
- Tell Claude Code's default config folder as its config move does
- Read Claude Code's settings files as Claude Code takes them, in one reader
- Say that migration 0008 may upgrade the costs ledger while it runs
- Word a failed download for any file it fetches
- Refuse a ledger version the upgrade finds unknown instead of using it
- Fetch the price pages through release.Get
- Write a price list's age and its retry wait with display.Duration
- Name the project of a transcript in a folder that starts with .. by that folder
- Sync the new folder first after moving the ledger, as a price cache move does
- Delete a partial ledger copy before its side files, and clear them before each copy
- Check every waiting Codex row once after the upgrade
- Print a handed-off update's failure reason as the view does
- Show the update view's failure reason in the terminal's glyphs
- Turn a plain spinner on the status line outside a UTF-8 locale
- Name the history file first in each of its own errors
- Read every guard record through one reader
- Delete a database before the files beside it, as the guard does
- Refuse a release source whose release.json cannot be read as untrusted
- Check an archive member's name in one place
- Accept every socket path macOS takes, through one private listener
- Look up agent versions through release's HTTPS download
- Check an application context as every private runtime folder is checked
- Read each private record that may be missing through one reader
- Read a bounded regular file through one no-follow open
- Delete a damaged history copy's side files before the copy
- Write every duration by one rule
- Show guard log times on the 12-hour clock
- Show paths from the canonical home folder
- Name the folder by device and inode in the cannot-swap mark
- Open the history anew in the view at the path its folder moved to
- Log a lasting watcher problem again after a size cut of the log
- Never open a database file that is there outside SQLite
- Say who moves a guard folder a running watcher still holds
- Start a damaged history again with the time kept set last
- Keep reading the open history in the view when its folder moved
- Read the history's header through the writer's own descriptor
- Keep the record of a lasting watcher problem in the log past the time kept
- Redo agent guard history's open and log cut where the folder moved meanwhile
- Set a replaced history aside with its own side files only
- Write a moved history's WAL rows into it before the writer lets it go
- Shell-quote every path in a command Workbench tells a person to run
- Delete killed writes' temporary files in every folder Workbench writes privately
- Mark a folder an overlay refused to swap so no entry takes its lock again
- Start the view's selection on the first running row
- Give the chmod go-w command for a folder other users can write to, ready to paste
- Make agent guard history --keep always delete at once, in steps the watcher writes between
- Keep the oldest and newest damaged history copies so the history always starts again
- Name 0008's price lists where the run deletes them after 0007's move
- Sync the file a closed path holds and delete only a start identifier's
- Name the guard and costs locks from the home folder when 0007 cannot take them
- Take a folder's lock to move it only when the folder can move
- Let migration 0007 wait out a lock an entry asks about for an instant
- Tell a watcher from its lock in the view and in history --keep
- Name each path once, from the home folder, in folder, socket and move errors
- Count a finished command's real memory and encode each snapshot once
- Keep two damaged history copies and never delete one younger than the time kept
- Make an existing history private with its -wal and -shm files
- Never cut a process that still runs from a command's processes
- Tell whether the guard watcher runs from its lock
- Check the guard folder as private at its old path and in every reader
- Name the ledger and other files from the home folder in their errors
- Try the import lock again when a status check holds it for an instant
- Say why a file cannot be opened in the operating system's words
- Sort the units folder by one rule at a handover and a fresh start
- Hold an old folder's lock shared while 0007 clears it
- Find the rows the view holds by the history's case rule
- Keep the words of an error that wraps an os error
- Start a watcher when a hook meets another entry's lock probe
- Keep a unit record a fresh watcher takes on, and clear killed writes
- Delete older finished commands at once when no watcher runs
- Say a damaged history was set aside with or without a watcher
- Show history sizes in KB, MB and GB of 1,024, as memory is shown
- Let TIME give way so a narrow list keeps its command readable
- Name the history file once, from the home folder
- Find history rows with Unicode case folding
- Check the history file once a minute before the trim
- Keep a record of each detached unit for a fresh watcher
- Put every noted command that finishes into the history
- Take the kill record before the note and clear unread ones
- Keep the lock when the guard folder cannot be opened yet
- Try a held watcher lock again before giving up
- Log nothing when the file system cannot swap the folder
- Keep a damaged history for the time kept from when it was set aside
- Take the import worker's lock without making a folder
- Make the folder above a move's new path again when another move removed it
- Redo a ledger upgrade whose folder moved while it read the price lists
- Keep reading history.jsonl past an over-long line, and say when a read stops
- Keep the moving ledger path out of the apply plan digest
- Make a price list's folder in an old costs folder still in use
- Move the price lists before the ledger, so its upgrade takes their prices
- Make the new costs state folder only after the old path is closed
- Let 0007 succeed where an overlay file system refuses the swap
- Ask CanSwap before a folder move writes anything
- Name the agent folder that stays, and why, when there is nothing to migrate
- Count a swap an overlay file system refuses as one it cannot make
- Tell a restart by the system's start identifier
- Say that GitHub refuses a merge before a required check passed
- Keep the setup plan out of update --non-interactive's text output
- Delete a Dependabot update's branch after the auto-merge job merges it
- Merge a Dependabot update where GitHub requires checks at once, and only the commit that was checked
- Let the Dependabot auto-merge job read the pull request's checks
- Keep the answers file as it is when setup only finds answers this machine does not use
- Follow Cargo's exclude by manifest path and recognize an existing auto-merge workflow by what it does
- Merge a Dependabot update only after its other checks pass
- Say plainly that auto-merge without a required check merges at once
- Read dependabot.yml when both Dependabot names exist
- Name the Workbench record and what it needs when it cannot be read
- Block a Cargo workspace whose member is a workspace root
- End added manifest lines the way the file does
- Leave a crate the Cargo workspace excludes untouched
- Keep a manifest's meaning when merging into dotted keys
- Let --reset forget the choices for a step left off the plan
- Keep a step's summary on its row when --verbose prints the finding below it
- Create ~/.local/bin before installing oh-my-posh
- List System packages again when a Homebrew tool it installed is gone
- Install the newest Node that is not a pre-release in latest mode
- Run a step whose check finds work after its script ran
- Run the packages step whenever its content changes
- Replace a release binary that differs from its pin
- Say ok for a passing check and reword the tool, platform and editor lines
- Say agent costs and agent guard in the stop reason and the usage step
- Name the agent and runtime lines after their commands
- Log a process size that cannot be read as a warning
- Say Gone for a refused follow whose process is exiting
- Tell an exiting process from a refused follow
- Never report a call whose shell was learned as unmatched
- End a unit with its agent whatever its root can show
- Tell apart by command line every stamp a tracked root is judged on
- Read a root's stamp again when it runs another program
- Tie a call stamp only to CLAUDE_PID from the environment itself
- Keep the process list's records out of the collector and bound its retries
- Take no detached work without lineage, and keep Linux's reads
- Name the guard's own stop of a unit after a root that runs
- Carry stamp-named agents across a handover
- Remove the socket on the way out only while the lock is ours
- Keep the glimpse to what the tick would record
- Say whether a process was forked and has not exec'd
- Keep a retitled program's opt-out and agent stamp
- Never show an environment string as a command line
- Sort the ancestry store's versions once every few ticks
- Read a tracked process's stamp from its second tick
- Carry the ancestry store across a handover
- Close the smaller gaps the review found in detached units
- Keep an exiting agent a boundary until it is reaped
- Show why the guard will not stop a detached program itself
- Read agent stamps inside tracked trees
- Prove nothing by stamp alone for a call that started an agent
- Let the guard choose only a settled detached root
- Keep one ancestry store and drop what leaves with its tree
- Check the guard's SessionStart hook command in render-check
- Show an ended unit's reason in the logs' text view
- Add ShownArgs, a command line that never shows the environment
- Make a verdict that rests on evidence final
- Keep an opted-out program out of its unit for good
- Never show a sandbox launcher as a helper
- Judge a detached root again once it starts its program
- Read the agents folder wherever the guard decides what is protected
- Count only commands in the view's dry-run and running lines
- Clear a Monitor command's note when it ends
- Tie a Codex stamp only to a Codex call
- An empty environment is not a readable one

### Documentation

- Record the ledger, screen and shell checks on the updated SQLite driver
- Record the ledger and screen checks on the driver's C library version
- Put the stopped apply's steps in the order they ran
- Record the checks of the revert and migrate fixes on this build
- Quote the fix lines of this build, and record what was typed
- Name the owner of Workbench fix lines, and the tool file another user owns
- Name a linked destination's own cause, and record a source change applied in one round
- Quote the blocked line of a step whose earlier steps did not finish as the script prints it
- Record the settle, revert, own-folder and output observations of this build
- Record what this build prints for install, consent, recovery and own folders
- Quote what the merged build prints in usage and contracts
- Say what a refused or declined prompt prints, and a repeated prerequisite
- Word the fix-line helpers' comments in present terms
- Word the moveAsideFix comment in the present
- Record the own-folder parent, flag and ACL-read rules in ADR 0012
- Say what Consent.Replan answers in present terms
- Say when the checkpoint limit's refusal can come
- Say the plan refuses another destination's unfinished apply
- Record the refusals of an unreadable or overlapping folder
- Quote the refusals of a target as headline, cause and fix
- Describe the next apply finishing a stopped one and revert's typed fixes
- State ADR 0006's decision as the next apply finishing a stopped one
- Say what Workbench does not install or write, in the present
- Say the project apply summary and --dependabot help in one clause
- Say the --hooks and --dependabot help in one clause
- Quote what update prints for a tool file that differs
- Say the runtime folders are refused unreadable and how a parent's ACL is fixed
- State the own-folder rule, its ACL check and a stale approval's no-write
- Describe how an apply finishes an earlier one that stopped
- Leave the tool mode paragraph's quote to the permissions pass
- Quote the refusals as their headline, kept and fix lines
- Say a replacement of its kind keeps what it carries, the 4 KiB attribute limit and the label probe
- State what a replaced file keeps, which ACL entries stop a plan and which links are refused
- Describe the headline, its lines and fix, in text and JSON
- Name the writes that set a folder of Workbench's own files to 0700
- State the folder mode rule for Workbench's own folders
- Quote the refusals that name the file and its cause
- Describe the upgrade's wait and what a cancel of it, the upgrade or the compaction leaves
- Say at each guard history read that a Bubble Tea command has no context
- Say the ledger move opens the ledger without upgrading it
- Record the Linux flag, attribute and label rules and what containers showed
- Name the private write that keeps out of the locks folder
- Name internal/download as the owner of HTTPS downloads
- Point at Process.Environment where process.go holds it
- Name the env file reader by its package in the shell hook
- Name the Go function the release digest matches by its file
- Describe the .gitignore merge's negation check as it is
- Name the Codex trust key spellings and the apply-fix rule
- Name the file that holds openIngested
- Name the costs view's file in the guard view design
- Name byte sizes among the forms display owns
- Say what the doctor command checks
- Give each agent guard file and history helper its own comment
- List the costs files of the status, coverage, evidence, hook, prices and calibration
- Tell the Go evidenceRank apart from the SQL CASE of that name
- Name the terminal, file flag and host release facts, and choose only words by System
- Name the costs files where they are now
- Give the costs package's files as they are
- Record the upgrade line before the report view and on a failed upgrade
- Point the price tables' reads and their schema at their files
- Describe the progress line of the ledger's first upgrade and its check
- Name the files that own the ledger's schema, upgrade and writes
- Record the version 7 proofs and measured numbers
- Describe ledger schema version 7 in the designs
- Name every time boundary, the third ID shape and the correction proof
- Decide and specify the slim ledger, schema version 7
- Name the files of the guard view's list, find and details
- Point the guard view design at the guard files where they are
- Name the guard history's files
- Say a malformed pin stops only the readers that decode it
- Point at the native apply file for the step flags and runner
- Name the function that chooses the runtime folders
- Give the socket path limit the guard now takes
- Record the history, ledger and memory checks on this build
- Record the agent folders, prices, history and memory proof across the update from rc.9
- Match the agent folders, prices and history plan's signatures to the code
- Measure a trim step on commands of 4,000 characters under the step bounds
- Drop the price overrides file from the price lists entry
- Describe find by one case rule and every lock check as a shared lock
- Say the history is made where a watcher that follows its folder works
- Describe the history and its limits
- Describe the downloaded prices in the ledger and the agent folders throughout
- Tell a restart by the system's start identifier, not its time
- Plan the agent folders, the price tables and the guard history
- Keep the price lists through the first costs move and open the history after the folder's move
- Use a folder where it is until its lock holder swaps it
- Fill the price tables from the list files at the upgrade
- Rewrite the folder move around the lock holder
- Let only a folder's lock holder move it, and give prices their own design
- Drop the price overrides file and keep downloaded prices in the ledger
- Close the old paths after the move and start the watcher anew
- Design the move of the costs and guard folders under agent/
- Keep the time as a default that one command with a flag changes
- Set the time kept as a machine answer and move a damaged history aside
- Say what a repeated write, an unreadable file and a full memory limit do
- Settle the history's writer, its limits and its shared open steps
- Design the Agent Guard history, its details and its side panel
- Record the update view from the published installer on macOS and Linux
- Record why main requires CI and the changelog is pushed with a deploy key
- Describe --hooks and --dependabot and what was observed
- State the manifest rule for existing lint tables
- Describe the rust-v1 policy and what was observed
- Name the XDG and --reset limits of the Rust build cache step
- Describe the Rust build cache step and its machine budget
- Say what was observed without comparing against earlier builds
- Describe the go-v1 policy and what was observed
- Call clear-cache an alias
- Describe the .tickets entry without naming a use
- Say when the packages step compares release binaries with their pins
- Match the agent guard and project rows to the help text
- Reword the short help of agent costs, its ingest, agent guard and project inspect
- Record the four decisions of the Go and Rust policy design
- Record the doctor lines and the uv and cargo tool checks
- Name answers import, answers ask and migrate in the design and contracts
- Describe the version pin check, Linux packages and Git settings
- Name the agent, answers and project apply commands everywhere
- Give every command short help with examples, and each hidden one a line saying what runs it
- Design Go and Rust project policy and the mbx step
- Record the handover check of the tree layout
- Order the sample screens as the view draws them
- Say which exits end the watcher's wait and what the timed exits show
- Give the memory and handover numbers of the final checks
- Say what a typed command's note, a late unit end and an exiting agent leave
- Record the detached work checks
- Describe a unit's end, unmatched calls and the watcher's resident size as built
- Say which Linux stamp reads go by name alone
- List the stamp tests and say when a root's stamp is read again
- Give the collector's measured numbers in Watch
- Scope the retitled opt-out to macOS and correct the cost and test lists
- State the watcher's cost as measured against the earlier release
- Say which agents the guard knows, and bring usage, the ADR and the plan in line
- Bring the detached work design in line with the review fixes
- Say the guard never stops an agent it knows, and correct comments
- Describe the fork wake-ups, the carried store and the costs as built
- Correct the memory view's help
- Scope the opt-out and the row's command line to the code
- Add the held line, the live ID and the marked command line to the view design
- Describe detached work, the opt-out and the held reasons for people
- Record the detached work decision as it now stands
- Rewrite the detached work design to the rules as built
- Say Monitor commands are noted from Claude Code 2.1.314
- Correct the memory view's help
- Describe the opt-out and the ten seconds as built
- Align the docs with detached work as built
- Say what the session hook writes without an env file
- Describe detached work and the new rows
- Resolve the plan review for detached work
- Record the facts measured for detached work
- Plan the detached work implementation
- The agent and helper rows keep the watcher's lifetime
- One stamp names agent and shell, and must agree with the process
- Settle the builder check's questions in the detached work design
- Take the accepted gap fills into the detached work design
- Design for recognizing detached work

### Maintenance

- Bump the minor-and-patch group with 2 updates (#9)
- Merge main's dependency update into the restructure branch
- Bump the minor-and-patch group with 4 updates (#8)
- Write doctor's unfinished-apply line through ApplyFix
- Make the project apply summary its own function
- Paste each wrapped fix line with a hostile path into bash
- Put the text wrapping helpers in wrap.go
- Give the line of a refused tool candidate its own function
- Read the user's GUID in one place and drop the one-sentence fix helper
- Keep the shell words beside the fix parts that quote with them
- Move the own-folder refusals beside the folder rule
- Give checkpoint and revert messages a headline, cause and fix
- Build the agent copy warnings in their own functions
- Name what a refusal keeps with one maker, Kept
- Format the carry and refusal code as golangci-lint fmt does
- Refuse a file's flags through one plain helper
- Join names in a sentence in one place
- Split image.go into reading, groups, writes and the change summary
- Word a file a check cannot read in one place
- Write the runtime folders' variables in one place
- Name the secret masking Redact at its declaration
- Run the ledger conversion's row loops without the driver's cancel watch
- Read the evidence ranks from their one order
- Keep the limit form beside the other byte sizes
- Own the HTTPS getter in its own package
- Unexport operation and release names no other package uses
- Name the secret placeholder once as Redacted
- Refuse a log that is not a regular file with ErrNotRegular
- Name the entry point, locks folder and all folders on Paths
- Keep semantic versions in version.go
- Keep plan diff masking and capping in redact.go
- Split process.go by job
- Drop the refusal of an unquoted key, which hujson never parses
- Unexport the machine, migrate and jsonc names only their package uses
- Read which of a tool's configs exist in one place
- Split hooks.go and editor.go by job
- Put the plan's bin folder on PATH inside scriptEnvironment
- Split doctor and the script environments from dependencies.go
- Name each version rule for what it compares
- Gather the version rules in versions.go
- Name the env file format for its package, one path rule
- Move the role env file format into machine/envfile
- Read JSON settings through jsonc for the settings diff
- Decode an object once, with plain errors each caller words
- Say what the apply fixes in a tool's hooks by one rule
- Move doctor out of the apply command's file
- Give memory and download sizes one rule each in display
- Split agent guard logs and history out of agentguard.go
- Export the history's names where they are declared
- Move what is said of the history into historymessages.go
- Unexport the names only the package uses
- Take the first value set with cmp.Or
- Order the evidence levels in one list
- Make Accounts and TranscriptRoots part of Source
- Drop the section rules that the files now name
- Put each type beside the job it serves
- Give the status and a tool's coverage their own files
- Split the rate card, the price lists and the calibration into their files
- Read the host's release through platform, and keep the support rule shared
- Check the private state file system in one shared function
- Check image metadata in one shared file, through platform's file flags and ACL facts
- Move the image ACL checks into a shared image_metadata.go
- State the password reader's contract, and keep its admin safeguard on every system
- Move the terminal reads and the password reader into a terminal subject
- Declare each name once, beside the contract it keeps
- Move each declaration into its subject's files
- Move the agent tools' config folders, moves and hook checks to toolconfig
- Hold every Go file to 900 lines
- Read an ingest time through costs.ParseTime
- Wrap the price list fill's comment at the line length
- Move the costs ledger's upgrade line to its own file
- Test a transcript path against a tool's root through operation.Within
- Walk the price pages' Markdown tables once for both parsers
- Move the price pages' shared money and note patterns to pricepage.go
- One list of packed response keys for json_each
- One parse of a text time the ledger keeps, one time of a response's milliseconds
- Read a meta note and test for the meta table in one place each
- Open a price list file beside the ledger through operation.OpenRegularFile
- One name for a tool's rates note, its cached text and a stored price list time
- Read transcripts and Claude's history through one line reader
- List both tools' transcripts with one walk
- Hash with operation.SHA256Hex and encode the hook identity with jsonc.Marshal
- Point the file error doc links at operation.FileError
- Copy a price cache across file systems with operation.CreatePrivateFile
- Remove the old costs folders through operation.RemoveIfEmpty
- Name the old state folder's import log and lock through Paths
- Run the ledger's transactions through sqlitefile.Transact
- Name the ledger's side files and check address through sqlitefile
- Move transcript finding and reading to transcripts.go
- Split claude.go and codex.go by responsibility
- Split move.go by responsibility
- Split ledger.go by responsibility
- Write numbers with thousands separators in one place
- Open the guard history again after a folder move in one place
- Keep the pinned tools Workbench runs in tools.go
- Print a rate row through costs.Rate
- Name the polite stop's wait from guard.KillAfter
- Read the guard history through the guard's handle
- Measure the plan list's label in cells
- Name the setup tools from machine
- Lay out a label and its wrapped value with labelledLines
- Build both revert commands through recoveryCommand
- Read a settings filter's input in one place
- Start the full-screen views through runFullScreen
- Pad to a display width with padCell alone
- Draw the costs view's key line with hintLine
- Name the brand once and build the pills in one place
- Gather the styles cli output shares in style.go
- Split the guard view by responsibility
- Split agentcosts.go by what each part shows
- Split release.go into the release, update and setup files
- Name the guard log through guard.LogFile
- Follow the history for its readers
- Export KillAfter and LogFile
- Read a shell word's parts by one quote rule
- Merge a graph's neighbors in one place
- Name a process by procKey alone
- Keep each constant and file note with its split file
- Split history.go by responsibility
- Split watch.go by responsibility
- Keep the group checks CheckPreservable asks inside operation
- Give machine.toml's read bound one owner beside its path
- Refuse a CI change through one owner
- Name nvm's folder in one place
- Give machine work.env's path and first contents
- Check a three-part version in one place
- Name versions.toml's path once for every reader
- Read the saved answers for setup through machine's reader
- Read machine.toml through one owner with its bound
- Make each throwaway native context in one place
- Check a native edit's groups beside the group correction
- Split plan.go by responsibility
- Replace the process through Exec alone
- Open the controlling terminal in one place
- Read a terminal's size in one place
- List a process's live children in one place
- Test for a folder through one owner
- Write JSON without HTML escaping in one place
- Ask operation.CanMoveFolder whether an agent folder can be swapped
- Give the release name and digest checks one owner each
- Keep a folder that holds something in one place
- Parse a semantic version in one place
- Check a path inside a folder with links resolved in one place
- Move the HTTPS download into download.go
- Name machine.toml's path in one place
- Check a file's owner with two predicates
- Name a private write's temporary file in one place
- Give the connection string and transactions one owner
- Name the files SQLite keeps beside a database in one place
- Name the history file in its errors as every file error does
- Name a file in an error from the operation layer
- Write clock times and dates in one place
- Write counts with their nouns in one place
- Name paths from the home folder in one package
- Split state, checkpoint and context files by responsibility
- Keep a file Workbench did not write in place of the price overrides case
- Ask whether a lock is held through one IsLockHeld
- Take the graph's bars from the guard and name sqlitefile's checks
- Say each history warning from one function
- Allow the made-up bearer token the history privacy safeguard writes
- Open the ledger through a shared private SQLite open
- Take the import lock and close the old path through the operation helpers
- Add one all-checks job and push the release changelog with a deploy key
- Bump the minor-and-patch group with 8 updates (#6)
- Group Dependabot's minor and patch updates and merge them once CI passes
- Read the selected source's pins through one helper
- Lint this repository with golangci-lint 2.15.0, the version machines install
- Lay out the source by command name
- Pin current Node, Go, Rust and Python lines with uv 0.13.7
- Open weekly Dependabot updates for Go modules
- Check runtime version pins weekly against endoflife.date
- Compact every model's context at 400,000 tokens
- Judge the hidden root again on Linux in the stamps-below row
- Keep the targets check only in the exited-root row
- Let the watcher drop the SQLite driver's netdb tables
- Run the watcher's collector at 50 GC percent
- Build each tick's snapshot and parent index in the last tick's
- Keep the process list's buffers between reads
- Pin that a stamp-named agent is protected right after a handover
- Pin the watcher's rules against a wrong detached stop
- Keep the stamp cache beside the stamp it reads
- Stop shadowing the choice's candidate in findUnits
- Keep the answers test in a real folder

## [v0.1.31](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.31) - 2026-11-02

### Features

- Label a Claude plan by its display name, so Max 20x reads Ultra

### Fixes

- Label the unpriced note "warning:" in yellow
- Lay a report's tables out as one grid and name unpriced models in one note
- Add the organization name only to Team and Enterprise plan labels
- Show a dash, not $0.00 and an unpriced flag, for a model without a rate

## [v0.1.30](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.30) - 2026-10-30

### Features

- Compact memory in clear-cache so Windows can take it back

## [v0.1.29](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.29) - 2026-10-26

### Features

- Set the TUI mouse scroll speed to 3

## [v0.1.28](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.28) - 2026-10-23

### Features

- Warn in the plan when a dispatch server is registered but not built
- Install the VS Code extensions into the distribution's VS Code server
- Ask for Windows Terminal's color scheme, Kanagawa Dragon by default
- Default-distro also sets Windows Terminal's default profile, asked only when there is a choice
- Register the Claude Code dispatch servers through mcp-gate
- Mcp-gate starts a server only inside the work folder
- Per-folder credential files with a shell hook and deny rules
- Record which distribution writes each shared Windows file
- Move the saved work tokens into work.env
- Start the dispatch servers through mcp-gate
- Read the role folders everywhere instead of ~/repos and ~/dev
- Support AlmaLinux 10 with dnf and an EPEL step
- Ask a folder for each role
- Remove Bitwarden; run bw lock first to clear its cached session

### Fixes

- Update no copy of Codex or Claude Code while more than one is installed
- Keep the Windows Terminal profiles and color schemes Workbench does not manage
- Put ~/.local/bin on PATH before .bashrc stops for a non-interactive shell
- Never start the scripts' PATH with an empty entry, and keep /usr/local/go ahead of a system Go
- Keep system folders behind the user's tool folders in apply scripts
- Install libatomic on AlmaLinux and use Workbench's own Go over a system one
- Say whether a refused answer is missing, invalid or derived, and how to give each
- Check for an unasked answer before setup downloads anything, as the questions read it
- Refuse an unattended run missing an answer before native init, naming it
- Resolve a name-form Terminal default against the file's own list, and say what the blocked default-distro step already did
- Match a renamed Terminal profile only by whole word
- Bind default-distro to this distribution's own Terminal profile and never report a skipped Terminal change as done
- Warn about a saved choice only when the plan has no such step
- Keep an approved apply from tripping on the dropped answer, and say why an env line is skipped
- Refuse the regex match variables the hooks overwrite
- Ignore a saved restart_wsl_path and drop it on the next write
- Refuse every name the shell hooks run through and pad only with space and tab
- Refuse padded values and reserved names
- Run cmd.exe with /d
- Ask the Jira, GitLab and dispatch folder instead of hard-coding them
- Decide Claude Code's first run from its real config file
- Keep the approved settings through Claude Code's first run
- Install the C++ compiler when only gcc is present
- Cap the Go read of the writer record
- Say what 0005 really checks before leaving work.env alone
- Change only servers that need it and block only when there is work
- Unset exactly what the hook loaded and skip empty values
- Cap the writer record's Windows reads and writes at 60 seconds
- Show the token note in the plan and never drop tokens on a rejected file
- Keep a trust table the active role writes
- Drop the create-spec alias, which pointed at a session scratch file
- Turn on application cursor keys so Terminal.app sends the wheel as arrows
- Restore the terminal's alternate scroll state at exit instead of resetting it
- Leave the mouse to the terminal on every screen of the memory view

### Documentation

- State the default-distro name rule, drop release history, and name the renamed-profile residual
- Say when default-distro is asked, how it finds the profile, and the new take-over titles
- Describe default-distro setting Terminal's default profile
- Say an approved apply that drops restart_wsl_path exits 4 once
- Drop the last RestartWSL mentions and state the employer-value rule truly
- Say a new work.env starts with the answered addresses
- State the deny rules' limits, Codex relaunching the gate and symlinked folders
- Record the first-apply re-run
- State the gate's measured idle cost
- Record the AlmaLinux 10 and role-folder checks
- Correct the WSL probe timing and review wording
- Claude-mcp changes only the servers that need it
- AlmaLinux 10, role folders, env files and the MCP gate
- Resolve the final verification's findings
- Resolve the plan review's findings
- Pre-release sign-off, Windows-safe checks and cleanup
- Implementation plan for the AlmaLinux work distribution
- Resolve the final review's notes in the AlmaLinux work design
- Fix the second review's gaps in the AlmaLinux work design
- Close review gaps in the AlmaLinux work design
- Route both agents' dispatch entries through the launch gate
- Start work MCP servers only inside the work folder
- Load each env file only inside its own folder
- Token migration, personal.env and configurable role folders
- Work credentials in one work.env read by both agents; remove Bitwarden
- Record EPEL step, distro-neutral Windows writer and Ubuntu role
- Design AlmaLinux 10 as a separate work distribution
- Say what the Terminal.app probe showed and no more
- Name only sourced terminals for alternate scroll and reflow the mouse paragraphs

### Maintenance

- Tidy the WSL environment, the 0005 lookup and edge cases
- Remove the RestartWSL helpers
- Cover the answer save in the token safeguard test
- Share the apply-step command, script check and private create

## [v0.1.27](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.27) - 2026-10-18

### Features

- Turn on the terminal's alternate scroll so the wheel scrolls the details
- Scroll the details and free the mouse there for text selection
- Label a worktree by its repository and drop the retry note
- Mark the selected row with a band, take the mouse, split long commands in details
- Turn the mouse on in the costs view
- Print measurements with two decimals and capacities whole
- Give the memory view the guard's colors, a four-line header and arrow keys
- Read the machine's used memory on macOS and Linux
- Color the log's level, agent and sizes in the pinned colors
- Scaffold the guard's pinned colors and a used-memory field
- Add workbench guard memory, a live view of tracked commands with a stop menu
- Serve snapshots and take a person's stop over a peer-checked Unix socket
- Print the guard log one event per line with an id, project and key=value fields
- Measure each tracked command every tick and record how long it ran and its peak
- Note each call's folder, project and subagent and prefer the command in the note's folder

### Fixes

- Match the saved alternate scroll state with a restore when it stays on
- Keep the mouse in the stop menu, ask the terminal before setting alternate scroll
- Cap a rate override at 1000 USD per million tokens
- Keep $' ' and case … esac whole, end a comment at its line and say what the log's cmd holds
- Keep the key line on screen when a long reason shortens the details
- Refuse rates out of range, scroll where the wheel selects nothing
- Color a size from where it prints as 1.00 GB and 4.00 GB
- Show here-documents, tests and groups whole in the details
- Keep the command, status and memory in details that do not fit
- Keep every color on the selected row's band at 3:1 or more
- Wrap the reason a page could not open
- Keep the marker on the name's line in a stacked table
- Print one figure for the same responses on every view
- Show the swap total whole when no swap is in use
- Keep the clock and the stop menu clear of the header, drop the unused release
- Show swap not in use as 0, not as a missing reading
- Keep the stop menu below a status line that wrapped
- Warn on unmatched notes, size a person's stop like the guard's, keep provider IDs apart
- Refuse a person's stop from under an agent running as PID 1
- Mark dry-run rows, keep the view inside 60 columns, make the socket owner-only
- Stop only the commands the menu opened with, and say what a dry run did
- Refuse --json and --non-interactive in guard memory, detect another protocol by error
- End a carried command whose root died during the handover, with who stopped it
- Carry the finished commands and who stopped each across a handover
- Log a repeated forced stop only when it kills, and name the protocol version from its constant
- Pass the listening socket without switching it to blocking mode
- Report a zombie's or exited process's folder as exited and read proc_pidinfo's int result
- Leave merge commits out of the changelog

### Documentation

- Describe the scrolling details and text selection there
- Describe the band's contrast, the details' cut and what splits
- Describe the selected row's band, the mouse and the details' command steps
- Say how dollar figures add up and round
- Describe the mouse in the costs view
- State the size rule and update the examples to it
- Wrap the view's lines and name what the reader needs
- Say what the hello checks and wrap the view's lines
- Record the header, color and arrow-key check
- Describe the memory view's header, colors and arrow keys
- State where the used memory comes from
- Point the guard design at the log's pinned colors
- Describe the log's pinned colors and why they are pinned
- Wrap the id sentence and state the stop test's risk as the docs do
- Match the log examples, the stop check, CI linting and tests to the code
- Describe dry-run marks, narrow-window lines and the socket's mode
- Name the macOS and Go versions the latest checks ran on
- Record the guard memory view and platform package checks
- Describe what a handover carries and the view's refusals and limits
- Describe shared files beside the per-system pairs
- Show the platform package's shipped layout and System's Go names
- Keep the guard's floor rule in the guard's memory comment
- Add the platform package to the owners table
- List the platform package and realign the layout listing
- Capture the Linux baseline from an image with CA certificates as a non-root user
- Plan the baseline apply from a home outside the worktree with the pinned tools installed
- Capture the apply plan in the baseline and drop the init flag that does not exist
- Keep the socket path helper out of the log reader's file
- Avoid shadowing make in the pairing test and name the assembly symbol rename
- Apply the second plan review: handover listener variable, manual-stop ordering, pure folder preference
- Apply the plan review: asynchronous manual stops, folder preference, handover descriptor and sources
- Plan the platform package, the log line format and the memory view
- Keep the stop reason out of the log line and name the unlisted keys
- Use the guard's real event names and verified counts in the spec
- Cite the short-ID and htop sources and use neutral examples
- Design one package for operating-system calls and platform facts
- Name the per-tick memory reader apart from the stop's
- State the memory view's platform code and the code it reuses
- Design the log line format and the live memory view

### Maintenance

- Lint the linux and the darwin target by name
- Open the handed-over descriptors one per line
- Keep the snapshot builders in view.go, apart from the message format
- Place nvm's folder in ToolFolders on both systems
- Share IsTerminal over each system's termios request
- Name the Python policy folder after its package so imports need no alias
- Name the documentation-only file doc.go
- Move the file and socket calls and read a process's folder and peer on both systems
- Declare the system name once, beside the other platform facts
- Move the guard's process, memory, signal and libc calls into one package
- Read every platform fact and WSL once from internal/platform
- Add the package that will own operating-system calls and platform facts
- Explain rules in comments instead of citing design documents

## [v0.1.26](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.26) - 2026-10-17

### Features

- Log a watcher's exit on a signal
- Hand the watch over to the release an update installs
- Start a detached process from a command with descriptors to pass on, and take on a passed lock
- --since and --until take the forms guard logs --since takes
- Remove the guard log's old free-text lines
- Show the watcher's raw output and unmatched notes in guard logs
- Log events as JSON Lines and show them with workbench guard logs
- Update Codex and Claude Code through the installer that put them there
- Keep the costs files in Workbench's folders, and move them with workbench migrate
- Stop the largest agent command before memory runs out

### Fixes

- Tidy release-note wording and keep an installed row with no releases
- Show an installed pre-release or local build in version --list
- Replace a local build only when it runs as the active release
- Replace a local build with the latest published release
- Say why a release newer than the latest published one is kept
- Keep the watcher's own output out of its log, and follow any cut by an offset map
- Let a log cut that adds more than it drops grow the file
- Take the higher of the user and managed minimumVersion floors
- Ignore a relative CLAUDE_CONFIG_DIR in settings, and keep reading ~/.claude/projects after a move
- Cut logs in place without losing lines, and follow them by position
- Report a CLAUDE_CONFIG_DIR or CODEX_HOME that moves an agent away from Workbench's settings
- Plan no native Claude Code update below its settings' minimumVersion
- Verify Claude Code's binary before it runs and set a floor that never stops updates
- Keep Codex and Claude Code's own updaters on and check Claude Code's signed manifest
- Leave a Homebrew Codex or Claude Code on Linux without adding an npm copy
- Stage native's writes in the run's private folder and check that folder's group
- Prefix only the enforced hooks that run workbench with its path
- Match only by call ID where Codex sets them, and tick at 1 s at warning
- Refuse a native file whose folder group the user cannot set
- Bind Workbench's runtime folders into approved plans
- Read Linux extended attribute names into a buffer
- Match Codex commands by call ID, guard a PID 1 agent, drop abandoned notes
- Run the agent hooks from the apply's bin folder
- Match every agent shell form, read the cgroup, and hold soft signals
- Read ACLs through libSystem's getattrlist and fgetattrlist
- Open the ledger once per command and let empty old folders wait
- Log what the worker's move left once the ledger moved
- Gate every ledger open and finish the review's costs fixes

### Documentation

- Record the observed v0.1.26-rc.1 pre-release run
- Explain release-note ranges and the changelog tag choice
- Describe the full, pre-release and local channels
- State when update replaces a local build
- Describe the published stamp and local build naming
- Record the watcher handover observed on Linux
- Describe the watcher's handover to a newly installed release
- Let a migration drop a held-open log's old-format lines
- Describe how Workbench reports an agent config folder moved by its variable
- Describe verify-before-run, the rising floor and the launcher rule for agent updates
- Correct ADR 0009 and describe the agent updaters, channel and signed manifest
- Describe the Codex and Claude Code updates and record ADR 0009
- Restore the measured ingest timings and reflow reworded lines
- Name the container inits never taken for an agent
- State behaviour, not history, in the records, specs and comments
- Record the overlay home check with the landed attribute read
- Say a harness process with a note's exact shape is tracked
- Record the Linux agent, pressure and migration runs
- Bind the folders, gate at the open and follow the bin folder in the designs
- Describe the shapes, cgroup reading, holds and abandonment the guard has

### Maintenance

- Allow the Claude Code signing key's public fingerprint
- Write each release's notes from an explicit tag range
- Publish a hyphenated tag as a GitHub pre-release
- Drop the message explaining why update keeps a newer local build
- Pin Codex 0.163.0 and Claude Code 2.1.301, the versions the guard was observed with
- Drop writeTable's unparam exception
- Call libSystem from one place and sweep stale writes once
- Use wg.Go and errors.Is for missing files
- Name the old-location variables once, in Go
- Sweep stale write temporaries in one function for notes and killed
- Own error categories and removal of a missing path
- Write notes and price caches with ReplacePrivateFile
- Start detached children and cap logs in one place
- Own private folders and folder syncs in one place

## [v0.1.25](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.25) - 2026-10-14

### Fixes

- Drop the Todo Tree cleanup, which AGENTS.md's no-migration rule forbids

## [v0.1.24](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.24) - 2026-10-14

### Features

- Switch to Better Todo Tree and remove retired extensions and settings

## [v0.1.23](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.23) - 2026-10-12

### Fixes

- Print the approved plan by what runs, and count steps like the header

## [v0.1.22](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.22) - 2026-10-12

### Fixes

- Let tools update when they only move Homebrew's Python
- Stop warning about updates Workbench skips on purpose

## [v0.1.21](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.21) - 2026-10-12

### Features

- Say to reload the shell after apply changes its startup file

### Fixes

- Tell Claude Code and Codex to give rg a folder and cat a file

## [v0.1.20](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.20) - 2026-10-12

### Features

- Infer the account of usage Claude Code never recorded
- Complete commands, flags and their values with Tab

### Fixes

- Count inferred usage under its account without a label

## [v0.1.19](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.19) - 2026-10-08

### Fixes

- Match Claude Code's read deny rules to the credential files they guard

## [v0.1.18](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.18) - 2026-10-06

### Fixes

- Name each Claude Code row by the organization that answered

## [v0.1.17](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.17) - 2026-10-06

### Features

- Name a plan no sign-in recorded by its organization

### Fixes

- --all help names this machine's project folders
- Wait for a running ingest before the first report
- Name only the project folders that exist on this machine

### Maintenance

- Sum a report in one pass instead of grouping in SQLite

## [v0.1.16](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.16) - 2026-10-06

### Fixes

- Drop the retired claude-costs hook and keep the Codex status line's usage items

## [v0.1.15](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.15) - 2026-10-06

### Fixes

- Say outright that nothing was applied

## [v0.1.14](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.14) - 2026-10-06

### Fixes

- Name the folder when one of Workbench's own folders is a link or a file
- Say why nothing was installed into ~/.local/bin
- An apply stopped mid-run or by a crash can be reverted, and ctrl+c says it was interrupted

### Documentation

- Say a file chezmoi creates takes its temporary folder's group
- Record interrupted and crashed applies and the ~/.local/bin reasons
- Revert checks the files an interrupted apply left unrecorded

## [v0.1.13](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.13) - 2026-10-05

### Fixes

- Say plainly what a skipped step is missing, including the Command Line Tools for cargo
- The apps step says Homebrew is missing rather than that an install failed
- A failed setup step reports itself and the others still run
- A failed setup step no longer stops the steps after it
- Restore the rest and keep folders that now hold other files
- A failed setup step keeps correct files recorded as written and says plainly what to do
- A failed download or app install blocks its own step instead of stopping the apply
- Name the edited files and the folders that block a revert

### Documentation

- Record failed steps that leave the others running and the revert that keeps filled folders
- Describe the kept folders on revert and steps that never stop the others
- Record the v0.1.12 release checks and the failed-step fix
- Describe blocked apps and extensions and a failed setup step

## [v0.1.12](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.12) - 2026-10-05

### Features

- Add an optional step that turns on Touch ID for sudo
- Leave the Mac password to sudo where Touch ID is on for it
- Install a checkout's pinned tools with update --local-build

### Fixes

- Keep the Touch ID step from prompting without a terminal
- Drop the sudo approval the password helper's answer leaves when the apply ends
- Give the terminal back as it was lent, so ctrl+c at the password helper's prompt leaves echo on
- Never leave a password read pending, so ctrl+c at the prompt cannot hang the apply
- Wait for the package lock that unattended-upgrades holds on a new Ubuntu machine
- Keep ~/.config private (0700)
- Ask for the Mac password once per apply and answer Homebrew's sudo requests
- Name the missing, invalid or unknown key when machine answers are refused
- Name the file and the chmod that fixes a private file open to other users
- Name the workbench path the shell can run in the unfinished-apply hint
- Write the GitHub sign-in helper on the first apply, before gh is installed
- Ask for the Mac password up front only to install Homebrew
- Say what the runtimes step will install before nvm, uv or rustup exist
- Keep ~/Library/Application Support private as macOS makes it
- Ask for the Mac password up front when an apply installs apps
- Name the full workbench path in the Mac password messages
- Name the full workbench path until a new terminal finds it
- Ask for the Mac password once before an apply installs Homebrew or apps
- Refuse an unreadable Windows settings file instead of reporting a change
- Keep comments and layout when merging VS Code settings
- Keep the comments of a settings file intact while planning
- Refresh Homebrew's index before an attended apply plans updates
- Name a qualified uv version once when the pin repeats an extra
- Refuse tool pins that name another download host or path
- Messages and comments no longer name the removed --source flag
- Missing-tool and missing-answer messages name a command that works
- Apply --local-build installs the checkout's pinned tools
- A saved choice this host does not offer warns instead of blocking
- A signal ends a prompt instead of waiting for a key
- Keep plan details when --approve-plan skips the prompt
- Version works when the saved state is unreadable
- Invocation errors say what was wrong
- List --approve-plan in --help
- Refuse an apply nobody approved before it downloads or saves anything
- Homebrew's update check uses the proxy and CA settings
- An empty VS Code settings.json counts as no settings
- A failed Windows download blocks only the steps that need it
- Windows setup is off until you tick it
- The pinned Rust toolchain becomes the default
- Windows setup no longer ticks the Terminal, PowerShell and font steps
- Stop listing toggles that cannot switch their files off
- The WSL plan renders the Windows scripts with the distribution name
- The Windows VS Code settings merge leaves unchanged files alone and keeps comments
- A broken or interrupted Windows oh-my-posh or font install is repaired
- An unreachable Windows side blocks its own steps, not the whole apply
- Homebrew cleanup keeps a formula when moving it to core fails
- Previewing an apply no longer refreshes Homebrew
- A missing docker CLI no longer fails the clean-Mac tools step
- Skip unticked sections in shared macOS and editor scripts
- Share one coding-agent check and carry npm, cargo and git CA settings
- Install private tools without leaving a truncated file behind
- Carry proxy, CA, color, locale and agent settings into the new runtime
- A date filter covers dated responses only
- Retry the WAL switch when two creators race for a new ledger
- Price Claude Code fast mode at the fast-mode rates
- Keep a forked Codex response when its parent was not read
- Price a model by its most specific rate, not its highest source
- Count and date the headline from the rows the report shows
- Report days and months in the machine's time zone
- Keep the ledger private and let two first-time creators share it
- Lay out new extensions.json entries in the file's own style
- --extensions indents the entries it adds to extensions.json
- --ci recognizes a test step written as a block scalar
- A ruff.toml below the project root blocks Python configure
- An existing [tool.pyright] table stops Python configure
- Stop the enclosing-project search at the repository root
- An unrelated lockfile no longer blocks Python configure, and a slow inspect says to narrow the scope
- Replace an older copy of the managed Claude hook instead of keeping both
- Fail when the oh-my-posh installer download fails
- Escape name and email for git and render vim without --wait
- Keep Codex-owned keys, inline hooks and user Claude hooks on apply
- Reuse download connections and say when GitHub limits requests
- Use gh only when it is logged in to github.com
- Repair a modified staged release, keep the previous release on reinstall, and time out stalled downloads
- Reject an empty or malformed VERSION instead of panicking
- Trust Workbench and home-level tool directories when $HOME holds a project marker
- Let any newer checkpoint supersede an incomplete one
- Do not flag files as edited outside when native wrote them last
- Do not overwrite another destination's unfinished-apply record
- Keep applies unblocked by retention, torn journals, stray files and incomplete checkpoints

### Documentation

- Say the Touch ID step can be the first to need the Mac password
- Record the Touch ID for sudo VM runs
- Describe Touch ID for sudo and the touch-id-sudo step
- Use Touch ID for sudo where it is on, and offer a step to turn it on
- Say a wrong password is asked again
- Describe dropping the helper's sudo approval and restoring the lent terminal
- Record the Mac password and ~/.config VM runs
- Point contributors at the decision records
- Count --approve-plan at a terminal as attended
- Note that the password check leaves no sudo approval behind
- Record the decisions to ask for the Mac password once per apply and keep ~/.config private
- Record the clean macOS 15.7.7 VM provisioning run
- Rewrap the Homebrew refresh paragraphs
- Describe the Homebrew refresh before an attended apply plans updates
- Describe cost checks and specs without one machine's figures
- Acceptance header, WSL themes, line widths, and --approve-plan keeping the plan
- Costs JSON span, update-time private tool files and release notes placement
- Acceptance record, ledger and Codex specs, plans and Python policy match the code
- Contracts, design and selection spec describe the checkpoint, consent and Windows rules as implemented
- Plan view comments no longer describe parent steps
- Usage, WSL and macOS notes describe the consent gate, opt-in Windows steps and recovery as they now work
- AGENTS.md states the consent rule, Windows setup rule, ledger exception and test scope

### Maintenance

- Pin the render and secret-scan runners to ubuntu-24.04
- Drop the plan view's locked parts
- The shared-script safeguard also reads the WSL scripts
- Lint the darwin target and shellcheck the repo scripts
- Verify git-cliff by checksum, guard the changelog commit, require pin SHAs
- Make the archive traversal safeguard fail when either path guard is off

## [v0.1.11](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.11) - 2026-10-03

### Fixes

- Read the organization Claude Code records and fill a session's plan from its own transcript

### Documentation

- Source the credential_org version and note the backup rotation limit

## [v0.1.10](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.10) - 2026-10-03

### Features

- Draw the plan as one grouped view with a detail panel, full-screen diffs and mouse
- Ask once, then apply the saved choices unless something new needs deciding
- Give each planned file a title, merged or owned, line counts and a capped diff

### Fixes

- Never prompt or apply unasked for a coding agent, even in a pseudo-terminal
- Cap every Windows call at 60 s, let one failing call block only its step and clean up behind the calls
- Judge a setting by its own key name and mask more credential shapes in the diff and the settings list
- Keep the macOS package probe from fetching Homebrew data, and allow the masking test's made-up token
- A step whose check could not finish says so on its row
- Say "could not check" when a Windows call gives no answer instead of showing a change
- Mask the value after a credential flag in mixed lists and label hidden hashes in the settings list
- Keep the service tier Codex's /fast toggle chose instead of resetting it on apply
- List the settings a merge changes instead of a line diff of the re-ordered file
- Draw steps with nothing to change without a box, make --reset forget decided, and cap the font registry read at 3 s
- Never apply unasked without a terminal, record only what was shown to decide, and tidy the plan view
- Make the Terminal part idempotent, cap the PowerShell call, and keep the .wslconfig probe in line with its merge
- Count moved lines in file diffs and mask more credential shapes in them
- Hide new folders, skip prompts for undecided effects with nothing to change, and keep Already set text whole
- Keep the RestartWSL helper's own shutdown prompt
- Show every group in --dry-run and the final frame, compact only for the no-prompt run
- Cap the slow Windows probe calls and let only the parts write Terminal and PowerShell files

### Documentation

- Rewrap the apply paragraph
- Describe the decided list, terminal rule, per-key WSL preview and the changed Terminal copy
- Describe decide-once apply, the new plan view and observed checks
- Fold the approved plan view into the plan-selection spec
- Specify decide-once apply, host-relevant effects and one plan view

### Maintenance

- Wire the plan view to the consent flow and keep each Windows part's own choice
- No-change probe lines, one Windows call per script, no prompts, self-sufficient Windows parts
- Plain wording for every effect, plain probe notes and a 15 s probe limit
- Add the plain-words fields and the detail and diff renderers to the contract
- Add the decide-once contract: decided, no-change probes and one plan renderer

## [v0.1.9](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.9) - 2026-10-01

### Features

- Give each row's email its own evidence, apart from its subscription's
- Bind sessions and observe sign-ins on every ingest run
- Report accounts by email and subscription, show sign-ins and evidence in status
- Read each Codex row's plan, account and root session from its rollout
- Read each tool's subscription from its sign-in
- Attribute rows from session bindings and observed sign-ins
- Say why each unpriced model has no rate and where to add one
- Status names each hook's state, and wrapped values stay in their column
- Any service tier word prices from its own table, and a snapshot without one is standard
- Apply ends by reading new Claude Code and Codex usage into the costs ledger
- Codex runs the costs ingest hooks on every role, trusted by the config merge
- The codex tab shows one cache-write column and names each service tier
- Record codex responses from rollout files, priced at the service tier they ran at
- Ingest reads transcripts in parallel, keeps per-file source state and spots rewritten files
- Ledger schema 3 keeps per-file source state and service tier changes

### Fixes

- Label a Claude organization type as Max, Team or Enterprise
- Resolve a nested Codex subagent's rows to its root thread
- Refuse a development ledger at schema 3 instead of reading half of it
- Mark the stored root of an upserted row for re-attribution
- Run the session hooks synchronously and pass the session id to the worker
- Attribute rows of a run cancelled before ResolveAccounts
- Keep a fork's copied response until its parent's rollout is read
- Price tiers again when a change arrives late, through rowless subagents, and as Codex served them
- Read Codex forks and versions as Codex wrote them
- Split a service tier only off model ids Codex composed
- Price each Codex response at the tier Codex sent it at
- A ledger no tier check of this build has seen gets one full check
- A fork's first copied token_count no longer counts its parent's response twice
- Apply trusts Workbench's hooks without re-enabling one turned off
- The last tier snapshot in a millisecond wins, and the tier check covers only what a run wrote
- Resolve CODEX_HOME to its real path as Codex does
- Cancelling an ingest stops its transcript reads at once
- A transcript caught mid-rewrite is read again from the start
- The report reads a tool's transcripts inline when the ledger has none of its rows yet
- The codex config merge names the type of a hook it cannot trust
- Tier changes stamped in the same millisecond resolve in file order, and a tool without cache-write columns keeps the report aligned
- A hook workbench no longer installs loses its codex trust
- Status labels line up when more than one tool is recorded
- A codex file with any usage record, copied or its own, never counts token_count events
- A pending service tier follows the copy whose attribution the ledger keeps
- Render checks run unattended on a WSL host

### Documentation

- Specify per-field email evidence, subscription labels and the nested-subagent root walk
- Number the subscriptions section after verification
- Say what a mid-session login and a SessionEnd-only binding do
- Record the subscription verification and what still falls to unknown
- Describe per-row accounts and what a running session does after a login
- Specify per-row subscription attribution
- Codex first ingest observed on the host's disk
- Codex first ingest re-observed at 18 seconds, and the spec says what bounds it
- Codex costs observed on a WSL host
- Codex costs implementation plan
- Codex costs out-of-scope list matches tier pricing
- Price codex responses at the service tier they ran at
- Workbench trusts its own codex hooks
- Codex costs design

### Maintenance

- Fix the per-row subscription contract
- Check each Codex session event's ingest hook and its own trust entry
- A later copy with larger usage is never skipped as a no-op
- The ledger skips the disk sync at each commit, and read-ahead counts only the bytes left to read
- Codex lines are typed by their head and decoded once, and reads run further ahead
- The ledger prepares its statements once per file and skips copies that change nothing

## [v0.1.8](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.8) - 2026-10-01

### Features

- Select a project or model and open its page by model, day and session
- A colored report with share bars, a headline total and a full key line
- Workbench costs replaces the claude-costs script behind a generic source interface
- One line per repository, plain column names, --detail and --tokens
- Update installs the release and its tools only; apply owns the machine
- Branded apply checklist with remembered effect skips, --yes, --reset and --local-build
- Probe effect deltas, check effects by saved selection and skip their scripts
- WORKBENCH_PROBE mode prints each effect's delta without changing anything
- Effect selection model saved in machine.toml [effects]

### Fixes

- The editor scripts probe the work editor extension, so work-tools is never unprobed
- Update without a version never installs a release older than the active one
- No local VS Code desktop is nothing to do, not a failed apply
- Setup leaves machine.toml untouched when its answers and skips are unchanged
- Status reports the hooks installed only when they call workbench costs ingest
- An isolated destination never records itself as the machine's applied configuration
- --approve-plan refuses a stale digest even when nothing would apply
- Left goes back from a project page instead of switching tools
- Share bars fill the terminal's whole width
- Apply removes the replaced claude-costs script and its completion
- The checklist leaves exactly its decided list on screen
- Align and clear the checklist, keep labels readable, wrap result lines
- Fit every table to the terminal; probes write nothing and stop on Ctrl-C
- Approve the selection the recheck computes under --reset
- Rerun partially skipped scripts, keep foreign skips and save all-unchecked selections

### Documentation

- Observed checklist, remembered skips and update/apply split on a WSL host
- Shift+tab switches the costs tabs; synthetic figures in the report example
- Costs tabs per tool, a resize-aware checklist and an ASCII fallback
- One color-profile test for tables and result marks; lint-clean table code
- Render terminal-width tables through lipgloss and charmbracelet/x/term
- Lock in workbench costs with a generic source interface and terminal-width tables
- Apply checklist, remembered skips, update/apply split and the unattended recipe
- Fix the apply plan selection spec and plan after review
- Revise the claude-costs report view and add its implementation task
- Add apply plan selection implementation plan
- Add apply plan selection and update/apply split design spec

### Maintenance

- Pin golangci-lint v2.14.0, which runs on Go 1.27

## [v0.1.7](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.7) - 2026-09-30

### Features

- Run claude-costs ingest from async session hooks
- Report and status from the ledger
- Layered rate card with best-effort official refresh
- Silent detached hook entry with single-instance lock
- Ingest transcripts into the ledger by offset
- Ledger schema and command skeleton

### Fixes

- Pass an int64 default to promptIntOnce for WSL processors
- Merge .wslconfig keys case-insensitively
- Keep the largest usage per request and resolve rates by source order
- Ledger advisor-tool usage as its own rows

### Documentation

- Record observed ledger checks
- Match the Task 4 override error text to the code
- Gate the Task 6 render check on an interactive route
- Apply review fixes to the ledger plan and spec
- Add claude-costs ledger implementation plan
- Add claude-costs ledger design spec

## [v0.1.6](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.6) - 2026-09-29

### Fixes

- Rerun the runtime and tool installs only when their own pins change

## [v0.1.5](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.5) - 2026-09-29

### Fixes

- Say the machine questions were cancelled instead of a missing-file error

### Maintenance

- Separate changelog releases with one blank line

## [v0.1.4](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.4) - 2026-09-28

### Features

- Apply sets up and asks; update installs a release, then applies

### Fixes

- Refuse an unknown --effect before update installs anything
- First-time setup, role changes and gaps from the dotfiles review

### Documentation

- Describe apply's setup step everywhere it was still update's
- Stop naming the latest release, so a tag needs no follow-up edit
- Record the v0.1.3 release

### Maintenance

- Generate the changelog and release notes when a version is tagged

## [v0.1.3](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.3) - 2026-09-28

### Fixes

- Show Homebrew's version for an app update unless the app moved past it
- Mark setup unchanged when its tools were already in place

### Documentation

- Say newerVersion is stricter than Homebrew for non-numeric parts
- Say which older releases ask twice on update

## [v0.1.2](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.2) - 2026-09-28

### Features

- Ask update's one real question, and show a clear result

### Fixes

- Install Workbench's tools on every update; rewrite the acceptance record

### Documentation

- Record the v0.1.1 release and the update from v0.1.0

## [v0.1.1](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.1) - 2026-09-28

### Fixes

- Plan only the steps that will run, and quiet repeat output
- Skip approval when a config-only apply has nothing to change; refresh docs

### Documentation

- Record v0.1.0 and drop the private-repository hints

## [v0.1.0](https://github.com/Sawmonabo/workbench/releases/tag/v0.1.0) - 2026-09-26

### Features

- Simplify the commands to apply, update, version, doctor and revert
- Show live progress while Workbench plans and sets up tools
- Name what each tool update brings along and stop Homebrew asking twice
- Offer command-line tool updates in the plan like app updates
- Start Claude Code in bypass-permissions mode
- Leave the Claude and Codex model and effort to each machine
- Deploy the owner's Claude instructions, zsh notes on macOS only
- Run Homebrew maintenance on every full macOS apply
- Add Discord to the macOS apps
- Offer app updates in the plan; stop adopting hand-installed apps
- Pin GitHub Actions once in versions.toml
- Preview and apply a developer checkout without rebuilding
- Summarize each planned edit and flag local changes
- Remove releases and setup leftovers that no kept runtime needs
- Adopt dotfiles answers and document the switchover
- Publish personal releases on tag with a one-line installer
- Allow full provisioning on WSL with selectable host effects
- Select optional provisioning effects with --effect
- Implement Workbench lifecycle and project tooling
- Add shared operation context and execution foundations

### Fixes

- Let revert restore the mode of folders above Workbench's data
- Allow a safe mode change on folders above Workbench's data
- Run with the user's umask plus 022, and name the tool setup rejects
- Ask for setup approval only when setup installs or needs answers
- Plain version line, readable project plans, exit 3 on a rerun refusal
- Point the missing-tools error past --config-only
- Let a rerun of update finish setup, and keep home parents ordinary
- Leave unchanged app settings alone and settle unfinished applies
- Show plans readably and stop an interactive apply from suspending
- Give the tmux step Homebrew's PATH and correct two step messages
- Tidy the Codex header wrap and the Claude settings trailing newline
- Keep private folders private and Codex-owned settings on apply
- Accept Apple's default folder ACLs on target parents
- Keep the preserved macOS attributes in the darwin file
- Keep app-replacement copies in Workbench state
- Keep private tools that any kept release pins
- Release only CI-checked commits and install through gh without curl
- Only --source selects a developer checkout
- Order last-applied images by their latest write
- Keep the replaced release when resuming an interrupted install
- Say which step a raw error came from
- Say which tool version was found and what setup will do
- Carry common macOS attributes instead of blocking on them
- Clear review nits in operation, machine and project
- Merge Claude Code settings instead of replacing them
- Keep the newest 20 checkpoints instead of blocking apply
- Let full apply finish with a terminal and visible output
- Scan complete history on initial repository pushes
- Reserve lock directories by filesystem identity
- Preserve trusted tools and operation lock boundaries

### Documentation

- Record the interrupted recheck after approval
- Rename CLAUDE.md to AGENTS.md
- Record the Homebrew dry-run plan and the unattended apply
- Note the unchanged-file VS Code merge in contributor instructions
- Record the real-Mac dry run
- Record the tool-retention and action-pin checks
- State that dropped enforced Claude settings stay live
- Record this round's observed checks
- State the Ubuntu-only Linux scope as a decision
- Note project checkpoints carry the policy ID
- Reserve checkpoint capacity for recovery
- Resolve Workbench implementation contracts and native proofs
- Prepare implementation plan for reviewed task execution

### Maintenance

- Update Go to 1.26.8
- Read tool version pins from the selected source at runtime
- Let the release build fingerprint its own source
- Define nameSeparators before requirementName
- Type exit codes, statuses, image kinds and journal states
- Declare what each command acts on instead of matching names
- Share digest, strict JSON and project-marker helpers
- Split project planning; record only the policy ID
- Split cli commands and share plan consent
- Split machine and release functions along their stages
- Document exports and split operation's long functions
- Enable golines, gofumpt and guardrail linters
- Establish Workbench source and CLI baseline
