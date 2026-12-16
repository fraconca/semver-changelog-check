// Command semver-changelog-check validates Semantic Versioning and
// Keep a Changelog discipline: version parsing and precedence, bump
// arithmetic, CHANGELOG.md structure and next-version suggestion.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fraconca/semver-changelog-check/internal/changelog"
	"github.com/fraconca/semver-changelog-check/internal/semver"
)

const version = "0.3.0"

func main() {
	// Invoked as svc-check, the short name means "check": svc-check alone
	// validates ./CHANGELOG.md, svc-check --json and svc-check path work
	// too, and every subcommand remains available.
	if filepath.Base(os.Args[0]) == "svc-check" {
		known := map[string]bool{"init": true, "check": true, "next": true, "release": true, "version": true, "compare": true, "bump": true, "update": true, "--version": true, "-version": true, "-h": true, "--help": true, "help": true}
		if len(os.Args) < 2 || !known[os.Args[1]] {
			os.Args = append([]string{os.Args[0], "check"}, os.Args[1:]...)
		}
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "check":
		err = runCheck(os.Args[2:])
	case "next":
		err = runNext(os.Args[2:])
	case "release":
		err = runRelease(os.Args[2:])
	case "version":
		err = runVersion(os.Args[2:])
	case "compare":
		err = runCompare(os.Args[2:])
	case "bump":
		err = runBump(os.Args[2:])
	case "update":
		os.Exit(runUpdate())
	case "--version", "-version":
		fmt.Println("semver-changelog-check v" + version)
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage: semver-changelog-check <command> [arguments]

Commands:
  init [path]             Create a starter CHANGELOG.md in Keep a Changelog format
  check [path]            Validate a CHANGELOG.md (default: CHANGELOG.md)
  next [path]             Suggest the next version from the Unreleased section
  release [path]          Move Unreleased into a dated release section
  version <v>             Validate and normalize a semantic version
  compare <a> <b>         Print -1, 0 or 1 by SemVer precedence
  update                  Update to the latest release
  bump <major|minor|patch> <v>
                          Print the next version after a bump

Flags for check/next:
  --json                  Print the result as JSON

Flags for release:
  --version <v>           Version to release (default: the next suggestion)
  --date YYYY-MM-DD       Release date (default: today)
  --dry-run               Print the result instead of writing the file

Examples:
  semver-changelog-check check
  semver-changelog-check next
  semver-changelog-check release --dry-run
  semver-changelog-check release --version 1.3.0 --date 2026-12-15
  semver-changelog-check version v1.2.3-rc.1+build.5
  semver-changelog-check compare 1.0.0-alpha 1.0.0
  semver-changelog-check bump minor 1.2.3
`)
}

func loadChangelog(args []string) (*changelog.Document, string, bool, error) {
	fs := flag.NewFlagSet("changelog", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the result as JSON")
	if err := fs.Parse(args); err != nil {
		return nil, "", false, err
	}
	path := "CHANGELOG.md"
	if fs.NArg() > 0 {
		path = fs.Arg(0)
	}
	content, err := readChangelog(path)
	if err != nil {
		return nil, path, *asJSON, err
	}
	return changelog.Parse(string(content)), path, *asJSON, nil
}

func runCheck(args []string) error {
	doc, path, asJSON, err := loadChangelog(args)
	if err != nil {
		return err
	}
	if asJSON {
		out := map[string]any{
			"path":     path,
			"valid":    len(doc.Problems) == 0,
			"releases": len(doc.Releases),
			"problems": doc.Problems,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return err
		}
	} else if len(doc.Problems) == 0 {
		fmt.Printf("%s: OK (%d release sections)\n", path, len(doc.Releases))
	} else {
		for _, p := range doc.Problems {
			fmt.Printf("%s: %s\n", path, p)
		}
	}
	if len(doc.Problems) > 0 {
		os.Exit(1)
	}
	return nil
}

func runNext(args []string) error {
	doc, path, asJSON, err := loadChangelog(args)
	if err != nil {
		return err
	}
	next, reason, ok := doc.SuggestNext()
	if asJSON {
		out := map[string]any{"path": path, "reason": reason}
		if ok {
			out["next"] = next.String()
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}
	if !ok {
		fmt.Printf("No next version to suggest: %s.\n", reason)
		return nil
	}
	fmt.Printf("%s (%s)\n", next, reason)
	return nil
}

func runVersion(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: semver-changelog-check version <v>")
	}
	v, err := semver.Parse(args[0])
	if err != nil {
		return err
	}
	fmt.Println(v)
	return nil
}

func runCompare(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: semver-changelog-check compare <a> <b>")
	}
	a, err := semver.Parse(args[0])
	if err != nil {
		return err
	}
	b, err := semver.Parse(args[1])
	if err != nil {
		return err
	}
	fmt.Println(semver.Compare(a, b))
	return nil
}

func runBump(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: semver-changelog-check bump <major|minor|patch> <v>")
	}
	v, err := semver.Parse(args[1])
	if err != nil {
		return err
	}
	next, err := v.Bump(args[0])
	if err != nil {
		return err
	}
	fmt.Println(next)
	return nil
}

func runRelease(args []string) error {
	fs := flag.NewFlagSet("release", flag.ContinueOnError)
	versionFlag := fs.String("version", "", "version to release (default: the next suggestion)")
	dateFlag := fs.String("date", time.Now().Format("2006-01-02"), "release date, YYYY-MM-DD")
	dryRun := fs.Bool("dry-run", false, "print the result instead of writing the file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	path := "CHANGELOG.md"
	if fs.NArg() > 0 {
		path = fs.Arg(0)
	}
	content, err := readChangelog(path)
	if err != nil {
		return err
	}

	var version semver.Version
	if *versionFlag != "" {
		version, err = semver.Parse(*versionFlag)
		if err != nil {
			return err
		}
	} else {
		suggested, reason, ok := changelog.Parse(string(content)).SuggestNext()
		if !ok {
			return fmt.Errorf("no version to release: %s; pass --version to choose one", reason)
		}
		version = suggested
		fmt.Fprintf(os.Stderr, "Releasing %s (%s)\n", version, reason)
	}

	promoted, err := changelog.PromoteUnreleased(string(content), version, *dateFlag)
	if err != nil {
		return err
	}
	if *dryRun {
		fmt.Print(promoted)
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(promoted), info.Mode().Perm()); err != nil {
		return err
	}
	fmt.Printf("%s: released %s on %s\n", path, version, *dateFlag)
	return nil
}

// readChangelog reads the changelog, turning a missing file into a
// message that says what to do next instead of a raw OS error.
func readChangelog(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no changelog found at %s\n\n"+
				"This directory does not have one yet, or you are not at the project root.\n"+
				"Create a starter file with:\n\n"+
				"  semver-changelog-check init\n\n"+
				"Or point at an existing file:\n\n"+
				"  semver-changelog-check check path/to/CHANGELOG.md", path)
		}
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}
	return content, nil
}

const starterChangelog = `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- First entry. Describe changes for humans, not machines.
`

func runInit(args []string) error {
	path := "CHANGELOG.md"
	if len(args) > 0 {
		path = args[0]
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists, refusing to overwrite it", path)
	}
	if err := os.WriteFile(path, []byte(starterChangelog), 0o644); err != nil {
		return fmt.Errorf("could not create %s: %w", path, err)
	}
	fmt.Printf("Created %s\n\nNext steps:\n  semver-changelog-check check\n  semver-changelog-check release --dry-run\n", path)
	return nil
}
