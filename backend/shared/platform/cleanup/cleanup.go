// Package cleanup reports secondary resource errors without replacing the
// operation's result or exposing connection details in logs.
package cleanup

import (
	"context"
	"fmt"
	"io"
	"log/slog"
)

// Close is for read-side resources and shutdown, never a write commit.
func Close(resource io.Closer) {
	Report(resource.Close())
}

// Report records a secondary close failure without logging private data.
func Report(err error) {
	if err != nil {
		slog.Warn("resource close failed", "error_type", fmt.Sprintf("%T", err))
	}
}

// WithContext preserves the receiver and context evaluated at defer time.
func WithContext(closeFn func(context.Context) error, ctx context.Context) {
	if err := closeFn(ctx); err != nil {
		slog.Warn("resource cleanup failed", "error_type", fmt.Sprintf("%T", err))
	}
}
