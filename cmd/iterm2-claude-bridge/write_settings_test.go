package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The backup is of the file as it was before this program first touched it. A second --write used
// to replace it with the first write's result, so the user's original was gone.
func TestASecondWriteKeepsTheFirstBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	original := []byte(`{"theme":"dark"}`)
	require.NoError(t, os.WriteFile(path, original, 0o600))

	require.NoError(t, writeSettings(path, []byte(`{"theme":"dark","hooks":{}}`)))
	require.NoError(t, writeSettings(path, []byte(`{"theme":"dark","hooks":{"Stop":[]}}`)))

	backup, err := os.ReadFile(path + ".bak")
	require.NoError(t, err)
	assert.Equal(t, original, backup)
}

// A run that adds nothing leaves the file and the backup as they are.
func TestAWriteThatChangesNothingTouchesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"a":1}`+"\n"), 0o640))
	before, err := os.Stat(path)
	require.NoError(t, err)

	require.NoError(t, writeSettings(path, []byte(`{"a":1}`)))

	assert.NoFileExists(t, path+".bak")
	after, err := os.Stat(path)
	require.NoError(t, err)
	assert.True(t, os.SameFile(before, after), "the file was replaced")
	assert.Equal(t, os.FileMode(0o640), after.Mode().Perm())
}

// A dotfiles repository often holds settings.json and links ~/.claude/settings.json to it. Renaming
// a regular file over the link detached it from the repository.
func TestWritingThroughASymlinkKeepsTheLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "settings.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
	require.NoError(t, os.WriteFile(target, []byte(`{"theme":"dark"}`), 0o600))
	link := filepath.Join(dir, ".claude", "settings.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(link), 0o755))
	require.NoError(t, os.Symlink(target, link))

	require.NoError(t, writeSettings(link, []byte(`{"theme":"light"}`)))

	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink, "the link was replaced by a regular file")
	body, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Contains(t, string(body), "light", "the file the link points to holds the change")
	backup, err := os.ReadFile(link + ".bak")
	require.NoError(t, err)
	assert.Equal(t, `{"theme":"dark"}`, string(backup))
}
