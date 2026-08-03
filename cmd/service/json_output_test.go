package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestJSONOutput_OutputJSON tests basic JSON output functionality.
func TestJSONOutput_OutputJSON(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	// Create test data
	testData := map[string]any{
		"name": "test-worktree",
		"path": "/repo/worktrees/test",
	}

	// Act: Output JSON
	outputErr := OutputJSON(testData)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert: No error in outputting
	require.NoError(t, outputErr)

	// Assert: Output is valid JSON
	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result) // -1 to remove trailing newline
	require.NoError(t, err, "output should be valid JSON")

	// Assert: Structure is correct
	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
	assert.Empty(t, result.Error)
}

// TestJSONOutput_OutputJSONError tests error JSON output.
func TestJSONOutput_OutputJSONError(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	// Act: Output error JSON
	errMessage := "worktree not found"
	outputErr := OutputJSONError(errMessage)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert: No error in outputting
	require.NoError(t, outputErr)

	// Assert: Output is valid JSON
	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
	require.NoError(t, err)

	// Assert: Structure is correct
	assert.False(t, result.Success)
	assert.Equal(t, errMessage, result.Error)
	assert.Nil(t, result.Data)
}

// TestJSONOutput_OutputJSONWithMessage tests JSON output with message.
func TestJSONOutput_OutputJSONWithMessage(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	testData := map[string]string{"name": "test"}
	message := "operation successful"

	// Act
	outputErr := OutputJSONWithMessage(testData, message)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert
	require.NoError(t, outputErr)

	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
	require.NoError(t, err)

	assert.True(t, result.Success)
	assert.Equal(t, message, result.Message)
}

// TestJSONOutput_OutputJSONArray tests JSON array output.
func TestJSONOutput_OutputJSONArray(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	testArray := []map[string]string{
		{"name": "main", "branch": "main"},
		{"name": "feature", "branch": "feature/x"},
	}

	// Act
	outputErr := OutputJSONArray(testArray)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert
	require.NoError(t, outputErr)

	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
	require.NoError(t, err)

	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
}

// TestJSONOutput_OutputRawJSON tests raw JSON output (no wrapper).
func TestJSONOutput_OutputRawJSON(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	testData := map[string]string{"name": "test", "status": "active"}

	// Act
	outputErr := OutputRawJSON(testData)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert: No error
	require.NoError(t, outputErr)

	// Assert: Output is valid JSON (should not have JSONOutput wrapper)
	var result map[string]string
	err = json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &result)
	require.NoError(t, err)

	assert.Equal(t, "test", result["name"])
	assert.Equal(t, "active", result["status"])
}

// TestJSONOutput_GetOutputFormat tests format detection.
func TestJSONOutput_GetOutputFormat(t *testing.T) {
	// Setup
	SetGlobalFlags(&CLIFlags{JSON: false})

	// Test text format (default)
	assert.Equal(t, "text", GetOutputFormat())

	// Test JSON format
	SetGlobalFlags(&CLIFlags{JSON: true})
	assert.Equal(t, "json", GetOutputFormat())

	// Cleanup
	SetGlobalFlags(&CLIFlags{})
}

// TestJSONOutput_HandleOutput tests output routing based on flags.
func TestJSONOutput_HandleOutput(t *testing.T) {
	testData := map[string]string{"name": "test"}

	t.Run("JSON output when flag set", func(t *testing.T) {
		// Arrange: Capture stdout
		r, w, err := os.Pipe()
		require.NoError(t, err)
		oldStdout := os.Stdout
		os.Stdout = w

		SetGlobalFlags(&CLIFlags{JSON: true})

		// Act
		err = HandleOutput(testData)
		require.NoError(t, w.Close())

		// Restore stdout
		os.Stdout = oldStdout

		// Assert
		require.NoError(t, err)

		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		require.NoError(t, err)

		// Verify JSON output
		var result JSONOutput
		err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
		require.NoError(t, err)
		assert.True(t, result.Success)
	})

	t.Run("No output when text format", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: false})

		// Act
		err := HandleOutput(testData)

		// Assert: No error and no output
		require.NoError(t, err)
	})

	// Cleanup
	SetGlobalFlags(&CLIFlags{})
}

// TestReportError pins the contract that replaced HandleError: the error is
// always returned, so --json mode cannot report success on a failure.
func TestReportError(t *testing.T) {
	errMsg := "test error"

	t.Run("emits the JSON envelope and still returns the error", func(t *testing.T) {
		r, w, err := os.Pipe()
		require.NoError(t, err)
		oldStdout := os.Stdout
		os.Stdout = w

		SetGlobalFlags(&CLIFlags{JSON: true})
		returned := ReportError(errors.New(errMsg))

		require.NoError(t, w.Close())
		os.Stdout = oldStdout

		require.Error(t, returned, "the error must propagate so the process exits non-zero")
		assert.Equal(t, errMsg, returned.Error())

		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		require.NoError(t, err)

		var result JSONOutput
		require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &result))
		assert.False(t, result.Success)
		assert.Equal(t, errMsg, result.Error)
	})

	t.Run("returns the error unchanged in text mode", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: false})

		sentinel := errors.New(errMsg)
		returned := ReportError(sentinel)

		require.ErrorIs(t, returned, sentinel, "the original error must survive for errors.Is checks")
	})

	t.Run("nil stays nil", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: true})
		assert.NoError(t, ReportError(nil))
	})

	SetGlobalFlags(&CLIFlags{})
}

// TestJSONOutput_ComplexDataStructure tests JSON output with complex nested data.
func TestJSONOutput_ComplexDataStructure(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	complexData := map[string]any{
		"worktree": "test",
		"branch":   "feature/test",
		"status": map[string]any{
			"ahead":  2,
			"behind": 1,
		},
		"files": []string{"file1.go", "file2.go"},
	}

	// Act
	outputErr := OutputJSON(complexData)
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert
	require.NoError(t, outputErr)

	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
	require.NoError(t, err)

	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)

	// Verify nested structure is preserved
	dataMap := result.Data.(map[string]any)
	assert.Equal(t, "test", dataMap["worktree"])
	assert.Equal(t, "feature/test", dataMap["branch"])
}

// TestJSONOutput_EmptyData tests JSON output with empty/nil data.
func TestJSONOutput_EmptyData(t *testing.T) {
	// Arrange: Capture stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStdout := os.Stdout
	os.Stdout = w

	// Act: Output empty map
	outputErr := OutputJSON(map[string]any{})
	require.NoError(t, w.Close())

	// Restore stdout
	os.Stdout = oldStdout

	// Read output
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)

	// Assert
	require.NoError(t, outputErr)

	var result JSONOutput
	err = json.Unmarshal(buf.Bytes()[:len(buf.String())-1], &result)
	require.NoError(t, err)

	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
}

// TestJSONOutput_ValidJSON tests that all JSON output is valid and parseable.
func TestJSONOutput_ValidJSON(t *testing.T) {
	testCases := []struct {
		name   string
		testFn func() (string, error)
		hasFn  string
	}{
		{
			name: "OutputJSON",
			testFn: func() (string, error) {
				r, w, err := os.Pipe()
				if err != nil {
					return "", err
				}
				oldStdout := os.Stdout
				os.Stdout = w

				//nolint:errcheck // Test helper - output validation is the focus
				_ = OutputJSON(map[string]string{"test": "data"})
				//nolint:errcheck // Test helper - output validation is the focus
				_ = w.Close()
				os.Stdout = oldStdout

				var buf bytes.Buffer
				_, _ = io.Copy(&buf, r)
				return buf.String(), nil
			},
			hasFn: "OutputJSON",
		},
		{
			name: "OutputJSONError",
			testFn: func() (string, error) {
				r, w, err := os.Pipe()
				if err != nil {
					return "", err
				}
				oldStdout := os.Stdout
				os.Stdout = w

				//nolint:errcheck // Test helper - output validation is the focus
				_ = OutputJSONError("test error")
				//nolint:errcheck // Test helper - output validation is the focus
				_ = w.Close()
				os.Stdout = oldStdout

				var buf bytes.Buffer
				_, _ = io.Copy(&buf, r)
				return buf.String(), nil
			},
			hasFn: "OutputJSONError",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := tc.testFn()
			require.NoError(t, err)

			// Trim newline and test JSON validity
			output = output[:len(output)-1]
			var result map[string]any
			err = json.Unmarshal([]byte(output), &result)
			assert.NoError(t, err, "output should be valid JSON for %s", tc.hasFn)
		})
	}
}
