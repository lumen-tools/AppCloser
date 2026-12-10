package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
)

// debugf writes diagnostics to stderr when AppCloser runs with --debug
// (or APPCLOSER_DEBUG=1), e.g. from a terminal.
var debugOn = os.Getenv("APPCLOSER_DEBUG") == "1"

func debugf(format string, args ...any) {
	if debugOn {
		log.Printf(format, args...)
	}
}

// logCrashes appends the report of a crash (panic) of this process to
// AppCloser-Cache/<name>-crash.log. The Windows programs have no console, so
// a crash otherwise ends the program without leaving any trace.
func logCrashes(name string) {
	dir := filepath.Join(dataDir(), "AppCloser-Cache")
	os.MkdirAll(dir, 0o755)
	f, err := os.OpenFile(filepath.Join(dir, name+"-crash.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	debug.SetCrashOutput(f, debug.CrashOptions{}) // keeps its own copy of f
	f.Close()
}
