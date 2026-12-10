## Not tested against the real thing

The tests use a real tmux, the built binary, a real shell and a real HTTP server. iTerm2 and SSH
are fakes.

- No automated test has talked to iTerm2 or connected to an SSH server.
- One user ran early releases against a real iTerm2. The panel took clicks and a tab opened and ran
  `ssh`. The later fixes for what they hit (a new window in place of a tab, a missing
  `SSH_AUTH_SOCK`, a failing tmux command) have no report confirming them.
- Reconnecting after an iTerm2 restart, and `tmux` attach over `ssh -t`, have not been reported
  working.
- No minimum iTerm2 version is known.
- tmux 2.4 is the assumed minimum; nothing has been run against a version that old.

[UPSTREAM.md](https://github.com/taumatix/iterm2-claude-bridge/blob/main/UPSTREAM.md) records each
of these in detail.

## Known gaps in v0.6.1

- **Reconnect delay does not reset.** The wait before reconnecting to a host doubles from 1 second
  to 2 minutes, and a successful connection does not bring it back down. After several drops, a
  host can take 2 minutes to return. Restarting `watch` resets it.
- **Ended sessions are replayed.** The log keeps one line for every session it has seen, so each
  time a stream connects, old ended sessions show for 30 seconds.
- **Hand-opened tabs are not found.** A click opens a second tab attached to the same tmux session.
- **Sessions outside tmux** are listed but cannot be opened.
- **Two panels.** Local sessions stay in iTerm2's Session Status, remote ones are in Remote Claude.
- **No diff or code review panes** like the ones in iTerm2's local integration.
- **No per-host settings.** `--remote-command`, `--ssh-arg` and `--profile` apply to all hosts.
- **No prebuilt binaries.** Install with `go install`.

The [roadmap](https://github.com/taumatix/iterm2-claude-bridge/blob/main/ROADMAP.md) says which of
these are planned.

## Versions

The project follows [semantic versioning](https://semver.org/) and is below 1.0, so a minor release
may change behaviour or the Go packages. Read the
[changelog](https://github.com/taumatix/iterm2-claude-bridge/blob/main/CHANGELOG.md) before
upgrading.

The Mac and the hosts do not have to run the same version. Fields in the stream are only added, and
unknown ones are ignored.

## What it is built against

v0.6.1 uses [iterm2-go](https://github.com/taumatix/iterm2-go) v0.6.0. It depends on Claude Code's
hook event names, iTerm2's profile keys, tmux and OpenSSH. A renamed hook event would not raise an
error: sessions would stop changing state. The checked versions and dates are in
[UPSTREAM.md](https://github.com/taumatix/iterm2-claude-bridge/blob/main/UPSTREAM.md).

## Licence

[GPL-2.0-or-later](https://github.com/taumatix/iterm2-claude-bridge/blob/main/LICENSE). It links
iterm2-go, which includes iTerm2's GPL-licensed protocol definition. The reasoning is in
[NOTICE](https://github.com/taumatix/iterm2-claude-bridge/blob/main/NOTICE).
