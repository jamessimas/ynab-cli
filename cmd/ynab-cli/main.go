// Command ynab-cli is a fast terminal client for YNAB.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/config"
	"github.com/jamessimas/ynab-cli/internal/paths"
	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/ui"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `ynab-cli: a fast terminal client for YNAB

Usage:
  ynab-cli [flags]

Reads its config from $XDG_CONFIG_HOME/ynab-cli/init.json.

Flags:
  --version  print the version and exit
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses args and executes the command, returning the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ynab-cli", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	showVersion := fs.Bool("version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "ynab-cli %s\n", version)
		return 0
	}

	if fs.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	if err := runUI(ui.New(options())); err != nil {
		fmt.Fprintf(stderr, "ynab-cli: %v\n", err)
		return 1
	}
	return 0
}

// runUI runs the terminal UI until it quits. Tests replace it.
var runUI = func(m tea.Model) error {
	_, err := tea.NewProgram(m).Run()
	return err
}

// options loads the config, state and staged log for the UI. A failure is
// returned in Options.Err, which the UI shows on its error screen.
func options() ui.Options {
	var opts ui.Options
	opts.Err = func() error {
		cfgPath, err := paths.ConfigFile()
		if err != nil {
			return err
		}
		stateDir, err := paths.StateDir()
		if err != nil {
			return err
		}
		cacheDir, err := paths.CacheDir()
		if err != nil {
			return err
		}
		cfg, warnings, err := config.Load(cfgPath)
		for _, w := range warnings {
			opts.Warnings = append(opts.Warnings, string(w))
		}
		if err != nil {
			return err
		}
		if opts.State, err = state.Load(stateDir); err != nil {
			return err
		}
		if opts.Log, err = stage.LoadLog(stateDir); err != nil {
			return err
		}
		opts.Plan, opts.DateFormat = cfg.Plan, cfg.DateFormat
		opts.Backend = backend{client: ynab.New(cfg.Token), cacheDir: cacheDir, stateDir: stateDir}
		return nil
	}()
	return opts
}
