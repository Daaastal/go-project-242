package format

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetStringResult(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		size     string
		path     string
	}{
		{
			name:     "valid path and size",
			expected: "size\tpath\n",
			size:     "size",
			path:     "path",
		},
		{
			name:     "formatted size and path",
			expected: "55.5KB\t/home/test\n",
			size:     "55.5KB",
			path:     "/home/test",
		},
		{
			name:     "empty input",
			expected: "\t\n",
			size:     "",
			path:     "",
		},
		{
			name:     "escaping character",
			expected: "120B\tpath\\t\\nname\\t.txt\n",
			size:     "120B",
			path:     "path\t\nname\t.txt",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := GetStringResult(test.size, test.path)
			assert.Equal(t, test.expected, got)
		})
	}
}

func TestSize(t *testing.T) {
	tests := []struct {
		name     string
		expected string
		size     int64
		human    bool
	}{
		{
			name:     "zero bytes no human",
			size:     0,
			human:    false,
			expected: "0B",
		},
		{
			name:     "zero bytes human",
			size:     0,
			human:    true,
			expected: "0B",
		},
		{
			name:     "small size no human",
			size:     10,
			human:    false,
			expected: "10B",
		},
		{
			name:     "small size human",
			size:     10,
			human:    true,
			expected: "10B",
		},
		{
			name:     "max bytes before kb",
			size:     1023,
			human:    true,
			expected: "1023B",
		},
		{
			name:     "exact 1kb",
			size:     1024,
			human:    true,
			expected: "1.0KB",
		},
		{
			name:     "big size no human",
			size:     89982,
			human:    false,
			expected: "89982B",
		},
		{
			name:     "big size human",
			size:     89982,
			human:    true,
			expected: "87.9KB",
		},
		{
			name:     "rounding promotes unit",
			size:     1024*1024 - 1,
			human:    true,
			expected: "1.0MB",
		},
		{
			name:     "gigabytes human",
			size:     5 * 1024 * 1024 * 1024,
			human:    true,
			expected: "5.0GB",
		},
		{
			name:     "terabytes human",
			size:     2 * 1024 * 1024 * 1024 * 1024,
			human:    true,
			expected: "2.0TB",
		},
		{
			name:     "max int64 exabytes human",
			size:     math.MaxInt64,
			human:    true,
			expected: "8.0EB",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Size(test.size, test.human)
			assert.Equal(t, test.expected, got)
		})
	}
}
