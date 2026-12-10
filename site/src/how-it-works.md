## Two halves of one binary

```
 remote host                                      your Mac
 claude --hook--> events.jsonl                    watch --> toolbelt panel
                       |                            |             |
                     stream <------- ssh -----------+           click
                                                                  |
 tmux session "work" <--- ssh -t ... tmux attach-session --- new iTerm2 tab
```

On the remote host, each hook run is a short process that appends one line to
`~/.iterm2-claude-bridge/events.jsonl`: status, working directory, tmux session, window and pane,
and the Claude process id. No daemon runs when nobody is watching.

On the Mac, `watch` runs `ssh HOST iterm2-claude-bridge stream` for each host, with
`BatchMode=yes` and a 30 second keepalive. `stream` replays the latest state of every session, then
follows the file. Restarting `watch` therefore loses nothing.

## What a click does

1. `watch` looks for an iTerm2 session carrying its tag, the variable
   `user.iterm2ClaudeBridge`, for this host and tmux session.
2. If there is one, it is brought to the front. The tmux window is left as it is.
3. Otherwise a tab opens running
   `ssh -t -- HOST 'tmux select-window -t @N ; attach-session -t NAME'`, with each part quoted, and
   is tagged.

The tag is on the iTerm2 session, so tabs are still found after `watch` restarts. Claude sessions
that share a tmux session share a tab.

The host reports the absolute path of its tmux and the Mac uses it, because a non-interactive SSH
session often cannot find a tmux installed by Homebrew.

## Noticing that Claude has gone

A Claude process that is killed never runs its `SessionEnd` hook. The hook records the process it
ran for, as a process id and start time, and `stream` checks it every ten seconds. When it has
exited, `stream` records the session as ended. This happens only while a stream is running, and a
process that cannot be checked is left alone.

## iTerm2 restarts

When iTerm2 quits, for instance to update, `watch` stays running, reconnects with a delay that grows
from 1 to 30 seconds, and registers the panel again.

## What is protected

- The panel is served on `127.0.0.1` on a random port and requires a random token, which iTerm2
  receives in the panel's URL. Without the token a web page you visit could post to it.
- Working directories and tmux session names come from another machine. They are HTML-escaped in
  the panel and shell-quoted for both the local and the remote shell.
- A command containing `\(` is refused, since iTerm2 would evaluate it before any shell saw it.
- The state directory is created `0700` and the log `0600`. The log holds working directory paths.
- A remote host you watch can put rows in your panel. Watch hosts you trust.
