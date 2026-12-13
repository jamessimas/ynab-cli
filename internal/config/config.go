// Package config loads and validates the user's init.json.
//
// Error and warning messages are written for the user to read. They never
// include the token.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// Defaults applied when a key is absent or empty.
const (
	DefaultPlan       = "last-used"
	DefaultDateFormat = "2006-01-02"
)

// groupOrOtherAccess masks the permission bits for group (0o070) and other (0o007).
const groupOrOtherAccess fs.FileMode = 0o077

// Example is a minimal valid init.json, shown when the file is missing.
const Example = `{
  "token": "your-personal-access-token",
  "plan": "last-used",
  "date_format": "2006-01-02"
}`

// Config is the contents of init.json.
type Config struct {
	Token      string `json:"token"`
	Plan       string `json:"plan"`
	DateFormat string `json:"date_format"`
}

// String hides the token so a Config is safe to print or log.
func (c Config) String() string {
	return fmt.Sprintf("Config{Token: <redacted>, Plan: %q, DateFormat: %q}", c.Plan, c.DateFormat)
}

// GoString hides the token from %#v as well.
func (c Config) GoString() string { return c.String() }

// Warning is a non-fatal problem with the config file, meant for the user.
type Warning string

// Load reads and validates the config file at path. Defaults are applied for
// missing optional keys. A missing file returns an error that matches
// fs.ErrNotExist. Warnings are returned even when the contents are invalid.
func Load(path string) (Config, []Warning, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil, notFoundError{path}
	}
	if err != nil {
		return Config{}, nil, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	var warnings []Warning
	info, err := f.Stat()
	if err != nil {
		return Config{}, nil, fmt.Errorf("stat config file %s: %w", path, err)
	}
	perm := info.Mode().Perm()
	if perm&groupOrOtherAccess != 0 {
		warnings = append(warnings, Warning(fmt.Sprintf(
			"config file %s is readable by other users (mode %04o); run: chmod 600 %s",
			path, perm, path)))
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return Config{}, nil, fmt.Errorf("read config file %s: %w", path, err)
	}
	cfg, err := parse(data)
	if err != nil {
		return Config{}, warnings, fmt.Errorf("config file %s: %w", path, err)
	}
	return cfg, warnings, nil
}

// notFoundError explains how to create the missing config file.
type notFoundError struct{ path string }

func (e notFoundError) Error() string {
	return fmt.Sprintf("config file not found: %s\nCreate it with contents like:\n%s\nthen run: chmod 600 %s",
		e.path, Example, e.path)
}

func (e notFoundError) Unwrap() error { return fs.ErrNotExist }

func parse(data []byte) (Config, error) {
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, decodeError(data, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Config{}, fmt.Errorf("invalid JSON at line %d: unexpected data after the closing }",
			lineAt(data, dec.InputOffset()))
	}

	if strings.TrimSpace(cfg.Token) == "" {
		return Config{}, errors.New(`"token" is required: set it to your YNAB personal access token`)
	}
	if cfg.Plan == "" {
		cfg.Plan = DefaultPlan
	}
	if cfg.DateFormat == "" {
		cfg.DateFormat = DefaultDateFormat
	}
	return cfg, nil
}

// decodeError turns a json decode error into a user-facing message. It does
// not echo values from the file, so the token cannot leak.
func decodeError(data []byte, err error) error {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.Is(err, io.EOF):
		return errors.New("file is empty; expected a JSON object")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("invalid JSON: file ends before the object is closed")
	case errors.As(err, &syntaxErr):
		return fmt.Errorf("invalid JSON at line %d: %s", lineAt(data, syntaxErr.Offset), syntaxErr.Error())
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return fmt.Errorf("invalid JSON at line %d: expected an object, got %s",
				lineAt(data, typeErr.Offset), typeErr.Value)
		}
		return fmt.Errorf("invalid JSON at line %d: %q must be a string, got %s",
			lineAt(data, typeErr.Offset), typeErr.Field, typeErr.Value)
	}
	if key, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return fmt.Errorf("unknown key %s; allowed keys are \"token\", \"plan\" and \"date_format\"", key)
	}
	return fmt.Errorf("invalid JSON: %w", err)
}

// lineAt returns the 1-based line number of the byte at offset.
func lineAt(data []byte, offset int64) int {
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	return bytes.Count(data[:offset], []byte("\n")) + 1
}
