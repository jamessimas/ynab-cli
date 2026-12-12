package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		version    string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "version default",
			args:       []string{"--version"},
			version:    "dev",
			wantStdout: "ynab-cli dev\n",
		},
		{
			name:       "version from ldflags",
			args:       []string{"-version"},
			version:    "v1.2.3",
			wantStdout: "ynab-cli v1.2.3\n",
		},
		{
			name:       "no flags prints usage",
			version:    "dev",
			wantStdout: usage,
		},
		{
			name:       "help prints usage to stderr",
			args:       []string{"-h"},
			version:    "dev",
			wantStderr: usage,
		},
		{
			name:       "unknown flag",
			args:       []string{"--nope"},
			version:    "dev",
			wantCode:   2,
			wantStderr: "flag provided but not defined: -nope\n" + usage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := version
			version = tt.version
			t.Cleanup(func() { version = orig })

			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)

			assert.Equal(t, tt.wantCode, code)
			assert.Equal(t, tt.wantStdout, stdout.String())
			assert.Equal(t, tt.wantStderr, stderr.String())
		})
	}
}
