package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/iterm2-claude-bridge/domains/session"
)

func hookCommands(t *testing.T, settings map[string]any, event string) []string {
	t.Helper()
	var out []string
	for _, entry := range settings["hooks"].(map[string]any)[event].([]any) {
		for _, hook := range entry.(map[string]any)["hooks"].([]any) {
			out = append(out, hook.(map[string]any)["command"].(string))
		}
	}
	return out
}

// The natural fix for a bare command Claude Code cannot find is to run
// install-hooks again with the full path. It must replace the hook, not add a
// second one beside the one that keeps failing.
func TestMergeHooksReplacesABareCommandWithTheFullPath(t *testing.T) {
	first, _ := mergeHooks(map[string]any{}, "iterm2-claude-bridge", "")

	second, changed := mergeHooks(first, "/opt/bin/iterm2-claude-bridge", "")

	assert.Equal(t, len(session.HookEventsReported()), changed)
	for _, event := range session.HookEventsReported() {
		assert.Equal(t, []string{"/opt/bin/iterm2-claude-bridge hook"}, hookCommands(t, second, event), event)
	}
}

// Running it again to add --state-dir used to report nothing added.
func TestMergeHooksAddsAStateDirToItsOwnHook(t *testing.T) {
	first, _ := mergeHooks(map[string]any{}, "iterm2-claude-bridge", "")

	second, changed := mergeHooks(first, "iterm2-claude-bridge", "/var/lib/bridge")

	assert.Equal(t, len(session.HookEventsReported()), changed)
	assert.Equal(t, []string{"iterm2-claude-bridge hook --state-dir /var/lib/bridge"}, hookCommands(t, second, "Stop"))
}

// A hook the user edited keeps what they wrote: only the program is swapped.
func TestMergeHooksKeepsTheRestOfAnEditedHookWhenItSwapsTheProgram(t *testing.T) {
	existing := map[string]any{"hooks": map[string]any{"Stop": []any{
		map[string]any{"hooks": []any{map[string]any{
			"type": "command", "command": "iterm2-claude-bridge hook --state-dir '/tmp/a b'", "timeout": 30.0,
		}}},
	}}}

	merged, _ := mergeHooks(existing, "/opt/bin/iterm2-claude-bridge", "")

	assert.Equal(t, []string{"/opt/bin/iterm2-claude-bridge hook --state-dir '/tmp/a b'"}, hookCommands(t, merged, "Stop"))
	hook := merged["hooks"].(map[string]any)["Stop"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	assert.Equal(t, 30.0, hook["timeout"])
}

// Another program's hook that happens to mention hook is left alone.
func TestMergeHooksDoesNotTouchAnotherProgramsHook(t *testing.T) {
	existing := map[string]any{"hooks": map[string]any{"Stop": []any{
		map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "other-tool hook"}}},
	}}}

	merged, _ := mergeHooks(existing, "/opt/bin/iterm2-claude-bridge", "")

	assert.Equal(t, []string{"other-tool hook", "/opt/bin/iterm2-claude-bridge hook"}, hookCommands(t, merged, "Stop"))
}

func TestInstallHooksRerunWithTheFullPathLeavesOneHookPerEvent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	_, err := runCommand(t, "install-hooks", "--write", "--settings", path, "--state-dir", dir)
	require.NoError(t, err)
	_, err = runCommand(t, "install-hooks", "--write", "--settings", path, "--state-dir", dir,
		"--command", "/opt/bin/iterm2-claude-bridge")
	require.NoError(t, err)

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal(body, &parsed))
	for _, event := range session.HookEventsReported() {
		commands := hookCommands(t, parsed, event)
		require.Len(t, commands, 1, event)
		assert.Contains(t, commands[0], "/opt/bin/iterm2-claude-bridge hook")
	}
}

// The reported bug: install-hooks --state-dir /a, then --state-dir /b, left the hook writing to /a
// while list read /b, so the host showed nothing.
func TestMergeHooksMovesAHookToANewStateDir(t *testing.T) {
	first, _ := mergeHooks(map[string]any{}, "/opt/bin/bridge", "/a")

	second, changed := mergeHooks(first, "/opt/bin/bridge", "/b")

	assert.Equal(t, len(session.HookEventsReported()), changed)
	for _, event := range session.HookEventsReported() {
		assert.Equal(t, []string{"/opt/bin/bridge hook --state-dir /b"}, hookCommands(t, second, event), event)
	}
}

func TestMergeHooksChangesNothingWhenTheStateDirIsTheSame(t *testing.T) {
	first, _ := mergeHooks(map[string]any{}, "/opt/bin/bridge", "/Users/First Last/state")

	_, changed := mergeHooks(first, "/opt/bin/bridge", "/Users/First Last/state")

	assert.Zero(t, changed, "a quoted directory with a space is the same directory")
}

func TestMergeHooksMovesAStateDirWhateverWayItWasWritten(t *testing.T) {
	for name, old := range map[string]string{
		"equals":  "--state-dir=/old",
		"quoted":  "--state-dir '/old dir'",
		"double":  `--state-dir "/old dir"`,
		"between": "--state-dir /old --verbose",
	} {
		t.Run(name, func(t *testing.T) {
			existing := map[string]any{"hooks": map[string]any{"Stop": []any{
				map[string]any{"hooks": []any{map[string]any{
					"type": "command", "command": "/opt/bin/bridge hook " + old, "timeout": 30.0,
				}}},
			}}}

			merged, _ := mergeHooks(existing, "/opt/bin/bridge", "/new dir")

			commands := hookCommands(t, merged, "Stop")
			require.Len(t, commands, 1)
			assert.Contains(t, commands[0], "'/new dir'")
			assert.NotContains(t, commands[0], "/old")
			if name == "between" {
				assert.True(t, strings.HasSuffix(commands[0], " --verbose"), "other flags stay: %s", commands[0])
			}
			hook := merged["hooks"].(map[string]any)["Stop"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
			assert.Equal(t, 30.0, hook["timeout"])
		})
	}
}

func TestInstallHooksRerunWithAnotherStateDirLeavesOnlyTheNewOne(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")

	_, err := runCommand(t, "install-hooks", "--write", "--settings", path, "--state-dir", a)
	require.NoError(t, err)
	_, err = runCommand(t, "install-hooks", "--write", "--settings", path, "--state-dir", b)
	require.NoError(t, err)

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal(body, &parsed))
	for _, event := range session.HookEventsReported() {
		commands := hookCommands(t, parsed, event)
		require.Len(t, commands, 1, event)
		assert.Contains(t, commands[0], b)
		assert.NotContains(t, commands[0], a)
	}

	// What the hook now records is what list reads.
	payload := `{"session_id":"abc123","hook_event_name":"Notification","cwd":"/srv/app"}`
	_, err = runCommandWithStdin(t, payload, "hook", "--state-dir", b)
	require.NoError(t, err)
	out, err := runCommand(t, "list", "--state-dir", b)
	require.NoError(t, err)
	assert.Contains(t, out, "abc123")
}

func TestMergeHooksKeepsAStateDirWhenTheCallerNamesNone(t *testing.T) {
	first, _ := mergeHooks(map[string]any{}, "/opt/bin/bridge", "/a")

	second, changed := mergeHooks(first, "/opt/bin/bridge", "")

	assert.Zero(t, changed)
	assert.Equal(t, []string{"/opt/bin/bridge hook --state-dir /a"}, hookCommands(t, second, "Stop"))
}

// A hook that runs the program inside another command is not this program's own hook to edit, so
// it is left as written. It used to be left without a word, and the run reported success while
// the hook kept writing wherever the wrapper sends it.
func TestInstallHooksSaysWhichWrappedHooksItLeftAlone(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	wrapped := "/usr/local/bin/with-env iterm2-claude-bridge hook"
	require.NoError(t, os.WriteFile(path, []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"`+wrapped+`"}]}]}}`), 0o600))
	state := filepath.Join(dir, "state")

	out, err := runCommand(t, "install-hooks", "--write", "--settings", path, "--state-dir", state)
	require.NoError(t, err)

	assert.Contains(t, out, wrapped)
	assert.Contains(t, out, "Left as it is")
	assert.Contains(t, out, "--state-dir", "it says what the hook may not follow")

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal(body, &parsed))
	assert.Equal(t, []string{wrapped}, hookCommands(t, parsed, "Stop"), "the wrapped hook is untouched and not doubled")
}

func TestInstallHooksSaysNothingWhenNoHookIsWrapped(t *testing.T) {
	dir := t.TempDir()
	out, err := runCommand(t, "install-hooks", "--write", "--settings", filepath.Join(dir, "s.json"), "--state-dir", dir)
	require.NoError(t, err)
	assert.NotContains(t, out, "Left as it is")
}

func TestMergeHooksReportsTheWrappedHooksItLeaves(t *testing.T) {
	existing := map[string]any{"hooks": map[string]any{"Stop": []any{
		map[string]any{"hooks": []any{map[string]any{"type": "command", "command": "env X=1 iterm2-claude-bridge hook"}}},
	}}}

	_, _, left := mergeHooksReport(existing, "iterm2-claude-bridge", "/state")

	assert.Equal(t, []string{"env X=1 iterm2-claude-bridge hook"}, left)
}
