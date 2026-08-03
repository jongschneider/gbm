// Package testing provides shared helpers for testing the service package.
package testing

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// CaptureStdout runs fn with os.Stdout redirected to a pipe and returns everything
// fn wrote to it, trailing newline included.
//
// The original os.Stdout is restored before CaptureStdout returns, including when
// fn panics or fails an assertion. Output is drained concurrently, so fn is safe to
// write more than a pipe buffer's worth.
func CaptureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)

	original := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = original }()

	captured := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		// A read failure surfaces as missing output, which the caller asserts on
		_, _ = io.Copy(&buf, r)
		captured <- buf.String()
	}()

	fn()
	require.NoError(t, w.Close())

	return <-captured
}
