## What you need

On your Mac:

- iTerm2.
- `ssh` access to each remote host with a key, so that `ssh -o BatchMode=yes build-box true`
  succeeds without asking for anything. `watch` cannot type a password or accept a new host key.
- Go 1.27.1 or newer. An older `go` command fetches it unless `GOTOOLCHAIN` forbids that.

On each remote host (Linux or macOS):

- Claude Code, run inside tmux.
- Go 1.27.1 or newer.
- `ps`, used to notice a Claude process that has exited.

## 1. Install on the remote host

```sh
go install github.com/taumatix/iterm2-claude-bridge/cmd/iterm2-claude-bridge@latest
```

`go install` puts the binary in `$(go env GOPATH)/bin`, usually `~/go/bin`. Claude Code and `ssh`
may not have that directory on their `PATH`, so these steps use the full path.

Preview the change to `~/.claude/settings.json`. This prints the merged file and writes nothing:

```sh
BRIDGE="$(go env GOPATH)/bin/iterm2-claude-bridge"
"$BRIDGE" install-hooks --command "$BRIDGE"
```

Then write it:

```sh
"$BRIDGE" install-hooks --command "$BRIDGE" --write
```

```
Wrote /home/you/.claude/settings.json (9 hook event(s) added or updated).
Start Claude Code there, then run "iterm2-claude-bridge list" to check it is recording.
```

Your other settings and hooks are kept. If the file existed, the old one is now
`settings.json.bak`. Copy that backup elsewhere if you want to keep it, because the next `--write`
overwrites it.

## 2. Check the host is recording

Start a new Claude Code session inside tmux, send it a prompt, then run:

```sh
"$(go env GOPATH)/bin/iterm2-claude-bridge" list
```

```
working   b81d04f6                      work                  /srv/api
```

The columns are status, Claude session id (real ones are longer), tmux session and working
directory. If it says `No sessions recorded`, see
[Nothing is recorded](/guides/#nothing-is-recorded-on-the-host).

## 3. Set up the Mac

Install the same way:

```sh
go install github.com/taumatix/iterm2-claude-bridge/cmd/iterm2-claude-bridge@latest
```

In iTerm2, turn on **Settings > General > Magic > Enable Python API**.

Check that the Mac can run the remote half, using the host name from your `~/.ssh/config`:

```sh
ssh -o BatchMode=yes build-box '$HOME/go/bin/iterm2-claude-bridge --version'
```

```
iterm2-claude-bridge version v0.6.2
```

## 4. Watch

```sh
"$(go env GOPATH)/bin/iterm2-claude-bridge" watch --host build-box \
  --remote-command '$HOME/go/bin/iterm2-claude-bridge stream'
```

Keep the single quotes: `$HOME` has to be expanded on the remote host. If the binary is already on
the `PATH` of a non-interactive SSH session there, leave out `--remote-command`.

The first run asks for permission in iTerm2, and macOS may ask whether the program may control
iTerm2. The **Remote Claude** panel then appears in the toolbelt. If you cannot see it, open
**View > Toolbelt**.

`watch` runs in the foreground and the panel lasts as long as it does. Press Ctrl-C to stop it.

Click your session's row. A tab opens in the current window, running `ssh` and attaching to the tmux
session. Next: [read the panel](/guides/#read-the-panel) and
[list your hosts in a file](/guides/#watch-several-hosts).
