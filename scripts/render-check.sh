#!/usr/bin/env bash
# Render the entire chezmoi source tree for one (machine_role, versions_mode)
# pair into a throwaway destination, lint every script, and assert that no
# work-only or machine-specific content leaks. Used by CI on Linux and macOS
# and locally: scripts/render-check.sh personal pinned
#
# A third argument of "wsl" instead fakes a WSL host: the scratch config gets
# is_wsl = true plus the sizing answers that only a WSL host would prompt for
# (a real one already has them from scratch-init.sh), and only the init and
# script-lint stages run. Apply and the leak checks
# are skipped because they assume the host really is the machine being checked.
set -euo pipefail

usage='usage: render-check.sh <personal|work|both> <pinned|latest> [wsl]'
role=${1:?$usage}
mode=${2:?$usage}
extra=${3:-}
if [ -n "$extra" ] && [ "$extra" != wsl ]; then echo "$usage" >&2; exit 2; fi
repo=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
# scratch-init.sh puts its config in a directory of its own, so remove the
# directory rather than leaking one mktemp -d per run.
config_dir=
trap 'rm -rf "$tmp" "${config_dir:-}"' EXIT
dest="$tmp/home"
mkdir -p "$dest"
fail=0

# The VS Code settings modify_ scripts run `workbench vscode-settings`, so the
# native commands below need a workbench on PATH, as Workbench itself provides
# in a real apply. The wsl mode only lints and never renders them.
if [ "$extra" != wsl ]; then
    echo "==> [$role/$mode] build workbench for the settings merge"
    (cd "$repo" && go build -o "$tmp/bin/workbench" ./cmd/workbench)
    export PATH="$tmp/bin:$PATH"
fi

echo "==> [$role/$mode] init: every prompt must be answerable non-interactively"
config=$("$repo/scripts/scratch-init.sh" "$role" "$mode")
config_dir=$(dirname "$config")
# A real apply passes the dispatch servers as an answer. Give the work roles one
# neutral sample, its command in a folder with a space and a quote, so the
# Codex template's loop renders.
if [ "$role" != personal ]; then
    awk -v bin="$tmp/wb bin's/workbench" -v work="$tmp/work" '{ print } /^\[data\]$/ {
        print "    dispatch_servers = [{name = \"sample-server\", command = \"" bin "\", args = [\"mcp-gate\", \"--folder\", \"" work "\", \"--\", \"node\", \"index.js\"], env = {NODE_VERSION = \"default\"}, approve = [\"sample_tool\"]}]" }' \
        "$config" > "$config.dispatch" && mv "$config.dispatch" "$config"
    grep -qF 'sample-server' "$config" || { echo "DISPATCH FAIL: could not set dispatch_servers in $config"; exit 1; }
fi
if [ "$extra" = wsl ]; then
    # The WSL answers are already there on a real WSL host.
    sed -i.bak 's/^\( *\)is_wsl = false$/\1is_wsl = true/' "$config" && rm -f "$config.bak"
    grep -q '^ *wsl_memory = ' "$config" || cat >> "$config" <<'WSLDATA'
    wsl_memory = "8GB"
    wsl_processors = 4
    wsl_swap = "2GB"
WSLDATA
    grep -q '^ *terminal_theme = ' "$config" || echo '    terminal_theme = "kanagawa-dragon"' >> "$config"
    grep -q 'is_wsl = true' "$config" || { echo "WSL FAIL: could not force is_wsl in $config"; exit 1; }
fi
chez=(chezmoi --config "$config" --source "$repo" --destination "$dest"
    --persistent-state "$tmp/state.boltdb" --cache "$tmp/cache"
    --no-pager --use-builtin-diff --refresh-externals=never --use-builtin-git=true)

if [ "$extra" != wsl ]; then
    echo "==> [$role/$mode] apply into $dest (scripts rendered, never run)"
    "${chez[@]}" diff --exclude scripts >/dev/null
    "${chez[@]}" apply --exclude scripts
fi

echo "==> [$role/$mode] lint scripts"
while IFS= read -r -d '' script; do
    out="$tmp/rendered.sh"
    if ! "${chez[@]}" execute-template < "$script" > "$out"; then
        echo "RENDER FAIL: $script"; fail=1; continue
    fi
    if [ -s "$out" ]; then
        echo "    linting ${script#"$repo"/}"
        bash -n "$out" || { echo "SYNTAX FAIL: $script"; fail=1; }
        shellcheck -S warning "$out" || { echo "SHELLCHECK FAIL: $script"; fail=1; }
        # Probe mode must answer with effect lines only, exit 0, and never
        # reach a writer: every write or prompt sits below the probe block.
        # The agent updates script answers with nothing: the planner plans
        # its updates and does not probe it. Only provisioning scripts have a
        # probe mode; the wsl render also lints win-browser, a user binary.
        # The script runs under set -e, so every check here reports instead of
        # aborting the run.
        case "$script" in
        */.chezmoiscripts/*)
            probe_out="$tmp/probe.out"
            if WORKBENCH_PROBE=1 HOME="$dest" bash "$out" >"$probe_out" 2>"$tmp/probe.err" </dev/null; then
                if [[ "$script" == */run_after_45-agent-updates.sh.tmpl ]]; then
                    if [ -s "$probe_out" ]; then
                        echo "PROBE FAIL: $script printed something in probe mode:"; cat "$probe_out"; fail=1
                    fi
                elif ! grep -qE '^[a-z0-9-]+: .+$' "$probe_out" || grep -vqE '^[a-z0-9-]+: .+$' "$probe_out"; then
                    echo "PROBE FAIL: $script printed something other than effect lines:"; cat "$probe_out"; fail=1
                fi
            else
                echo "PROBE FAIL: $script exited $? in probe mode:"; cat "$tmp/probe.err"; fail=1
            fi
            probe_end=$(grep -n 'WORKBENCH_PROBE' "$out" | tail -1 | cut -d: -f1 || true)
            # shellcheck disable=SC2016 # the $( ... ) in the elif pattern is matched literally
            if [ -z "$probe_end" ]; then
                echo "PROBE FAIL: $script has no WORKBENCH_PROBE block"; fail=1
            elif head -n "$probe_end" "$out" | grep -vE '^[[:space:]]*#' | grep -qE 'sudo |read -r|curl -f[^ ]* -o|brew install|apt-get install|dnf install|npm install|cargo install|install -m|cp |mv |> "\$(WSLCONFIG|PS_PROFILE)'; then
                echo "PROBE FAIL: $script has a writer or prompt above its probe block"; fail=1
            fi
            ;;
        esac
        # Comment lines are not behaviour; only executable lines count as a leak.
        if [ "$role" = personal ] && grep -vE '^[[:space:]]*#' "$out" | grep -qiE 'gitlab|atlassian\.net|dispatch-|coderabbit'; then
            echo "LEAK: work-only content in rendered script $script (personal)"; fail=1
        fi
    fi
done < <(find "$repo/home/.chezmoiscripts" -name '*.sh.tmpl' -print0 \
    ; [ "$extra" = wsl ] && printf '%s\0' "$repo/home/dot_local/bin/executable_win-browser.tmpl")

if [ "$extra" = wsl ]; then
    if [ "$fail" -ne 0 ]; then echo "FAILED [$role/$mode/wsl-lint]"; exit 1; fi
    echo "OK [$role/$mode/wsl-lint]"
    exit 0
fi

# One shared data-loss safeguard: a malformed existing config must never be
# replaced by a generated body. This reuses the native render fixture, not a
# separate per-script test suite.
echo "==> [$role/$mode] malformed-input preservation"
for relative in .codex/config.toml .codex/hooks.json .claude/settings.json 'Library/Application Support/Code/User/settings.json' .config/Code/User/settings.json; do
    target="$dest/$relative"
    [ -f "$target" ] || continue
    cp "$target" "$tmp/valid-config"
    printf '[invalid input\n' > "$target"
    cp "$target" "$tmp/invalid-config"
    if "${chez[@]}" apply --exclude scripts -- "$target" >"$tmp/invalid-output" 2>&1; then
        echo "PRESERVATION FAIL: invalid $relative was accepted"; fail=1
    fi
    cmp -s "$target" "$tmp/invalid-config" || { echo "PRESERVATION FAIL: invalid $relative was replaced"; fail=1; }
    cp "$tmp/valid-config" "$target"
done

# Data-loss safeguard: the Codex and Claude modify templates once silently
# dropped user-authored config (a Codex key inside a managed table, an inline
# [[hooks.PreToolUse]] rule, a user SessionStart hook in Claude settings),
# which are executable hooks the user wrote, and the apply once wrote Codex's
# hooks.json whole, deleting every hook another tool had put in it. Render over
# a synthetic live file, require every one to survive, and require a second
# render to be byte-identical.
echo "==> [$role/$mode] user config survives the codex and claude merges"
cp "$dest/.codex/config.toml" "$tmp/codex-valid"
cp "$dest/.codex/hooks.json" "$tmp/codex-hooks-valid"
cp "$dest/.claude/settings.json" "$tmp/claude-valid"
cat > "$dest/.codex/config.toml" <<'LIVE'
default_tools_approval_mode = "prompt"

[tools]
view_image = true

[tools.web_search]
allowed_domains = ["example.invalid"]

[[hooks.PreToolUse]]
matcher = "Bash"

[[hooks.PreToolUse.hooks]]
type = "command"
command = "echo user-pretool"
LIVE
# Unauthorized-execution safeguard: Codex runs a hook in hooks.json without
# asking once config.toml records its hash under the key of its place, and
# Workbench records that for its own hooks only. The file below holds a Stop
# hook of the owner's, whose approval is the owner's and stays, like one for
# another file; an approval at a place where no hook sits (a SubagentStop one
# here) must be dropped, so nothing put there later runs unasked, and no hook
# of the owner's may gain an approval it did not have (the SessionStart ones).
codex_hooks="$("${chez[@]}" execute-template '{{ .chezmoi.homeDir }}')/.codex/hooks.json"
printf '\n[hooks.state."%s:stop:0:0"]\ntrusted_hash = "sha256:%064d"\n\n[hooks.state."%s:subagent_stop:0:0"]\ntrusted_hash = "sha256:%064d"\n\n[hooks.state."/elsewhere/.codex/hooks.json:stop:0:0"]\ntrusted_hash = "sha256:%064d"\n' \
    "$codex_hooks" 0 "$codex_hooks" 0 0 >> "$dest/.codex/config.toml"
# Codex's hooks.json as other tools leave it: a hook of the owner's ahead of
# Workbench's, a copy of a managed hook from another folder (different
# timeout), which must be replaced and not kept beside the current one, a
# group that holds such a copy and a hook of the owner's, which keeps the
# owner's, an event Workbench installs nothing on, and a key of the owner's.
printf '%s\n' '{"description":"user-key","hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"echo user-start-codex"}]},{"hooks":[{"type":"command","command":"/old/workbench agent costs ingest","timeout":1}]},{"matcher":"^compact$","hooks":[{"type":"command","command":"/old/workbench agent guard session codex","timeout":9},{"type":"command","command":"echo user-mixed-codex"}]}],"Stop":[{"hooks":[{"type":"command","command":"echo user-stop-codex"}]}]}}' > "$dest/.codex/hooks.json"
# The second SessionStart group is another copy of the managed hook (different
# timeout); it must be replaced, not kept beside the current one. The same
# holds for a guard PreToolUse hook from another folder, and the hook of the
# user's in its group stays, like the user's own group next to it.
printf '%s\n' '{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"echo user-start"}]},{"hooks":[{"type":"command","command":"~/.local/bin/workbench agent costs ingest","timeout":1}]}],"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"/old/workbench agent guard pre","timeout":9},{"type":"command","command":"echo user-bash-pretool"}]},{"matcher":"Edit","hooks":[{"type":"command","command":"echo user-edit-pretool"}]}]}}' > "$dest/.claude/settings.json"
# config.toml renders ahead of hooks.json, as an apply writes them, and reads
# the places the hooks will have from the hooks.json still unmerged.
for relative in .codex/config.toml .claude/settings.json .codex/hooks.json; do
    "${chez[@]}" cat "$dest/$relative" > "$tmp/merge-1" || { echo "MERGE FAIL: $relative did not render"; fail=1; continue; }
    cp "$tmp/merge-1" "$dest/$relative"
    "${chez[@]}" cat "$dest/$relative" > "$tmp/merge-2" || { echo "MERGE FAIL: $relative second render failed"; fail=1; continue; }
    cmp -s "$tmp/merge-1" "$tmp/merge-2" || { echo "MERGE FAIL: $relative is not idempotent"; fail=1; }
done
# The approvals config.toml kept were read from the unmerged hooks.json; the
# merged one must give the same file.
"${chez[@]}" cat "$dest/.codex/config.toml" > "$tmp/merge-2" || { echo 'MERGE FAIL: .codex/config.toml did not render over the merged hooks.json'; fail=1; }
cmp -s "$dest/.codex/config.toml" "$tmp/merge-2" || { echo 'MERGE FAIL: .codex/config.toml changes once hooks.json is merged'; fail=1; }
for kept in 'default_tools_approval_mode = "prompt"' 'view_image = true' 'example.invalid' 'echo user-pretool'; do
    grep -qF -- "$kept" "$dest/.codex/config.toml" || { echo "MERGE FAIL: codex config lost $kept"; fail=1; }
done
grep -qF "\"$codex_hooks:subagent_stop:0:0\"" "$dest/.codex/config.toml" && { echo 'MERGE FAIL: codex config kept the trust of a place in hooks.json where no hook sits'; fail=1; }
grep -qF "\"$codex_hooks:stop:0:0\"" "$dest/.codex/config.toml" || { echo "MERGE FAIL: codex config lost the owner's approval of a hook still in hooks.json"; fail=1; }
grep -qF '"/elsewhere/.codex/hooks.json:stop:0:0"' "$dest/.codex/config.toml" || { echo 'MERGE FAIL: codex config lost the trust of a hook in another file'; fail=1; }
python3 - "$dest/.codex" "$codex_hooks" <<'PY' || fail=1
import json, re, sys, tomllib
codex, path = sys.argv[1:]
merged = json.load(open(codex + "/hooks.json"))
hooks = merged.get("hooks", {})
state = tomllib.load(open(codex + "/config.toml", "rb")).get("hooks", {}).get("state", {})
ours = re.compile(r"workbench'? agent (costs|guard)( |$)")
bad = 0
def fail(message):
    global bad
    print("MERGE FAIL: codex hooks.json " + message)
    bad = 1
commands = [h.get("command", "") for groups in hooks.values() for g in groups for h in g.get("hooks", [])]
for kept in ("echo user-start-codex", "echo user-mixed-codex", "echo user-stop-codex"):
    if commands.count(kept) != 1:
        fail(f"holds {commands.count(kept)} of the owner's hook {kept!r}")
if merged.get("description") != "user-key":
    fail("lost a key of the owner's")
if any("/old/workbench" in command for command in commands):
    fail("kept a copy of a managed hook from another folder")
if sum(1 for command in commands if ours.search(command)) != 5:
    fail("does not hold Workbench's five hooks once each")
# Workbench's groups come first under each event, so the keys of their
# approvals never move, and Workbench's are the only approvals the apply adds.
managed = set()
for event, label in (("SessionStart", "session_start"), ("SessionEnd", "session_end"),
                     ("PreToolUse", "pre_tool_use"), ("PostToolUse", "post_tool_use")):
    first = True
    for g, group in enumerate(hooks.get(event, [])):
        mine = [bool(ours.search(h.get("command", ""))) for h in group.get("hooks", [])]
        if any(mine) and not (all(mine) and first):
            fail(f"has a Workbench hook under {event} behind or beside another")
        first = first and all(mine)
        managed.update(f"{path}:{label}:{g}:{h}" for h, yes in enumerate(mine) if yes)
trusted = {key for key in state if key.startswith(path + ":")}
if trusted != managed | {path + ":stop:0:0"}:
    print("MERGE FAIL: codex config trusts " + ", ".join(sorted(trusted ^ (managed | {path + ":stop:0:0"}))) +
          " differently from Workbench's own hooks and the owner's one approval")
    bad = 1
sys.exit(bad)
PY
grep -qF 'echo user-start' "$dest/.claude/settings.json" || { echo 'MERGE FAIL: claude settings lost the user SessionStart hook'; fail=1; }
grep -qF 'workbench agent costs ingest' "$dest/.claude/settings.json" || { echo 'MERGE FAIL: claude settings lost the managed hook'; fail=1; }
[ "$(grep -cF 'workbench agent costs ingest' "$dest/.claude/settings.json")" = 2 ] || { echo 'MERGE FAIL: claude settings kept a stale copy of the managed hook'; fail=1; }
grep -qF 'echo user-edit-pretool' "$dest/.claude/settings.json" || { echo 'MERGE FAIL: claude settings lost the user PreToolUse hook'; fail=1; }
grep -qF 'echo user-bash-pretool' "$dest/.claude/settings.json" || { echo 'MERGE FAIL: claude settings lost the user hook that shared a group with a copy of a managed one'; fail=1; }
guard_pre=$(grep -cF 'workbench agent guard pre' "$dest/.claude/settings.json" || true)
[ "$guard_pre" = 0 ] && { echo 'MERGE FAIL: claude settings lost the guard hook'; fail=1; }
[ "$guard_pre" -gt 1 ] && { echo 'MERGE FAIL: claude settings kept a stale copy of the guard hook'; fail=1; }
grep -qF '/old/workbench' "$dest/.claude/settings.json" && { echo 'MERGE FAIL: claude settings kept a copy of a managed hook from another folder'; fail=1; }
cp "$tmp/codex-valid" "$dest/.codex/config.toml"
cp "$tmp/codex-hooks-valid" "$dest/.codex/hooks.json"
cp "$tmp/claude-valid" "$dest/.claude/settings.json"

# Data-loss safeguard: the VS Code settings merge once rewrote the whole file
# and deleted every comment the owner had written. Render over a synthetic live
# file for each settings target this platform has, require every comment and
# user value to survive and the managed value to be set, and require a second
# render to be byte-identical.
echo "==> [$role/$mode] user settings survive the VS Code merge"
for relative in 'Library/Application Support/Code/User/settings.json' .config/Code/User/settings.json; do
    target="$dest/$relative"
    [ -f "$target" ] || continue
    cp "$target" "$tmp/vscode-valid"
    cat > "$target" <<'LIVE'
// user line comment
{
    /* user block comment */
    "workbench.colorTheme": "Monokai", // user comment after a managed key
    "user.setting": "mine",
    "[python]": {
        "editor.tabSize": 8, // user key inside a managed object
    },
    "editor.tokenColorCustomizations": {
        "[Dark 2026]": {
            "textMateRules": [
                // user rule comment
                { "name": "User rule", "scope": "comment", "settings": { "foreground": "#888888" } },
            ],
        },
    },
}
LIVE
    "${chez[@]}" cat "$target" > "$tmp/merge-1" || { echo "MERGE FAIL: $relative did not render"; fail=1; cp "$tmp/vscode-valid" "$target"; continue; }
    cp "$tmp/merge-1" "$target"
    "${chez[@]}" cat "$target" > "$tmp/merge-2" || { echo "MERGE FAIL: $relative second render failed"; fail=1; cp "$tmp/vscode-valid" "$target"; continue; }
    cmp -s "$tmp/merge-1" "$tmp/merge-2" || { echo "MERGE FAIL: $relative is not idempotent"; fail=1; }
    for kept in '// user line comment' '/* user block comment */' '// user comment after a managed key' \
        '"user.setting": "mine"' '"editor.tabSize": 8, // user key inside a managed object' \
        '// user rule comment' '"name": "User rule"' '"workbench.colorTheme": "Dark 2026"'; do
        grep -qF -- "$kept" "$target" || { echo "MERGE FAIL: $relative lost $kept"; fail=1; }
    done
    ! grep -qF 'Monokai' "$target" || { echo "MERGE FAIL: $relative kept a managed value the owner had changed"; fail=1; }
    cp "$tmp/vscode-valid" "$target"
done

echo "==> [$role/$mode] leak checks"
if grep -rIln -e '/home/sabossedgh' -e '/Users/sawmonabo' "$repo/home"; then
    echo "LEAK: hardcoded home directory in a source template"; fail=1
fi
if [ "$role" = personal ]; then
    if grep -rIl -e 'atlassian\.net' -e dispatch-atlassian -e gitlab -e coderabbit "$dest"; then
        echo "LEAK: work-only content rendered for machine_role=personal"; fail=1
    fi
    [ -e "$dest/.gitconfig-work" ] && { echo "LEAK: .gitconfig-work deployed on personal"; fail=1; }
fi
if [ "$role" != both ]; then
    [ -e "$dest/.gitconfig-personal" ] && { echo "LEAK: .gitconfig-personal deployed on single-role machine"; fail=1; }
fi
if ! grep -qi microsoft /proc/version 2>/dev/null; then
    [ -e "$dest/.local/bin/win-browser" ] && { echo "LEAK: win-browser deployed on non-WSL host"; fail=1; }
fi
if grep -rIil -e 'cursor' -e 'agent-brain' -e 'ab-claude' "$dest"; then
    echo "LEAK: Cursor or agent-brain content rendered"; fail=1
fi
if grep -rIn -E '"[a-z0-9-]+@[0-9.]+"' "$repo/home/.chezmoidata/packages.toml"; then
    echo "LEAK: versioned package name in packages.toml"; fail=1
fi

echo "==> [$role/$mode] codex and claude hooks are installed (codex's trusted)"
# Each session event runs the ingest hook, and config.toml records a
# trusted_hash under that hook's own key, which starts with the hooks.json
# path Codex sees: the home directory chezmoi rendered with, not $dest.
hooks_path="$("${chez[@]}" execute-template '{{ .chezmoi.homeDir }}')/.codex/hooks.json"
python3 - "$dest" "$hooks_path" "$role" "$tmp" <<'PY' || fail=1
import json, sys, tomllib
dest, path, role, tmp = sys.argv[1:]
codex = dest + "/.codex"
hooks = json.load(open(codex + "/hooks.json"))["hooks"]
config = tomllib.load(open(codex + "/config.toml", "rb"))
state = config.get("hooks", {}).get("state", {})
bad = 0
# The work roles' sample dispatch server renders with its command, arguments,
# env and approved tool.
if role != "personal":
    server = config.get("mcp_servers", {}).get("sample-server", {})
    want = {
        "command": tmp + "/wb bin's/workbench",
        "args": ["mcp-gate", "--folder", tmp + "/work", "--", "node", "index.js"],
    }
    if {key: server.get(key) for key in want} != want or server.get("env", {}).get("NODE_VERSION") != "default":
        print(f"DISPATCH FAIL: codex sample-server renders as {server!r}")
        bad = 1
    if server.get("tools", {}).get("sample_tool", {}).get("approval_mode") != "approve":
        print("DISPATCH FAIL: codex sample-server does not approve sample_tool")
        bad = 1
# The ingest hooks end in `|| true` like the guard hooks, so a workbench that
# is missing or does not know the command exits 0, which neither tool reports
# as a failed hook.
for event, label in (("SessionStart", "session_start"), ("SessionEnd", "session_end")):
    found = [
        (g, h) for g, group in enumerate(hooks.get(event, []))
        for h, hook in enumerate(group.get("hooks", []))
        if hook.get("type") == "command" and hook.get("command", "").endswith(" agent costs ingest || true")
    ]
    if not any(state.get(f"{path}:{label}:{g}:{h}", {}).get("trusted_hash") for g, h in found):
        print(f"HOOKS FAIL: codex {event} ingest hook or its trust missing")
        bad = 1
# The guard hooks run on Bash calls, end in `|| true` so a failing guard can
# never block one, and are trusted in the Codex config like the ingest hooks.
for event, label, verb in (("PreToolUse", "pre_tool_use", "pre"), ("PostToolUse", "post_tool_use", "post")):
    found = [
        (g, h) for g, group in enumerate(hooks.get(event, [])) if group.get("matcher") == "Bash"
        for h, hook in enumerate(group.get("hooks", []))
        if hook.get("type") == "command" and hook.get("command", "").endswith(f" agent guard {verb} || true")
    ]
    if not any(state.get(f"{path}:{label}:{g}:{h}", {}).get("trusted_hash") for g, h in found):
        print(f"HOOKS FAIL: codex {event} guard hook or its trust missing")
        bad = 1
# The guard's SessionStart hook names its agent and ends in `|| true`, so it
# can never fail the session it starts in; Codex trusts it like the others.
found = [
    (g, h) for g, group in enumerate(hooks.get("SessionStart", []))
    for h, hook in enumerate(group.get("hooks", []))
    if hook.get("type") == "command" and hook.get("command", "").endswith(" agent guard session codex || true")
]
if not any(state.get(f"{path}:session_start:{g}:{h}", {}).get("trusted_hash") for g, h in found):
    print("HOOKS FAIL: codex SessionStart guard hook or its trust missing")
    bad = 1
claude = json.load(open(dest + "/.claude/settings.json"))["hooks"]
if not any(
    hook.get("type") == "command" and hook.get("command", "").endswith(" agent guard session claude || true")
    for group in claude.get("SessionStart", []) for hook in group.get("hooks", [])
):
    print("HOOKS FAIL: claude SessionStart guard hook missing")
    bad = 1
for event in ("SessionStart", "SessionEnd"):
    if not any(
        hook.get("type") == "command" and hook.get("command", "").endswith(" agent costs ingest || true")
        for group in claude.get(event, []) for hook in group.get("hooks", [])
    ):
        print(f"HOOKS FAIL: claude {event} ingest hook missing")
        bad = 1
# Claude Code's post hooks also run on Monitor calls, whose commands the pre
# hook on Bash notes too.
for event, verb, matcher in (("PreToolUse", "pre", "Bash"), ("PostToolUse", "post", "Bash|Monitor"),
                             ("PostToolUseFailure", "post", "Bash|Monitor")):
    if not any(
        group.get("matcher") == matcher and any(
            hook.get("type") == "command" and hook.get("command", "").endswith(f" agent guard {verb} || true")
            for hook in group.get("hooks", []))
        for group in claude.get(event, [])
    ):
        print(f"HOOKS FAIL: claude {event} guard hook missing")
        bad = 1
sys.exit(bad)
PY

# The hooks run the installed workbench in the apply's bin folder, which the
# apply passes as the workbench_bin answer. Render with one whose path has a
# space and a quote over the files just applied: every hook must run it
# quoted, none may keep the default copy, and Codex must trust each hook by
# the hash of its new command.
echo "==> [$role/$mode] hooks follow a bin folder with a space"
bin_config="$tmp/bin-chezmoi.toml"
awk -v bin="$tmp/wb bin's/workbench" '{ print } /^\[data\]$/ { print "    workbench_bin = \"" bin "\"" }' "$config" > "$bin_config"
grep -qF "wb bin's/workbench" "$bin_config" || { echo "BIN FAIL: could not set workbench_bin in $bin_config"; exit 1; }
bin_chez=("${chez[@]}")
bin_chez[2]=$bin_config
for relative in .claude/settings.json .codex/hooks.json .codex/config.toml; do
    "${bin_chez[@]}" cat "$dest/$relative" > "$tmp/bin-$(basename "$relative")" ||
        { echo "BIN FAIL: $relative did not render"; fail=1; }
done
python3 - "$tmp" "$hooks_path" "'$tmp/wb bin'\"'\"'s/workbench' " <<'PY' || fail=1
import hashlib, json, re, sys, tomllib
tmp, path, prefix = sys.argv[1:]
claude = json.load(open(tmp + "/bin-settings.json"))["hooks"]
codex = json.load(open(tmp + "/bin-hooks.json"))["hooks"]
state = tomllib.load(open(tmp + "/bin-config.toml", "rb"))["hooks"]["state"]
events = {"SessionStart": "session_start", "SessionEnd": "session_end",
          "PreToolUse": "pre_tool_use", "PostToolUse": "post_tool_use"}
bad = 0
for name, hooks in (("claude", claude), ("codex", codex)):
    commands = [h["command"] for groups in hooks.values() for g in groups for h in g["hooks"]
                if re.search(r"workbench'? agent (costs|guard)( |$)", h["command"])]
    for command in commands:
        if not command.startswith(prefix) or ".local/bin/workbench" in command:
            print(f"BIN FAIL: {name} hook runs {command!r}")
            bad = 1
    if len(commands) != (6 if name == "claude" else 5):
        print(f"BIN FAIL: {name} has {len(commands)} workbench hooks")
        bad = 1
# Codex's trust hash (discovery.rs hook_hash, as modify_private_config.toml.tmpl
# writes it) for the hooks.json just rendered.
for event, groups in codex.items():
    if event not in events:
        continue
    for g, group in enumerate(groups):
        for h, hook in enumerate(group["hooks"]):
            timeout = min(max(hook["timeout"], 1), 3) if event == "SessionEnd" else max(hook["timeout"], 1)
            identity = {"event_name": events[event], "hooks": [
                {"type": "command", "command": hook["command"], "timeout": timeout, "async": False}]}
            if "matcher" in group:
                identity["matcher"] = group["matcher"]
            text = json.dumps(identity, sort_keys=True, separators=(",", ":"), ensure_ascii=False)
            want = "sha256:" + hashlib.sha256(text.encode()).hexdigest()
            if state.get(f"{path}:{events[event]}:{g}:{h}", {}).get("trusted_hash") != want:
                print(f"BIN FAIL: codex {event} hook {g}:{h} is not trusted by its hash")
                bad = 1
sys.exit(bad)
PY

echo "==> [$role/$mode] worktree instructions and the global git ignore"
grep -qF 'Always create git worktrees in the project' "$dest/.claude/CLAUDE.md" || { echo 'WORKTREE FAIL: CLAUDE.md lacks the worktree instruction'; fail=1; }
grep -qF 'Always create git worktrees in the project' "$dest/.codex/AGENTS.md" || { echo 'WORKTREE FAIL: AGENTS.md lacks the worktree instruction'; fail=1; }
for entry in .DS_Store __pycache__/ /tmp/ .agents/tmp/ .worktrees/ .claude/worktrees/ .claude/tmp/ .tickets/ .claude/settings.local.json CLAUDE.local.md; do
    grep -qxF -- "$entry" "$dest/.config/git/ignore" || { echo "IGNORE FAIL: the global git ignore lacks $entry"; fail=1; }
done

echo "==> [$role/$mode] claude code status line"
python3 -m py_compile "$dest/.claude/scripts/statusline.py" || { echo "STATUSLINE FAIL: statusline.py does not compile"; fail=1; }
grep -q 'python3 ~/.claude/scripts/statusline.py' "$dest/.claude/settings.json" || { echo "STATUSLINE FAIL: settings.json does not point at statusline.py"; fail=1; }
grep -q 'statusline-command' "$dest/.claude/settings.json" && { echo "STATUSLINE FAIL: settings.json still references statusline-command.sh"; fail=1; }

if [ "$fail" -ne 0 ]; then echo "FAILED [$role/$mode]"; exit 1; fi
echo "OK [$role/$mode]"
