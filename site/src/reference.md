## Commands

| Command | Runs on | What it does |
|---|---|---|
| `install-hooks` | remote host | prints, or with `--write` saves, the Claude Code hooks |
| `hook` | remote host, run by Claude Code | records one status change from standard input; always exits 0 |
| `list` | remote host | prints the latest status of every recorded session |
| `stream` | remote host, run over SSH | writes current state, then changes, as JSON lines |
| `watch` | Mac | follows each host and serves the iTerm2 panel |

`--version` prints the version and `--help` works on every command.

## watch

| Flag | Default | Meaning |
|---|---|---|
| `--host` | none | a host as named in your SSH config; repeatable |
| `--hosts-file` | `~/.config/iterm2-claude-bridge/hosts` | hosts, one per line, `#` for comments |
| `--remote-command` | `iterm2-claude-bridge stream` | how to start the remote half; the remote shell parses it |
| `--ssh` | `ssh` | the SSH program |
| `--ssh-arg` | none | an extra argument before the destination; repeatable |
| `--profile` | iTerm2's default | profile for new tabs; their command settings are overridden |
| `--forget-ended-after` | `30s` | how long an ended session stays listed |
| `--stale-after` | `10m0s` | silence before a working row is marked stale; `0` disables |
| `--verbose` | off | debug logging |

With no `--hosts-file`, a missing default file is ignored. A file named with the flag must exist.
`$XDG_CONFIG_HOME` replaces `~/.config` when set.

## install-hooks

| Flag | Default | Meaning |
|---|---|---|
| `--write` | off | modify the settings file instead of printing it |
| `--command` | `iterm2-claude-bridge` | how Claude Code should run the program |
| `--settings` | `~/.claude/settings.json` | the file to change |
| `--state-dir` | `~/.iterm2-claude-bridge` | event log directory, added to the hook command |

Each hook has a 5 second timeout. An event that already has this program's hook, under any path,
does not get a second one. After 0.6.2 the program in that hook is replaced by `--command` and a
`--state-dir` it lacks is added; its timeout and other flags stay. A hook that runs the program inside another command (a wrapper script, `env X=1 iterm2-claude-bridge hook`) is left as written and named in the output, because `--command` and `--state-dir` cannot be applied to it. The file is rewritten with its keys sorted and mode `0600`. If it is a symbolic
link, `--write` changes the file the link points to and leaves the link. Invalid JSON is refused and left untouched.
`settings.json.bak` holds the file as it was before the first `--write`; later ones leave it alone.

## stream, hook and list

| Flag | Command | Default | Meaning |
|---|---|---|---|
| `--state-dir` | all three | `~/.iterm2-claude-bridge` | where `events.jsonl` is |
| `--verbose` | `hook` | off | say what was recorded |
| `--poll` | `stream` | `1s` | how often to read new events |
| `--heartbeat` | `stream` | `1m0s` | blank line after this much silence; `0` disables |
| `--check-processes` | `stream` | `10s` | how often to look for an exited Claude; `0` disables |

If you set `--state-dir` when installing hooks, give `watch` the matching remote command, for
example `--remote-command 'iterm2-claude-bridge stream --state-dir /var/tmp/bridge'`.

## Hook events

| Claude Code event | Status |
|---|---|
| `SessionStart`, `Stop`, `StopFailure` | idle |
| `UserPromptSubmit`, `PreToolUse`, `PostToolUse` | working |
| `Notification`, `PermissionRequest` | needs you (`waiting` in `list` and the stream) |
| `SessionEnd` | ended (`gone`) |

Every `Notification` counts, whatever it is about. Other events are ignored.

## Stream format

```
{"hello":{"protocol":2,"version":"v0.6.2","check_processes":true}}
{"session_id":"b81d04f6","status":"working","at":"2026-12-10T18:57:14.903635Z","tmux":{"session":"work","window":"@0","pane":"%0","binary":"/opt/homebrew/bin/tmux"},"cwd":"/srv/api","hook_event":"UserPromptSubmit","process":{"pid":10921,"started":"Thu Dec 10 19:57:14 2026"}}
```

## Messages

| Message | Cause and fix |
|---|---|
| `no hosts to watch` | no `--host` and no hosts in the file |
| `one host per line; per-host settings are not supported yet` | a hosts-file line has text after the name |
| `connecting to iTerm2 (is the Python API enabled…)` | enable the API in iTerm2's settings |
| `still cannot reach iTerm2` | after five failed reconnects: check the API setting and System Settings > Privacy & Security > Automation |
| `host stream ended, will retry` | the SSH connection or remote command failed; see the lines above it |
| `iTerm2 is not connected` (panel) | iTerm2 is restarting; click again shortly |
| `not running under tmux` (panel) | nothing to attach to; also shown when you click an ended row |
| `that session is no longer being reported` (panel) | it went away between the redraw and the click |
| `refusing to open a tab: the command contains \(` (panel) | rename the tmux session; iTerm2 would evaluate `\(` as an expression |
| `command not found: tmux` (new tab) | the host did not report where tmux is; upgrade the program there and let the session report again |
