package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The website includes this file as its example, so it has to parse.
func TestTheWebsitesExampleHostsFileParses(t *testing.T) {
	hosts, err := readHostsFile(filepath.Join("testdata", "hosts"))
	require.NoError(t, err)
	assert.Equal(t, []string{"build-box", "gpu-box"}, hosts)
}
