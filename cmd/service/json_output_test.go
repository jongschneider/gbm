package service

import (
	"encoding/json"
	"errors"
	servicetest "gbm/cmd/service/testing"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestJSONOutput_OutputJSON tests basic JSON output functionality.
func TestJSONOutput_OutputJSON(t *testing.T) {
	testData := map[string]any{
		"name": "test-worktree",
		"path": "/repo/worktrees/test",
	}

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSON(testData)
	})

	// Assert: No error in outputting
	require.NoError(t, outputErr)

	// Assert: Output is valid JSON
	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result), "output should be valid JSON")

	// Assert: Structure is correct
	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
	assert.Empty(t, result.Error)
}

// TestJSONOutput_OutputJSONError tests error JSON output.
func TestJSONOutput_OutputJSONError(t *testing.T) {
	errMessage := "worktree not found"

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSONError(errMessage)
	})

	require.NoError(t, outputErr)

	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))

	assert.False(t, result.Success)
	assert.Equal(t, errMessage, result.Error)
	assert.Nil(t, result.Data)
}

// TestJSONOutput_OutputJSONWithMessage tests JSON output with message.
func TestJSONOutput_OutputJSONWithMessage(t *testing.T) {
	testData := map[string]string{"name": "test"}
	message := "operation successful"

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSONWithMessage(testData, message)
	})

	require.NoError(t, outputErr)

	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))

	assert.True(t, result.Success)
	assert.Equal(t, message, result.Message)
}

// TestJSONOutput_OutputJSONArray tests JSON array output.
func TestJSONOutput_OutputJSONArray(t *testing.T) {
	testArray := []map[string]string{
		{"name": "main", "branch": "main"},
		{"name": "feature", "branch": "feature/x"},
	}

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSONArray(testArray)
	})

	require.NoError(t, outputErr)

	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))

	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
}

// TestJSONOutput_OutputRawJSON tests raw JSON output (no wrapper).
func TestJSONOutput_OutputRawJSON(t *testing.T) {
	testData := map[string]string{"name": "test", "status": "active"}

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputRawJSON(testData)
	})

	require.NoError(t, outputErr)

	// Assert: Output is valid JSON (should not have JSONOutput wrapper)
	var result map[string]string
	require.NoError(t, json.Unmarshal([]byte(out), &result))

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
		SetGlobalFlags(&CLIFlags{JSON: true})

		var err error
		out := servicetest.CaptureStdout(t, func() {
			err = HandleOutput(testData)
		})

		require.NoError(t, err)

		var result JSONOutput
		require.NoError(t, json.Unmarshal([]byte(out), &result))
		assert.True(t, result.Success)
	})

	t.Run("No output when text format", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: false})

		var err error
		out := servicetest.CaptureStdout(t, func() {
			err = HandleOutput(testData)
		})

		// Assert: No error and no output
		require.NoError(t, err)
		assert.Empty(t, out)
	})

	// Cleanup
	SetGlobalFlags(&CLIFlags{})
}

// TestJSONOutput_ComplexDataStructure tests JSON output with complex nested data.
func TestJSONOutput_ComplexDataStructure(t *testing.T) {
	complexData := map[string]any{
		"worktree": "test",
		"branch":   "feature/test",
		"status": map[string]any{
			"ahead":  2,
			"behind": 1,
		},
		"files": []string{"file1.go", "file2.go"},
	}

	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSON(complexData)
	})

	require.NoError(t, outputErr)

	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))

	assert.True(t, result.Success)
	require.NotNil(t, result.Data)

	// Verify nested structure is preserved
	dataMap, ok := result.Data.(map[string]any)
	require.True(t, ok, "data should decode to an object")
	assert.Equal(t, "test", dataMap["worktree"])
	assert.Equal(t, "feature/test", dataMap["branch"])
}

// TestJSONOutput_EmptyData tests JSON output with empty/nil data.
func TestJSONOutput_EmptyData(t *testing.T) {
	var outputErr error
	out := servicetest.CaptureStdout(t, func() {
		outputErr = OutputJSON(map[string]any{})
	})

	require.NoError(t, outputErr)

	var result JSONOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))

	assert.True(t, result.Success)
	assert.NotNil(t, result.Data)
}

// TestJSONOutput_ValidJSON tests that all JSON output is valid and parseable.
func TestJSONOutput_ValidJSON(t *testing.T) {
	testCases := []struct {
		emit  func()
		name  string
		hasFn string
	}{
		{
			name: "OutputJSON",
			emit: func() {
				//nolint:errcheck // Output validity is the focus, not the return value
				OutputJSON(map[string]string{"test": "data"})
			},
			hasFn: "OutputJSON",
		},
		{
			name: "OutputJSONError",
			emit: func() {
				//nolint:errcheck // Output validity is the focus, not the return value
				OutputJSONError("test error")
			},
			hasFn: "OutputJSONError",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			out := servicetest.CaptureStdout(t, tc.emit)

			var result map[string]any
			assert.NoError(t, json.Unmarshal([]byte(out), &result),
				"output should be valid JSON for %s", tc.hasFn)
		})
	}
}

// TestReportError pins the contract that replaced HandleError: the error is
// always returned, so --json mode cannot report success on a failure.
func TestReportError(t *testing.T) {
	errMsg := "test error"

	t.Run("emits the JSON envelope and still returns the error", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: true})

		var returned error
		out := servicetest.CaptureStdout(t, func() {
			returned = ReportError(errors.New(errMsg))
		})

		require.Error(t, returned, "the error must propagate so the process exits non-zero")
		assert.Equal(t, errMsg, returned.Error())

		var result JSONOutput
		require.NoError(t, json.Unmarshal([]byte(out), &result))
		assert.False(t, result.Success)
		assert.Equal(t, errMsg, result.Error)
	})

	t.Run("returns the error unchanged in text mode", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: false})

		sentinel := errors.New(errMsg)
		require.ErrorIs(t, ReportError(sentinel), sentinel,
			"the original error must survive for errors.Is checks")
	})

	t.Run("nil stays nil", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{JSON: true})
		assert.NoError(t, ReportError(nil))
	})

	SetGlobalFlags(&CLIFlags{})
}
