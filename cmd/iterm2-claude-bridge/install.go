package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/taumatix/iterm2-claude-bridge/domains/session"
	"github.com/taumatix/iterm2-claude-bridge/shared/shellquote"
)

// hookTimeoutSeconds bounds one hook invocation. Short, because a hook runs on
// the critical path of every tool call and this one only appends a line to a file.
const hookTimeoutSeconds = 5

func newInstallHooksCommand() *cobra.Command {
	var (
		stateDir string
		write    bool
		command  string
		settings string
	)

	cmd := &cobra.Command{
		Use:   "install-hooks",
		Short: "Show (or write) the Claude Code hooks that report this host's status",
		Long: `Show the hooks that make this host report Claude Code status.

By default it prints the settings.json it would write and changes nothing, because
~/.claude/settings.json is yours and may already contain hooks this program knows
nothing about. Read it, then re-run with --write to merge these hooks in; the
existing file is copied to settings.json.bak first.

Run this on each remote host, not on the Mac.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()

			if _, err := ensureWritableStateDir(stateDir); err != nil {
				return err
			}

			path := settings
			if path == "" {
				home, err := os.UserHomeDir()
				if err != nil {
					return fmt.Errorf("finding the home directory: %w", err)
				}
				path = filepath.Join(home, ".claude", "settings.json")
			}

			existing, err := readSettings(path)
			if err != nil {
				return err
			}

			merged, added, left := mergeHooksReport(existing, command, stateDir)

			rendered, err := json.MarshalIndent(merged, "", "  ")
			if err != nil {
				return fmt.Errorf("rendering settings.json: %w", err)
			}

			if !write {
				fmt.Fprintf(out, "// %s, with %d hook event(s) added or updated\n", path, added)
				fmt.Fprintf(out, "%s\n\n", rendered)
				reportWrapped(out, left)
				fmt.Fprintln(out, "Nothing has been changed. Re-run with --write to apply it.")
				return nil
			}

			if err := writeSettings(path, rendered); err != nil {
				return err
			}
			fmt.Fprintf(out, "Wrote %s (%d hook event(s) added or updated).\n", path, added)
			reportWrapped(out, left)
			fmt.Fprintln(out, "Start Claude Code there, then run \"iterm2-claude-bridge list\" to check it is recording.")
			return nil
		},
	}

	stateDirFlag(cmd, &stateDir)
	cmd.Flags().BoolVar(&write, "write", false,
		"actually modify settings.json (a backup is made first)")
	cmd.Flags().StringVar(&command, "command", "iterm2-claude-bridge",
		"how Claude Code should invoke this program; use an absolute path if it is not on PATH")
	cmd.Flags().StringVar(&settings, "settings", "",
		"settings.json to modify (default $HOME/.claude/settings.json)")
	return cmd
}

// reportWrapped names the hooks that run this program inside another command. They are left as
// written, so what --command and --state-dir say does not reach them.
func reportWrapped(out io.Writer, left []string) {
	for _, command := range left {
		fmt.Fprintf(out, "Left as it is, because it runs the program inside another command: %s\n", command)
	}
	if len(left) > 0 {
		fmt.Fprintln(out, "That hook is not changed by --command or --state-dir; edit it yourself if it must use them.")
	}
}

// readSettings loads settings.json, treating a missing file as empty.
//
// It is decoded into a map so that every key this program knows nothing about
// survives the round trip. Rewriting the file from a typed struct would silently
// drop the user's other settings, which is the one thing an installer must never
// do.
func readSettings(path string) (map[string]any, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if len(body) == 0 {
		return map[string]any{}, nil
	}

	var settings map[string]any
	if err := json.Unmarshal(body, &settings); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON, so it will not be modified: %w", path, err)
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return settings, nil
}

// mergeHooks adds this program's hooks to settings, leaving everything else
// alone, and reports how many events it added an entry to or changed one of.
//
// An event that already has this program's hook does not get a second one, so
// running install-hooks twice does not double every report. If the hook found
// names the program differently (the bare name, where the caller now passes a
// full path) the program is swapped and the rest of the command kept; a state
// directory the caller names is added when the hook has none, or replaces the one it has.
func mergeHooks(settings map[string]any, command, stateDir string) (map[string]any, int) {
	merged, added, _ := mergeHooksReport(settings, command, stateDir)
	return merged, added
}

// mergeHooksReport is mergeHooks that also returns the commands of hooks it found but could not
// update because they run the program inside another command, each once.
func mergeHooksReport(settings map[string]any, command, stateDir string) (map[string]any, int, []string) {
	// Claude Code runs a hook command through a shell, so a path containing a
	// space has to arrive as one word. Both of these come from flags, and the
	// default state directory is under $HOME — which on macOS is routinely
	// /Users/First Last. Unquoted, that hook runs the wrong program and the host
	// silently never reports.
	words := []string{command, "hook"}
	if stateDir != "" {
		words = append(words, "--state-dir", stateDir)
	}
	full := shellquote.Words(words...)

	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}

	added := 0
	var left []string
	for _, event := range session.HookEventsReported() {
		entries, _ := hooks[event].([]any)
		found, changed, wrapped := refreshOwnHook(entries, command, stateDir)
		for _, w := range wrapped {
			if !slices.Contains(left, w) {
				left = append(left, w)
			}
		}
		if found {
			if changed {
				added++
			}
			continue
		}
		entry := map[string]any{
			"hooks": []any{map[string]any{
				"type":    "command",
				"command": full,
				"timeout": hookTimeoutSeconds,
			}},
		}
		hooks[event] = append(entries, entry)
		added++
	}

	settings["hooks"] = hooks
	return settings, added, left
}

// refreshOwnHook looks for this program's hook among entries. found reports
// whether there is one; changed whether its command was rewritten.
//
// A hook is this program's when its command is the program, under any path,
// followed by "hook". That is how a bare `iterm2-claude-bridge hook` is
// recognised when the caller now names `/opt/bin/iterm2-claude-bridge`. Only the
// program word is replaced and --state-dir set to the caller's, so a timeout or a
// flag the user edited in stays. A command that merely contains the program's
// name (a wrapper script, say) counts as found and is left as it is.
func refreshOwnHook(entries []any, command, stateDir string) (found, changed bool, wrapped []string) {
	for _, raw := range entries {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		list, _ := entry["hooks"].([]any)
		for _, rawHook := range list {
			hook, ok := rawHook.(map[string]any)
			if !ok {
				continue
			}
			existing, ok := hook["command"].(string)
			if !ok {
				continue
			}
			if rewritten, own := ownHookCommand(existing, command, stateDir); own {
				found = true
				if rewritten != existing {
					hook["command"] = rewritten
					changed = true
				}
			} else if containsCommand(existing, command) {
				found = true
				wrapped = append(wrapped, existing)
			}
		}
	}
	return found, changed, wrapped
}

// ownHookCommand reports whether existing runs this program's hook, and returns
// it with command as the program and, when stateDir is set, that as its --state-dir.
func ownHookCommand(existing, command, stateDir string) (rewritten string, own bool) {
	program, rest, ok := shellquote.FirstWord(existing)
	if !ok || filepath.Base(program) != filepath.Base(command) {
		return "", false
	}
	subcommand, _, ok := shellquote.FirstWord(rest)
	if !ok || subcommand != "hook" {
		return "", false
	}
	if stateDir != "" {
		rest = withStateDir(rest, stateDir)
	}
	return shellquote.Word(command) + rest, true
}

// withStateDir returns the arguments of a hook command with --state-dir set to stateDir: the
// existing value is replaced, in either the `--state-dir X` or the `--state-dir=X` form, and a
// command with none gets one appended. Every other word keeps the text it was written with.
func withStateDir(rest, stateDir string) string {
	var out strings.Builder
	remaining := rest
	found := false
	for {
		word, after, ok := shellquote.FirstWord(remaining)
		if !ok {
			out.WriteString(remaining)
			break
		}
		text := remaining[:len(remaining)-len(after)]
		leading := text[:len(text)-len(strings.TrimLeft(text, " \t"))]
		switch {
		case word == "--state-dir":
			value, afterValue, ok := shellquote.FirstWord(after)
			if !ok {
				out.WriteString(remaining)
				return out.String()
			}
			found = true
			if value == stateDir {
				out.WriteString(text + after[:len(after)-len(afterValue)])
			} else {
				out.WriteString(leading + "--state-dir " + shellquote.Word(stateDir))
			}
			remaining = afterValue
		case strings.HasPrefix(word, "--state-dir="):
			found = true
			if strings.TrimPrefix(word, "--state-dir=") == stateDir {
				out.WriteString(text)
			} else {
				out.WriteString(leading + "--state-dir=" + shellquote.Word(stateDir))
			}
			remaining = after
		default:
			out.WriteString(text)
			remaining = after
		}
	}
	if !found {
		out.WriteString(" " + shellquote.Words("--state-dir", stateDir))
	}
	return out.String()
}

// writeSettings backs the file up and replaces it atomically.
//
// The backup is of the file as it was before this program first changed it: a later write leaves
// an existing .bak alone, and a write that would change nothing touches nothing. A settings.json
// that is a symbolic link is written through, so the link and the file it names (a dotfiles
// repository, say) stay as they were.
func writeSettings(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(path), err)
	}
	body = append(body, '\n')

	real := path
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if real, err = filepath.EvalSymlinks(path); err != nil {
			return fmt.Errorf("following the link %s: %w", path, err)
		}
	}

	// Backed up before anything is replaced: this is the user's file, and a merge
	// this program got wrong should be recoverable.
	if previous, err := os.ReadFile(real); err == nil {
		if bytes.Equal(previous, body) {
			return nil
		}
		backup := path + ".bak"
		f, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		switch {
		case err == nil:
			_, werr := f.Write(previous)
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				return fmt.Errorf("backing up %s: %w", path, werr)
			}
		case errors.Is(err, os.ErrExist):
			// The first backup stays: it is the user's original.
		default:
			return fmt.Errorf("backing up %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	// Written to a temporary file and renamed, so a Claude Code that reads it
	// mid-write sees either the old file or the new one.
	tmp, err := os.CreateTemp(filepath.Dir(real), ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("creating a temporary file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return fmt.Errorf("writing settings: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("setting permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing the temporary file: %w", err)
	}
	return os.Rename(tmp.Name(), real)
}

// containsCommand reports whether existing invokes command.
func containsCommand(existing, command string) bool {
	return strings.Contains(existing, command)
}
