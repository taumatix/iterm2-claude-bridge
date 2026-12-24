# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.6.3] - 2026-12-24

Built with iterm2-go v0.11.0, coder/websocket v1.8.16 and golang.org/x/net v0.65.0.

### Fixed

- **`install-hooks` names the hooks it could not update.** A hook that runs the program inside another command, such as a wrapper script, is left as written, and `--command` and `--state-dir` cannot reach it. The run reported success and said nothing about it. It now prints each such command and says it was left as it is.
- **`install-hooks --write` keeps your original `settings.json.bak` and a symlinked settings file.** Every
  `--write` replaced the backup with the file as the previous write left it, so after two runs the
  original was gone, and a `settings.json` that was a link into a dotfiles repository became a regular
  file there. The backup is now written once, a run that changes nothing writes nothing, and a link is
  written through. A backup made by an earlier version is still the one that was last written.
- **Running `install-hooks --write` again fixes the hook instead of doubling it.** With the bare
  name written first, a second run with `--command /full/path` left both entries and the bare one kept
  failing. It now swaps the program in the existing hook and keeps its timeout and flags. Adding
  `--state-dir` on a re-run adds it to the hook; before, nothing changed. The message says
  "added or updated".
- **`install-hooks --write --state-dir /b` moves a hook that was installed with `--state-dir /a`.** The
  hook kept writing to `/a` while `list --state-dir /b` read the other, so the host showed no sessions.
  The directory in the hook is replaced; its other flags and its timeout stay. A re-run with no
  `--state-dir` still leaves the hook's alone.

## [0.6.2] - 2026-12-11

### Fixed

- **A host comes back quickly again after a dropped connection.** The wait before reconnecting
  doubled with every drop for the life of `watch`, so after a few a host could take two minutes to
  reappear. A connection that stayed up for 30 seconds now starts the wait over at one second.

### Changed

- Built with iterm2-go v0.10.0 (iTerm2 protocol 1.24).

## [0.6.1] - 2026-10-05

### Fixed

- **A reconnect to iTerm2 that keeps failing now says so.** When iTerm2 never comes back (the
  Python API was switched off, or macOS denies the Automation permission a reconnect needs),
  `watch` kept retrying and logged only at debug level, while the panel was gone from the
  toolbelt. After five failed attempts, about half a minute, it now warns once and names both
  likely causes.

## [0.6.0] - 2026-10-05

### Added

- **A hosts file.** `watch` reads the hosts to follow from
  `~/.config/iterm2-claude-bridge/hosts` (or `$XDG_CONFIG_HOME/…`, or `--hosts-file`), one per
  line with `#` comments, so watching many machines no longer means a `--host` per machine.
  `--host` adds to the file. A missing default file is fine; a missing `--hosts-file` is an error.
  A line with anything after the host name is refused, keeping that syntax free for per-host
  settings.

### Changed

- `--host` is no longer required by the command line parser. `watch` with no hosts from either
  place still refuses, now naming the file it looked in.

## [0.5.2] - 2026-10-05

### Fixed

- **A session resumed with `claude --resume` could be shown as ended.** The resumed Claude keeps
  the session id under a new process. If the remote stream found the old process dead just as
  the new one's first hook was written, it reported the session ended, and the row disappeared
  until the next hook. The stream now checks the log for anything newer before reporting an
  exit.

## [0.5.1] - 2026-10-05

### Fixed

- **A long turn without a tool call is no longer marked stale where it cannot be dead.** The
  ten-minute marking exists for a Claude that died without telling anyone. A host that checks its
  sessions' Claude processes already reports such a session ended. So a quiet *working* row there
  is a live turn (a long think, a slow API), and marking it stale was a false alarm. Rows from a
  host that does not check, or a session with no recorded process, are marked as before.

## [0.5.0] - 2026-10-04

### Added

- **The panel names a host running an older build.** The remote half is upgraded by whoever runs
  that host, and an old one gave quietly reduced function with nothing saying which half was
  stale. `stream` now opens with a hello line giving its protocol level, version, and whether it
  checks processes. A host whose stream has none, or an older level, gets a notice in the panel
  until it is upgraded. An older watcher reading a new stream logs the hello once per connection
  as an unreadable line and carries on.
- `session.Hello`, `session.Protocol`, `session.DecodeHello`, `Registry.SetRemote`,
  `Registry.Remotes` and `reporter.Stream.Hello`.

### Fixed

- **`--version` printed `dev` for a binary installed with `go install …@vX`.** It now reads the
  module version Go records in the binary when no version was set at link time.

## [0.4.0] - 2026-10-04

### Added

- **A session whose Claude exits without a SessionEnd hook is reported ended.** A killed or
  crashed Claude left its row at its last status for ever, so a "needs you" row could be a dead
  process. The hook now records the Claude process it ran for: its nearest ancestor that is not
  a shell, as a pid plus start time, since pids are reused. `stream` checks those every ten
  seconds (`--check-processes`, `0` turns it off) and records the session as ended once the
  process is gone. That is the same as a SessionEnd hook, so every watcher, a later replay and
  `list` all agree. Both halves need this version; an older remote simply records no process.
- `session.Event.Process` and `session.Process` on the wire (additive), and
  `reporter.ClaudeProcess`, `reporter.ProcessAlive`, `reporter.ProcessExited`,
  `reporter.DefaultCheckProcesses`, `Hook.Process`, `Stream.CheckProcesses` and `Stream.Alive`.

## [0.3.0] - 2026-10-04

### Added

- **A working session that stops reporting is marked stale.** Status is only as good as the last
  hook that fired, so a session whose Claude was killed, or whose machine slept, said "working"
  for ever. A working session reports on every tool call; once one has said nothing for ten
  minutes its row reads `working? · no update for …`, with a hollow dot. Waiting and idle
  sessions are never marked, since resting is what they do. `watch --stale-after` changes the
  threshold, and `0` turns it off.
- `bridge.DefaultStaleAfter` and `(*bridge.Panel).SetStaleAfter`.

## [0.2.0] - 2026-10-04

### Fixed

- **`watch` survives iTerm2 restarting.** It kept its first connection for life, so when iTerm2
  quit or updated, the toolbelt panel died with it and every click failed until you restarted the
  bridge, with nothing saying that was what you needed to do. It now notices the connection end,
  reconnects when iTerm2 is back (waiting 1s, doubling to 30s between attempts), and registers
  the panel again. A click made while iTerm2 is away says so. Built on iterm2-go v0.2.0, whose
  second `Connect` in a process asks iTerm2 for a fresh cookie instead of presenting the spent one.

### Added

- `bridge.Link`, a `Terminal` that holds the current iTerm2 connection and replaces it when it
  ends, and `bridge.ErrITermUnavailable`, what its calls return in between.

### Known limitation

Tested against a stand-in iTerm2 over a real unix socket that is dropped and restarted, not yet
against a real iTerm2 restarting. That run is part of ROADMAP entry 1.

## [0.1.3] - 2026-09-26

### Security

- **A tmux session name from a remote host could run commands on the Mac.** The command string
  handed to iTerm2 was assembled by joining arguments with spaces, and iTerm2 parses that string
  with a shell before `ssh` is executed — with `-componentsInShellCommand`, or, since 0.1.2, by
  handing it to the login shell as `-i -c`. The remote half of the command was quoted for the
  *remote* shell, and that quoting is exactly what the local parse consumed. A session named
  `$(…)` was therefore expanded on the Mac, before ssh ran. Present since 0.1.0.

  Both layers are now quoted, and a test drives the command through two real shells — the local
  one and, behind a stub ssh that joins its arguments the way ssh(1) documents, the remote one —
  asserting tmux receives the name as one argument and that a `$(touch …)` in it creates no file.

  The single-shell test that has guarded this since 0.1.0 passed throughout, because it started
  from the remote half and never saw the first parse.

### Fixed

- **`command not found: attach-session`.** Same cause: the quotes around tmux's `;` separator were
  eaten by that first parse, so ssh received `;` as an argument of its own and appended it to the
  remote command "separated by spaces" (ssh(1)). The remote shell then read it as a command
  separator, ran `tmux select-window …`, and looked for a program called `attach-session`.

- **`command not found: tmux`.** ssh runs the remote command in a non-interactive session, whose
  PATH commonly has no `/opt/homebrew/bin` or `/usr/local/bin`. The reporter runs inside the tmux
  pane, where tmux is on the PATH by definition, so it now resolves the absolute path and sends it
  in the event; the Mac invokes that rather than the bare name. It is also the safer attach, since
  tmux refuses a client whose protocol version differs from its server's.

  **This half needs the remote side upgraded too.** A remote still on 0.1.2 sends no path and the
  Mac falls back to the bare name, exactly as before.

### Added

- `TmuxTarget.Binary` on the wire (`binary`), the absolute path of the tmux that owns the pane.
  Optional and ignored by older builds, per the forward-compatibility rules on `Event`.
- `SSHOptions.TabCommand`, which renders the attach command as the single string iTerm2 is given,
  quoted for the shell that parses it. `AttachCommand` is unchanged.

## [0.1.2] - 2026-09-26

### Fixed

- **A click opened a new window instead of a tab.** `CreateTab` creates a window when it is given
  no window id, and it was given none. The tab now goes in the window the user is looking at,
  which `FocusRequest` reports as the key terminal window — the toolbelt that was clicked belongs
  to it. A window that is current but not key is the fallback, for a click that arrives while a
  non-terminal window has focus; if iTerm2 cannot say, the tab still opens, in a new window, and
  the reason is logged.

- **`ssh` ran without the environment the user's dotfiles build**, so a `SSH_AUTH_SOCK` set in
  `~/.zshrc` — the agent holding their keys — was missing and key authentication could fail.
  iTerm2 exec's a custom command directly unless the profile says otherwise. New tabs now set
  `"Run Command In Login Shell"` (iTerm2's `KEY_RUN_COMMAND_IN_LOGIN_SHELL`, default off), which
  makes iTerm2 wrap the command in `/usr/bin/login … --launch_shell - -i -c`, running the login
  shell interactively so the rc files are sourced first.

### Security

- **A tmux session name could run an iTerm2 expression.** A profile's `Command` is an interpolated
  string: iTerm2 evaluates it with `iTermExpressionEvaluator`, side effects allowed, *before*
  splitting it into arguments. Shell quoting happens a layer later and does not help. A remote
  host could therefore name a tmux session `work\(…)` and have the expression evaluated on the
  Mac. Present since 0.1.0 and found while reading iTerm2's source for the two fixes above.

  A command containing `\(` is now refused, with the reason shown in the panel. That is the
  expression opener and the only one, per iTerm2's `iTermSwiftyStringParser.m`. Refusing rather
  than escaping, because escaping correctly means knowing how iTerm2's expression layer and its
  shell tokenizer compose, and nothing here can run either — see `ROADMAP.md`.

## [0.1.1] - 2026-09-26

### Fixed

- **Clicking a row never opened anything.** Every click answered "that session is no longer being
  reported", whatever the session was doing and whether or not it was under tmux — so v0.1.0's
  central feature did not work at all. A session key joined its host and Claude session id with a
  NUL byte, and `html/template` replaces NUL with U+FFFD when it renders the key into the row's
  `data-key` attribute (the HTML5 tokenizer would replace it anyway). The key posted back was
  therefore never the key the registry held. Keys now percent-encode each half and join them with
  `/`.

  The suite missed it because every test posted a key taken straight from the registry. There is
  now one that reads the key back out of the rendered page with an HTML5 parser before posting it,
  which is the trip a browser actually makes.

- Tab tags had the same ambiguity one layer up: host `a` with tmux session `b/c` and host `a/b`
  with tmux session `c` both tagged a tab `a/b/c`, so a click could reveal the wrong one. Tags use
  the same encoding now. Ordinary names are unchanged, so a tab tagged by v0.1.0 is still found.

### Changed

- `session.Key`, `Session.Key()` and `Event.Key()` return the new encoding. The key is an in-memory
  identifier — it is never written to the event log or sent over the wire — so nothing on disk or
  in flight changes, and the two halves it is built from are untouched.

## [0.1.0] - 2026-09-26

First release. Shows Claude Code sessions running on remote hosts in iTerm2's toolbelt, and opens
a tab that SSHes in and attaches to their tmux session.

### Added

- `install-hooks`, which merges the reporting hooks into `~/.claude/settings.json`. It prints what
  it would change and does nothing until `--write`, backs the file up first, keeps every setting
  it does not understand, and is safe to run twice.
- `hook`, run by Claude Code, recording one status change with the tmux session, window and pane
  it fired in. It always exits 0: a hook runs on the critical path of every tool call, and failing
  it would stop Claude working.
- `stream`, which replays the current state of every session and then follows the log, as
  newline-delimited JSON. This is what the Mac runs over SSH.
- `list`, printing what a host has recorded, for checking the remote side without iTerm2.
- `watch`, which streams each host over `ssh`, keeps a registry, registers a web-view tool in
  iTerm2's toolbelt, and opens or activates a tab on click. Reconnects with capped exponential
  backoff; one unreachable host does not affect the others.
- Three states matching iTerm2's own integration — working, waiting, idle — plus a row for a
  session that has ended, which disappears after a grace period.
- New tabs are tagged with an iTerm2 session variable, so clicking a row twice brings the existing
  tab forward. Read back from iTerm2 rather than remembered, so it survives a restart.
- A compacted event log: replaying it yields current state, and it is rewritten with one event per
  session once it passes 256 KiB.

### Security

- The panel listens on loopback only and requires a random token that iTerm2 receives in the
  tool's URL. Loopback alone is not enough — any web page the user visits can POST to
  `127.0.0.1`.
- Working directories and tmux session names come from another machine, so the panel escapes them
  as HTML and the SSH command shell-quotes them. The quoting is tested by running the built
  command through a real `/bin/sh` with a stub `tmux` that reports what it received.
- Shell quoting works from an allowlist of bytes that need no quoting, rather than a list of
  metacharacters to escape. With a denylist, a byte nobody enumerated is passed through bare and a
  remote-supplied name becomes shell syntax; with an allowlist the same oversight only adds
  redundant quotes. Every byte from 1 to 255 is checked through a real shell.
- The hook command written into `settings.json` is quoted too. Claude Code runs it as a shell line,
  so an unquoted `/Users/First Last/...` — an ordinary macOS home directory — ran a different
  program and the host silently never reported.
- The event log is `0600` inside a `0700` directory.

### Fixed before release

Two bugs that a green local suite hid and CI found, each on one platform only. Both were real, not
flaky tests: the suite passed on the machine that wrote it because of how that machine happened to
schedule, and which test failed was a property of the scheduler rather than of the bug.

- **A status change arriving while a watcher connected was dropped.** `stream` read the log to build
  its replay and then took the file size to decide where to follow from, so a hook firing between
  those two steps was past the replay and behind the offset — reported by neither, with nothing
  recording that anything was missed. `Store.Snapshot` now returns the state and the offset it read
  up to from one read, so following starts exactly where the replay stopped: no gap, and no
  double-reporting either. Found as a macOS CI failure in the corrupt-line test, which had nothing
  to do with corrupt lines.
- **`ssh`'s error output could be discarded exactly when there was some.** `cmd.Wait` closes the pipe
  from `StderrPipe` as soon as the process exits, which raced the goroutine draining it. An
  unreachable host prints `no route to host` and exits immediately — the one case the draining
  exists for — so the diagnostic was lost and the host looked quiet rather than unreachable. Waiting
  for the drain before `Wait` is what fixes it. Found as a Linux CI failure.

### Known limitations

- **Nothing here has talked to a real iTerm2 or a real SSH server.** The logic is covered end to
  end, including the hook recording from inside a real tmux pane, but those two edges are driven
  by fakes: the machine this was built on has iTerm2's API switched off and no key authorised for
  its own `sshd`. `UPSTREAM.md` lists what one real run would settle and `ROADMAP.md` tracks it
  under *What two real runs have not reached yet*.
- Remote sessions appear in a second toolbelt panel beside iTerm2's own rather than in one
  combined list, because iTerm2 documents no way for a third party to contribute rows
  (`ROADMAP.md`, *Two panels is the wrong answer if iTerm2 will take rows*).
- A session's status is only as fresh as the last hook that fired. If Claude is killed or the
  machine sleeps, the row keeps saying "working" (`ROADMAP.md`, *A session's status goes stale
  when the hook cannot run*).

[Unreleased]: https://github.com/taumatix/iterm2-claude-bridge/compare/v0.6.3...HEAD
[0.6.3]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.6.3
[0.2.0]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.2.0
[0.1.3]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.1.3
[0.1.2]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.1.2
[0.1.1]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.1.1
[0.1.0]: https://github.com/taumatix/iterm2-claude-bridge/releases/tag/v0.1.0
