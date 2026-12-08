package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_NoArgs(t *testing.T) {
	err := Run(context.Background(), []string{"hexlet-path-size"})
	require.Error(t, err)
	assert.Equal(t, ExitUsage, ExitCode(err))
	assert.EqualError(t, err, ErrUsage.Error())
}

func TestRun_TooManyArgs(t *testing.T) {
	err := Run(context.Background(),
		[]string{"hexlet-path-size", "one", "two"})
	require.Error(t, err)
	assert.Equal(t, ExitUsage, ExitCode(err))
}

func TestRun_NonExistentPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-exist")

	err := Run(context.Background(),
		[]string{"hexlet-path-size", path})
	require.Error(t, err)
	assert.Equal(t, ExitFailure, ExitCode(err))
}

func runWithBuffers(t *testing.T, args []string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := createCmd(&out, &errOut)
	err = cmd.Run(context.Background(), args)

	return out.String(), errOut.String(), err
}

func TestRun_File_PrintsResult(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello, world"), 0o644))

	out, _, err := runWithBuffers(t, []string{"hexlet-path-size", path})

	require.NoError(t, err)
	assert.NotEmpty(t, out)
	assert.Contains(t, out, "sample.txt")
}

func TestRun_HumanFlag(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello"), 0o644))

	out, _, err := runWithBuffers(t, []string{"hexlet-path-size", "--human", path})

	require.NoError(t, err)
	assert.NotEmpty(t, out)
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		err      error
		name     string
		expected int
	}{
		{
			name:     "nil error return 0",
			err:      nil,
			expected: 0,
		},
		{
			name:     "new error return exit failure",
			err:      errors.New("unexpected failure"),
			expected: ExitFailure,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, ExitCode(test.err))
		})
	}
}
