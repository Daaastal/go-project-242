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

func runWithBuffers(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := createCmd(&out, &errOut)
	err = cmd.Run(context.Background(), args)

	return out.String(), errOut.String(), err
}

func writeTempFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, content, 0o644))

	return path
}

func TestCLI_SmallFile(t *testing.T) {
	path := writeTempFile(t, "hello.txt", []byte("hello"))

	stdout, stderr, err := runWithBuffers(t, "hexlet-path-size", path)

	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "5B\t"+path+"\n", stdout)
}

func TestCLI_LargeFileWithoutHumanFlag(t *testing.T) {
	path := writeTempFile(t, "big.bin", bytes.Repeat([]byte("a"), 1536))

	stdout, stderr, err := runWithBuffers(t, "hexlet-path-size", path)

	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "1536B\t"+path+"\n", stdout)
}

func TestCLI_LargeFileWithHumanFlag(t *testing.T) {
	path := writeTempFile(t, "big.bin", bytes.Repeat([]byte("a"), 1536))

	stdout, stderr, err := runWithBuffers(t, "hexlet-path-size", "--human", path)

	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "1.5KB\t"+path+"\n", stdout)
}

func TestRun_NoArgs(t *testing.T) {
	err := Run(context.Background(), []string{"hexlet-path-size"})

	require.Error(t, err)
	require.ErrorIs(t, err, ErrUsage)
	assert.Equal(t, ExitUsage, ExitCode(err))
}

func TestRun_TooManyArgs(t *testing.T) {
	err := Run(context.Background(), []string{"hexlet-path-size", "one", "two"})

	require.Error(t, err)
	require.ErrorIs(t, err, ErrUsage)
	assert.Equal(t, ExitUsage, ExitCode(err))
}

func TestRun_UnknownFlag(t *testing.T) {
	err := Run(context.Background(), []string{"hexlet-path-size", "--unknown"})

	require.Error(t, err)
	assert.Equal(t, ExitUsage, ExitCode(err))
}

func TestRun_NonExistentPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")

	err := Run(context.Background(), []string{"hexlet-path-size", path})

	require.Error(t, err)
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Equal(t, ExitFailure, ExitCode(err))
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
