package config_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/config"
)

const secret = "s3cret-token-value"

// writeConfig writes contents to a fresh init.json with the given mode.
func writeConfig(t *testing.T, contents string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "init.json")
	require.NoError(t, os.WriteFile(path, []byte(contents), mode))
	require.NoError(t, os.Chmod(path, mode)) // WriteFile mode is subject to umask
	return path
}

func TestLoad(t *testing.T) {
	cases := []struct {
		name    string
		json    string
		want    config.Config
		wantErr []string // substrings expected in the error
	}{
		{
			name: "valid file",
			json: `{"token": "` + secret + `", "plan": "abc-123", "date_format": "01/02/2006"}`,
			want: config.Config{Token: secret, Plan: "abc-123", DateFormat: "01/02/2006"},
		},
		{
			name: "defaults applied",
			json: `{"token": "` + secret + `"}`,
			want: config.Config{Token: secret, Plan: "last-used", DateFormat: "2006-01-02"},
		},
		{
			name: "empty strings get defaults",
			json: `{"token": "` + secret + `", "plan": "", "date_format": ""}`,
			want: config.Config{Token: secret, Plan: "last-used", DateFormat: "2006-01-02"},
		},
		{
			name:    "bad JSON reports line",
			json:    "{\n  \"token\": \"" + secret + "\",\n  \"plan\": last-used\n}",
			wantErr: []string{"invalid JSON at line 3"},
		},
		{
			name:    "truncated JSON",
			json:    `{"token": "` + secret + `"`,
			wantErr: []string{"invalid JSON", "ends before"},
		},
		{
			name:    "empty file",
			json:    "",
			wantErr: []string{"file is empty"},
		},
		{
			name:    "trailing data",
			json:    "{\"token\": \"" + secret + "\"}\n{}",
			wantErr: []string{"invalid JSON at line 2", "after the closing"},
		},
		{
			name:    "wrong type",
			json:    "{\n\"token\": 42\n}",
			wantErr: []string{"invalid JSON at line 2", `"token" must be a string`},
		},
		{
			name:    "not an object",
			json:    `["` + secret + `"]`,
			wantErr: []string{"expected an object"},
		},
		{
			name:    "missing token",
			json:    `{"plan": "last-used"}`,
			wantErr: []string{`"token" is required`},
		},
		{
			name:    "blank token",
			json:    `{"token": "   "}`,
			wantErr: []string{`"token" is required`},
		},
		{
			name:    "unknown key",
			json:    `{"token": "` + secret + `", "colour": "red"}`,
			wantErr: []string{`unknown key "colour"`, `"date_format"`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, tc.json, 0o600)
			got, warnings, err := config.Load(path)
			assert.Empty(t, warnings)
			if tc.wantErr != nil {
				require.Error(t, err)
				assert.Contains(t, err.Error(), path)
				for _, s := range tc.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				assert.NotContains(t, err.Error(), secret)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ynab-cli", "init.json")
	_, _, err := config.Load(path)
	require.Error(t, err)
	assert.ErrorIs(t, err, fs.ErrNotExist)
	assert.Contains(t, err.Error(), "config file not found: "+path)
	assert.Contains(t, err.Error(), `"token": "your-personal-access-token"`)
	assert.Contains(t, err.Error(), "chmod 600 "+path)
}

func TestLoadPermissions(t *testing.T) {
	cases := []struct {
		mode     os.FileMode
		wantWarn bool
	}{
		{0o600, false},
		{0o400, false},
		{0o644, true},
		{0o640, true},
		{0o604, true},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%04o", tc.mode), func(t *testing.T) {
			path := writeConfig(t, `{"token": "`+secret+`"}`, tc.mode)
			cfg, warnings, err := config.Load(path)
			require.NoError(t, err)
			assert.Equal(t, secret, cfg.Token)
			if !tc.wantWarn {
				assert.Empty(t, warnings)
				return
			}
			require.Len(t, warnings, 1)
			assert.Contains(t, string(warnings[0]), "chmod 600 "+path)
			assert.Contains(t, string(warnings[0]), fmt.Sprintf("%04o", tc.mode))
		})
	}
}

func TestLoadWarnsEvenWhenInvalid(t *testing.T) {
	path := writeConfig(t, `{"plan": "last-used"}`, 0o644)
	_, warnings, err := config.Load(path)
	require.Error(t, err)
	require.Len(t, warnings, 1)
	assert.Contains(t, string(warnings[0]), "chmod 600 "+path)
}

func TestConfigStringHidesToken(t *testing.T) {
	cfg := config.Config{Token: secret, Plan: "last-used", DateFormat: "2006-01-02"}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		out := fmt.Sprintf(verb, cfg)
		assert.NotContains(t, out, secret, verb)
		assert.Contains(t, out, "last-used", verb)
	}
}
