package bridge_test

import (
	"context"
	"io"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/taumatix/iterm2-claude-bridge/domains/bridge"
	"github.com/taumatix/iterm2-claude-bridge/domains/session"
)

// flakyThenHealthy runs real processes: five that exit at once, one that stays up
// for a while, then more that exit at once. It records when each ended and the
// next began.
type flakyThenHealthy struct {
	mu      sync.Mutex
	starts  []time.Time
	endedAt []time.Time
}

func (l *flakyThenHealthy) Start(ctx context.Context, _ string) (io.ReadCloser, func() error, error) {
	l.mu.Lock()
	l.starts = append(l.starts, time.Now())
	script := "true"
	if len(l.starts) == 6 {
		script = "sleep 0.5"
	}
	l.mu.Unlock()

	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	return stdout, func() error {
		err := cmd.Wait()
		l.mu.Lock()
		defer l.mu.Unlock()
		l.endedAt = append(l.endedAt, time.Now())
		return err
	}, nil
}

// waitAfter is how long the watcher waited after the n-th stream (from 1) ended.
func (l *flakyThenHealthy) waitAfter(n int) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.starts) <= n || len(l.endedAt) < n {
		return 0, false
	}
	return l.starts[n].Sub(l.endedAt[n-1]), true
}

func TestWatchRetriesQuicklyAgainAfterAStreamThatStayedUp(t *testing.T) {
	launcher := &flakyThenHealthy{}
	w := &bridge.Watcher{
		Registry: session.NewRegistry(),
		Launcher: launcher,
		Backoff:  bridge.Backoff{Min: 20 * time.Millisecond, Max: 300 * time.Millisecond},
		Log:      quietLog(),
	}
	watchInBackground(t, w, "box")

	waitFor(t, "the stream after the healthy one", func() bool {
		_, ok := launcher.waitAfter(6)
		return ok
	})

	grown, _ := launcher.waitAfter(5)
	assert.GreaterOrEqual(t, grown, 250*time.Millisecond, "five failures in a row should have reached the ceiling")
	after, _ := launcher.waitAfter(6)
	assert.Less(t, after, 150*time.Millisecond, "a stream that stayed up starts the backoff over")
}
