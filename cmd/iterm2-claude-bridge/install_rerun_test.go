package main

import (
	"encoding/json"
	"os"
	"path/filepath"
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
