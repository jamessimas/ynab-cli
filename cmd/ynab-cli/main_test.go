package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			name:       "extra argument",
			args:       []string{"sync"},
			version:    "dev",
			wantCode:   2,
			wantStderr: usage,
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

// startUI runs run with no args against config, state and cache dirs in a
// temp dir, and returns the exit code, stderr and the UI's first view.
func startUI(t *testing.T, files map[string]string, uiErr error) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	for _, v := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(v, filepath.Join(dir, v))
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}

	var view string
	orig := runUI
	runUI = func(m tea.Model) error {
		m, _ = m.Update(tea.WindowSizeMsg{Width: 200, Height: 20})
		view = m.View().Content
		return uiErr
	}
	t.Cleanup(func() { runUI = orig })

	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	assert.Empty(t, stdout.String())
	return code, stderr.String(), view
}

func TestRunStartsUI(t *testing.T) {
	const cfg = "XDG_CONFIG_HOME/ynab-cli/init.json"
	tests := []struct {
		name     string
		files    map[string]string
		uiErr    error
		wantCode int
		wantErr  string
		wantView string
	}{
		{
			name:     "no config shows the error screen",
			wantView: "config file not found",
		},
		{
			name:     "valid config starts loading",
			files:    map[string]string{cfg: `{"token": "secret-token", "plan": "plan-1"}`},
			wantView: "Loading plan",
		},
		{
			name: "corrupt staged log shows the error screen",
			files: map[string]string{
				cfg:                                   `{"token": "secret-token"}`,
				"XDG_STATE_HOME/ynab-cli/staged.json": "{",
			},
			wantView: "decode staged log",
		},
		{
			name:     "UI error exits 1",
			files:    map[string]string{cfg: `{"token": "secret-token"}`},
			uiErr:    errors.New("no tty"),
			wantCode: 1,
			wantErr:  "ynab-cli: no tty\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stderr, view := startUI(t, tt.files, tt.uiErr)
			assert.Equal(t, tt.wantCode, code)
			assert.Equal(t, tt.wantErr, stderr)
			assert.Contains(t, view, tt.wantView)
			assert.NotContains(t, view, "secret-token")
		})
	}
}
