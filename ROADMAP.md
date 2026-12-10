# Roadmap

Ordered by how much each entry limits real use. The top is the next thing worth doing unless
there is a reason to say otherwise.

The numbers are the order and nothing else: inserting an entry renumbers everything below it, so
anything outside this file — the README, a changelog entry, an issue — refers to an entry by its
title. A reference by number was wrong twice within a day of being written.

## 1. What two real runs have not reached yet

Two runs on 2026-09-26 took this from "no click was ever served" to "a tab opens, in the right
window, running ssh with the user's environment". Between them they settled six things that had
been listed here as plausible ways the program was broken: the toolbelt tool registers and
renders, the web view runs the page's JavaScript, its `fetch` to `127.0.0.1` is not blocked, the
token in the URL is accepted, `CreateTab` with `"Custom Command": "Yes"` runs the ssh command
rather than a plain shell, and `ssh` itself runs from a tab iTerm2 spawned.

What no run has reported either way:

- Whether v0.2.0's reconnect works against a real iTerm2 restart: how soon `Conn.Done()` fires
  when iTerm2 quits, whether the AppleScript cookie request succeeds from the process `watch` runs
  in, and whether the re-registered panel reappears in the toolbelt without being revealed.
- Whether `tmux select-window -t @N ';' attach-session -t name` behaves over `ssh -t` the way it
  does locally. A third run reached it and it failed, but for a reason on this side of the wire:
  the `;` lost its quoting to a shell layer the tests did not know about, fixed in v0.1.3. Whether
  it then lands on the pane Claude is in is still unreported.
- Whether reading `user.iterm2ClaudeBridge` on every session is fast enough to click through, or
  wants the per-session round trips replacing.
- Whether the three properties added on 2026-09-26 are accepted: `"Run Command In Login Shell"`,
  `window_id` from a `FocusRequest`, and the `\(` refusal.

## 2. A host takes longer to come back after every dropped connection

**Symptom:** after `watch` has run for a while, a host's rows stay away for two minutes after its
SSH connection drops, even if the host is reachable again at once.

**Trigger:** any stream that ends, including one that was healthy for hours. `watchHost` counts
failures and never resets the count, so the wait doubles from 1s to the 2-minute ceiling over the
life of the process. A laptop that sleeps reaches it. Restarting `watch` resets it.

**Established:** reproduced. A `Launcher` whose every stream sent its hello and ended cleanly, with
`Backoff.Min` at 10ms, was reconnected after 12, 22, 41, 82, 160, 322 and 642ms.

## 3. Re-running `install-hooks` with a full path duplicates every hook

**Symptom:** `settings.json` holds two hooks per event, and the one naming a bare
`iterm2-claude-bridge` that Claude Code cannot find keeps failing on every event.

**Trigger:** `install-hooks --write`, then `install-hooks --write --command /full/path/...`, which is
the natural fix when nothing is recorded. An existing entry is recognised only if it contains the
new `--command` value. The reverse also surprises: re-running to add `--state-dir` reports
`0 hook event(s) added` and changes nothing.

**Established:** reproduced with v0.6.1 against a temporary home: 9 hooks became 18.

## 4. `install-hooks --write` loses the first backup and replaces a symlinked settings file

**Symptom:** `settings.json.bak` no longer holds the file as it was before this program touched it,
or `~/.claude/settings.json` stops being a symbolic link, so a dotfiles repository no longer sees
changes to it.

**Trigger:** a second `--write` overwrites the backup, even when it adds nothing. Any `--write` to a
symlinked path renames a regular file over the link; the link's target is left as it was.

**Established:** read, in `writeSettings`; not reproduced.

## 5. Escaping, rather than refusing, a command iTerm2 will evaluate

A profile's `Command` is an interpolated string — `computeCommandForProfile` evaluates it with
`iTermExpressionEvaluator`, side effects allowed, before `-componentsInShellCommand` splits it
into argv. A tmux session name comes from another machine and lands in that string, so a name
containing `\(` runs an iTerm2 expression on the Mac. Shell quoting happens a layer too late.

Today that command is refused, which fails closed and costs a user with such a name their click.
Escaping it properly means establishing two things that can only be established against a running
iTerm2, because the layers compose:

- Whether doubling a backslash neutralises the expression opener as `iTermSwiftyStringParser.m`
  reads like it should (`\` then a character that is not `(` returns to the literal state), and
  whether the literal that survives evaluation still carries both backslashes.
- What `-componentsInShellCommand` then does with them, since it has its own backslash handling
  and the two must not cancel to something different from what was meant.

The repo's own history says how to settle it: the missing quotes around tmux's `;` were found by
running the built command through a real `/bin/sh` with a stub `tmux`, after a string-level test
had blessed the broken version. The equivalent here needs iTerm2 in the loop, which is why this
sits behind the entry above rather than in front of it.

## 6. Only a tab this program opened can be found again

Clicking a row finds an existing tab by a variable this program wrote on tabs it created. Two
cases it therefore cannot see, both of which a user hits on the first day:

- A tmux session the user attached to by hand, in a tab they opened themselves. The click opens a
  second tab attached to the same session rather than switching to the one in front of them.
- A Claude session not running under tmux. There is nothing to attach to, so the row is deliberately
  dead — but if a tab showing that session is already open, switching to it is exactly right, and
  is the only thing that row could usefully do.

Both need the same thing: a tab that says which Claude session it is showing, whoever opened it.
The mechanism to try is `OSC 1337 ; SetUserVar=name=<base64> ST` emitted by the remote hook, which
already runs inside the pane. Then `findTagged` looks for a session id rather than for this
program's own tag, and both cases fall out.

Two costs to establish before building it:

- tmux's `allow-passthrough` is off by default (verified on tmux 3.7c, 2026-09-26: `show -gpA`
  reports `allow-passthrough* off`), and the sequence has to be wrapped as `\ePtmux;...\e\\` to get
  through. So this asks the user to change a tmux setting, which the README must say plainly.
- Whether the sequence survives `ssh` and reaches iTerm2 as a session variable at all has not been
  tried. iTerm2's escape-code documentation says nothing about tmux or ssh.

## 7. The chat / diff / code-review peers

iTerm2's own integration puts three sessions one click apart — Chat, Diff and Code Review — and a
remote session gets none of them. That is the gap a user notices immediately after clicking works.

The mechanism is iTerm2's Workgroups (Settings > Arrangements > Workgroups): a Workgroup builds
a set of related sessions from one, and each Peer carries a Profile, a Mode (Regular, Diff or
Code Review), a Command, a Name and a shortcut. The two modes needed are named modes iTerm2
already has, so this is configuration rather than a new panel.

It is not reachable from here, though: `proto/api.proto` at gnachman/iTerm2 master on 2026-09-26
contains no message, field or enum matching "workgroup" or "peer", so this program can neither
create a Workgroup nor enter one. What it can do is open its tab with a profile that has one
attached, and ship the definition for a user to add.

The question that decides the shape is whether a Peer's Command may be an interpolated string
reading the parent session's `user.` variables. If it can, one Workgroup definition serves every
host: the bridge sets `user.iterm2ClaudeBridgeHost` and `…Cwd` on the tab it creates, and the Diff
peer runs `ssh \(user.iterm2ClaudeBridgeHost) -t cd \(user.iterm2ClaudeBridgeCwd) && git diff`.
If it cannot, the command is fixed at definition time and a user needs one Workgroup per host,
which is a much worse thing to ask for and probably means asking iTerm2 upstream instead.

Half of that is now answered by the documentation. Read on 2026-09-27, the Workgroups page says
"Commands and file commands support iTerm2's interpolated string syntax, `\(name)`", and lists
`gitBase`, `file`, `codeReviewPrompt` and `codeReviewSystemPrompt` as "the variables most useful
in Workgroups". So a Peer Command is interpolated. The page still does not say which scope it is
evaluated in, so whether the parent session's `user.` variables resolve there is unanswered.

Answer that question against a real iTerm2 first. It is one experiment and it decides whether this
entry is small or is a request to George Nachman.

## 8. Two panels is the wrong answer if iTerm2 will take rows

Remote sessions appear in their own toolbelt tool beside iTerm2's Session Status, so a user
watching both local and remote Claude sessions reads two lists. That is a workaround for iTerm2
documenting no extension point.

Worth asking George Nachman whether the Session Status tool could accept sessions reported by a
third party — a variable, an RPC, anything published. If it can, this becomes a much smaller
program. Until then the second panel is right, because guessing at an internal would break on
every iTerm2 release.

## 9. Per-host settings

v0.6.0 reads hosts from a file, one per line, and refuses anything after a host name so the syntax
is free. Per-host settings (a different iTerm2 profile, remote command or ssh arguments) are
what the flags cannot express. The likely shape is `key=value` after the host, with the remote
command's quoting decided first: it has spaces and goes through two shells (see v0.1.3).
Reading hosts from `~/.ssh/config` with a marker is the other half of the original entry, and
probably not worth a parser for ssh's config grammar.

## 10. Clicking an ended row says it is not running under tmux

**Symptom:** a row reading **ended**, for a session that was under tmux, answers a click with "That
session is not running under tmux, so there is nothing to attach to."

**Trigger:** a click during the 30 seconds an ended row is shown. `Attachable` is false for an ended
session as well as for one without tmux, and the page has one message for both.

**Established:** read, in `registry.go` and `panel.html`; not reproduced.

## 11. The panel polls itself every five seconds

A full page reload on a timer is the simplest thing that works and it is wasteful: it re-renders
while nothing has changed, and a click landing during a reload is lost (worked around by
cancelling the timer). Server-sent events over the same loopback server would remove both, and
`Registry.Changed()` already exists to drive them.

## 12. A reconnect that keeps failing is only in a terminal the user may not watch

Since v0.6.1 `watch` warns once, after five failed reconnects (about half a minute), naming the
API setting and the Automation permission. That warning goes to `watch`'s stderr, which is
wherever `watch` was started, often a terminal nobody is looking at. A macOS notification would
reach the user. Whether it is worth it, and what the failure actually looks like from a process
iTerm2 did not launch, needs a real run (entry 1).

## 13. `Link` duplicates what iterm2-go's `Persistent` now does

`bridge.Link` reconnects, re-registers the panel and answers `ErrITermUnavailable` while iTerm2 is
away, because iterm2-go v0.3.0's `Persistent` had no typed methods. v0.4.0 has them, and the
`Client` interface `*Conn` and `*Persistent` share. Building `Link` on `Persistent` would leave the
panel registration (redone on `Reconnects()`) as its only own logic. Keep `Link`'s exported API
and `ErrITermUnavailable` (wrapping `iterm2.ErrReconnecting`) so nothing breaks.

The bridge depends on iterm2-go v0.6.0 since 2026-10-05, and v0.6.0 removes that last piece too:
`Persistent.RegisterTool` keeps a toolbelt tool registered across iTerm2 restarts, so `Link`
need not re-register the panel on `Reconnects()` at all.

## Done

- **v0.6.0**: a hosts file (`~/.config/iterm2-claude-bridge/hosts`, `--hosts-file`).

- **v0.5.2**: a `claude --resume` racing the process check no longer shows the session as ended.

- **v0.5.1**: a quiet working row on a host that checks processes is not marked stale.

- **v0.5.0**: the stream opens with a hello (protocol level, version, process checks), and the
  panel names a host whose remote half is older. `--version` reads the `go install` version. The
  old-watcher direction (a new stream read by an older watcher) is covered by a unit test that the
  hello is refused as an event, not by running an old binary.

- **v0.4.0**: a session whose Claude exits without a SessionEnd hook is reported ended. The hook
  records the nearest non-shell ancestor (pid + start time), and `stream` checks it. It is tested
  end to end with perl standing in for Claude, running the real hook through `/bin/sh` and then
  being killed.

- **v0.3.0**: a working session that has stopped reporting is marked stale, after ten minutes by
  default (`watch --stale-after`). It is tested by rendering the real panel over HTTP; how it looks
  in iTerm2's toolbelt has not been seen, which belongs to entry 1.

- **v0.2.0**: `watch` survives iTerm2 restarting. `bridge.Link` holds the current connection,
  reconnects with a doubling wait (1s to 30s), registers the panel again on each new connection,
  and answers `ErrITermUnavailable` in between. It is tested over a real unix socket against a
  stand-in iTerm2 that is dropped and brought back. The real-iTerm2 check is part of entry 1.

- **v0.1.3** — what reaches tmux is what was meant. There are two shells between the panel and
  tmux, and the quoting test only knew about the second: iTerm2 parses a profile's Command before
  ssh exists, so the quoting meant for the remote shell was consumed locally. That broke the `;`
  separator — `command not found: attach-session` — and, worse, expanded a remote-chosen session
  name on the Mac, so `$(…)` in one ran here. Both layers are quoted now and the test starts from
  the string iTerm2 is given. The reporter also sends the absolute path of its tmux, because ssh
  runs the remote command non-interactively and that PATH commonly cannot find one.

- **v0.1.2** — the tab opens where the user is and runs ssh with their own environment. It was
  opening a new window, because `CreateTab` does that without a window id; it now goes in the
  window a `FocusRequest` reports as key. And iTerm2 exec'd the ssh command directly, so no
  dotfile ran and a `SSH_AUTH_SOCK` from `~/.zshrc` was missing; `"Run Command In Login Shell"`
  is iTerm2's own answer to that. Reading its source for those two found a third thing: a
  profile's Command is expression-evaluated before it is split into argv, so a remote tmux
  session name containing `\(` ran an iTerm2 expression. Refused for now.

- **v0.1.1** — clicking a row works. v0.1.0 built a session key by joining its two halves with a
  NUL byte, which `html/template` turns into U+FFFD on the way into the row's attribute, so the
  key posted back never matched and every click answered "that session is no longer being
  reported". Keys percent-encode each half now, tab tags with them, and a test reads the key back
  out of the rendered page with an HTML5 parser instead of taking it from the registry.

- **v0.1.0** — the whole pipeline: hooks recording status with tmux coordinates, a compacted event
  log, a stream that replays and follows, an SSH transport per host with backoff, a registry, a
  toolbelt panel, and click-to-attach that reuses an existing tab. `install-hooks` that shows
  before it writes. Tested against real tmux, the real binary, a real shell and a real HTTP
  server; iTerm2 and SSH by fakes.
