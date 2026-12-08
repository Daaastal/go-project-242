package size

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalcPathSize(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "file1.txt"), 10)
	writeFile(t, filepath.Join(root, ".hidden.txt"), 5)

	subDir := filepath.Join(root, "sub")
	require.NoError(t, os.Mkdir(subDir, 0o755))
	writeFile(t, filepath.Join(subDir, "nested.txt"), 20)
	writeFile(t, filepath.Join(subDir, ".sub_hidden"), 7)

	hiddenDir := filepath.Join(root, ".hidden_dir")
	require.NoError(t, os.Mkdir(hiddenDir, 0o755))
	writeFile(t, filepath.Join(hiddenDir, "inside.txt"), 15)

	emptyFile := filepath.Join(t.TempDir(), "empty.txt")
	writeFile(t, emptyFile, 0)

	tests := []struct {
		name      string
		path      string
		expected  int64
		recursive bool
		all       bool
		expectErr bool
	}{
		{
			name:     "regular file",
			path:     filepath.Join(root, "file1.txt"),
			expected: 10,
		},
		{
			name:     "empty file",
			path:     emptyFile,
			expected: 0,
		},
		{
			name:     "hidden file passed directly",
			path:     filepath.Join(root, ".hidden.txt"),
			all:      false,
			expected: 5,
		},
		{
			name:      "directory non recursive without hidden",
			path:      root,
			recursive: false,
			all:       false,
			expected:  10,
		},
		{
			name:      "directory non recursive with hidden",
			path:      root,
			recursive: false,
			all:       true,
			expected:  15,
		},
		{
			name:      "directory recursive without hidden",
			path:      root,
			recursive: true,
			all:       false,
			expected:  30,
		},
		{
			name:      "directory recursive with hidden",
			path:      root,
			recursive: true,
			all:       true,
			expected:  57,
		},
		{
			name:      "non existent path returns error",
			path:      filepath.Join(root, "does_not_exist.txt"),
			expectErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := CalcPathSize(test.path, test.recursive, test.all)
			if test.expectErr {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, got)
		})
	}
}

func TestCalcPathSize_Symlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	writeFile(t, target, 100)

	link := filepath.Join(dir, "link.txt")
	require.NoError(t, os.Symlink(target, link))

	info, err := os.Lstat(link)
	require.NoError(t, err)

	got, err := CalcPathSize(link, false, false)
	require.NoError(t, err)
	assert.Equal(t, info.Size(), got)
}

func TestCalcPathSize_UnsupportedFileType(t *testing.T) {
	dir := t.TempDir()
	fifoPath := filepath.Join(dir, "test.fifo")
	require.NoError(t, syscall.Mkfifo(fifoPath, 0o600))

	got, err := CalcPathSize(fifoPath, false, false)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrUnsupportedFileType)
	assert.Zero(t, got)
}

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	data := make([]byte, size)
	require.NoError(t, os.WriteFile(path, data, 0o644))
}
