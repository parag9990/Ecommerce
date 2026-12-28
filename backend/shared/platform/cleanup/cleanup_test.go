package cleanup

import (
	"context"
	"errors"
	"testing"
)

type failingCloser struct{ calls int }

func (c *failingCloser) Close() error {
	c.calls++
	return errors.New("secondary failure")
}

func TestDeferredClosePreservesResult(t *testing.T) {
	c := &failingCloser{}
	primary := errors.New("primary failure")
	run := func() error {
		defer Close(c)
		return primary
	}
	if err := run(); !errors.Is(err, primary) || c.calls != 1 {
		t.Fatalf("result %v, closes %d", err, c.calls)
	}
}

func TestWithContextPassesOriginalContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	WithContext(func(got context.Context) error {
		calls++
		if got != ctx {
			t.Error("cleanup context changed")
		}
		return nil
	}, ctx)
	if calls != 1 {
		t.Fatalf("cleanup calls %d", calls)
	}
}
