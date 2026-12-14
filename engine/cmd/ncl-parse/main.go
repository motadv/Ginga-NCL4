package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"ncl4/engine/config"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/parser"
	"ncl4/engine/shell/bundle"
)

func main() {
	logLevel := flag.String("log-level", "", config.LogLevelUsage)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: ncl-parse [--log-level level] <file.ncl> [file.ncl ...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	level, err := config.LogLevel(*logLevel, os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	exitCode := 0
	for _, path := range flag.Args() {
		if !validate(os.Stdout, path) {
			exitCode = 1
		}
	}
	os.Exit(exitCode)
}

func validate(w io.Writer, path string) (ok bool) {
	fmt.Fprintf(w, "=== %s\n", path)
	bundleDir, mainPath := filepath.Split(path)
	loc := bundle.At(bundleDir)
	ds, err := parser.Parse(func(name string) ([]byte, error) { return bundle.Read(loc, name) }, mainPath)
	if err != nil {
		slog.Error("bundle unreadable", "path", path, "err", err)
		fmt.Fprintf(w, "FAIL — %s\n\n", err)
		return false
	}

	var errs, warnings int
	for _, d := range ds {
		if d.Severity == diagnostic.Error {
			errs++
		} else {
			warnings++
		}
	}
	switch {
	case errs > 0:
		fmt.Fprintf(w, "FAIL — %d error(s), %d warning(s)\n", errs, warnings)
	case warnings > 0:
		fmt.Fprintf(w, "WARN — %d warning(s)\n", warnings)
	default:
		fmt.Fprintln(w, "PASS")
	}
	for _, d := range ds {
		d.Source = filepath.Join(bundleDir, d.Source)
		fmt.Fprintln(w, d)
	}
	fmt.Fprintln(w)
	return errs == 0
}
