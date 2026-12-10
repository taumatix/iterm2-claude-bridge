## What it is for

iTerm2's [Claude Code integration](https://iterm2.com/claude-code-integration.html) shows which of
your Claude sessions is working, waiting for you or finished. Its documentation says nothing about
sessions on another machine. If you run Claude inside tmux on a build box or a GPU host, this adds a
second toolbelt panel, **Remote Claude**, for those.

## One example

On each remote host, install the program and add its Claude Code hooks:

```sh
go install github.com/taumatix/iterm2-claude-bridge/cmd/iterm2-claude-bridge@latest
"$(go env GOPATH)/bin/iterm2-claude-bridge" install-hooks --write \
  --command "$(go env GOPATH)/bin/iterm2-claude-bridge"
```

On your Mac, with iTerm2's Python API enabled:

```sh
go install github.com/taumatix/iterm2-claude-bridge/cmd/iterm2-claude-bridge@latest
"$(go env GOPATH)/bin/iterm2-claude-bridge" watch --host build-box --host gpu-box \
  --remote-command '$HOME/go/bin/iterm2-claude-bridge stream'
```

The panel lists one row per Claude session: host, working directory, and **needs you**, **working**,
**idle** or **ended**. Clicking a row brings forward the tab already opened for that tmux session, or
opens one that runs `ssh` and `tmux attach-session`.

[Get started](/getting-started/) walks through both commands and how to check each side.

## What it does not do

- It does not add rows to iTerm2's own Session Status tool. You get two panels.
- It cannot attach to a Claude session that is not running under tmux. The row is shown but a click
  opens nothing.
- It does not find a tab you opened and attached by hand, so a click opens a second one.
- It does not answer permission prompts or send input to Claude. You do that in the tab.
- It does not open any port on the remote host. Everything goes through your SSH connection.

## Before you depend on it

No automated test talks to a real iTerm2 or a real SSH server. Both are stood in for by fakes. The
reports from real use are one user's, on early versions, and cover less than the whole path.
[Limits and stability](/limits/) lists what is untested.
