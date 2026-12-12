## Read the panel

Rows that need you come first, then working, idle and ended.

| Status | Meaning |
|---|---|
| needs you | Claude sent a notification or asked for a permission decision |
| working | a prompt was submitted or a tool is running |
| idle | the session has started, or Claude finished responding |
| ended | the session is over; the row goes after 30 seconds |

The time beside the status is how long ago the host last reported anything for that session. The
panel redraws every five seconds. Hovering over a row shows its tmux session.

A row reading `working? · no update for 12m`, with a hollow dot, has been silent for longer than
`--stale-after` (10 minutes). Claude may have been killed or the machine may have gone to sleep.
Rows are not marked this way when the host checks the Claude process itself, which needs v0.5.0 or
later there.

## Watch several hosts

Repeat `--host`, or list the hosts in `~/.config/iterm2-claude-bridge/hosts`
(under `$XDG_CONFIG_HOME` if you set it), one per line:

```text include=cmd/iterm2-claude-bridge/testdata/hosts
```

Then run `watch` with no `--host`. Any `--host` you do pass is added to the list. `--hosts-file`
reads a different file.

`--remote-command` applies to every host. If the binary lives in different places, put it on each
host's non-interactive `PATH`, or link it from one common location.

When a host cannot be reached, its rows are removed and the others carry on. `watch` retries it,
waiting longer each time, up to two minutes.

## Use a jump host, another user or port

Put it in `~/.ssh/config`; both the status stream and the tabs use it. For an option the file cannot
express, pass it to `ssh` one argument at a time:

```sh
iterm2-claude-bridge watch --host build-box --ssh-arg -J --ssh-arg bastion
```

`--ssh-arg` applies to every host.

New tabs start `ssh` from an interactive login shell, so an `SSH_AUTH_SOCK` exported in `~/.zshrc`
is set. The status stream uses the environment of the shell you started `watch` in.

## Nothing is recorded on the host

Run `iterm2-claude-bridge list` there. If it is empty:

1. Restart Claude Code, so that it reads the new hooks.
2. Check the `command` in `~/.claude/settings.json`. A bare `iterm2-claude-bridge` fails when
   Claude Code's `PATH` does not include it.
3. If you installed with `--state-dir`, pass the same `--state-dir` to `list`.

If the first run wrote the bare name, run `install-hooks --write` again with `--command` and the
full path. After 0.6.2 that swaps the program in each hook and keeps the rest, and a re-run with
`--state-dir` adds it to the existing hook, or replaces the directory it names. In 0.6.2 and earlier a re-run added a second set of
entries and left the bare one failing, or, for `--state-dir`, changed nothing
(`0 hook event(s) added`). Delete the `iterm2-claude-bridge hook` entries from `settings.json` first
on those versions.

## A host's rows never appear

Read the output of `watch`. What `ssh` or the remote program prints is logged as
`remote reported a problem`.

- `command not found`: set `--remote-command` to the full path, as in
  [Get started](/getting-started/#4-watch).
- Authentication or host key errors: `ssh -o BatchMode=yes build-box true` has to succeed from the
  same shell.
- Nothing logged and no rows: run `list` on the host.

## Upgrade

Run the `go install` command again on the Mac and on each host, then restart `watch`. A host whose
copy is older than v0.5.0 is named in a notice at the top of the panel.

## Uninstall

There is no uninstall command. On each host, remove the entries whose command ends in
`iterm2-claude-bridge hook` from `~/.claude/settings.json`, then delete `~/.iterm2-claude-bridge`
and the binary. On the Mac, stop `watch` and delete the binary and
`~/.config/iterm2-claude-bridge`.
