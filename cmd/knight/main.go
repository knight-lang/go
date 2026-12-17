package main

import (
	"fmt"
	"os"
	"path"

	"github.com/knight-lang/go/pkg/knight"
)

// printAndExit prints out a format string and then exits with a nonzero exit status.
func printAndExit(fmtStr string, rest ...any) {
	fmt.Fprintf(os.Stderr, fmtStr, rest...)
	fmt.Fprint(os.Stderr, "\n")
	os.Exit(1)
}

// usage prints the usage and exits.
func usage() {
	printAndExit("usage: %s (-e 'expr' | -f file) ...", os.Args[0])
}

func main() {
	// We expect exactly three arguments: The program name, `-e`/`-f`, and the expression/filename.
	if len(os.Args) < 3 {
		usage()
	}

	flag := os.Args[1]
	arg := os.Args[2]

	var program string
	switch flag {
	case "-e":
		program = arg

	case "-f":
		knight.PrependUsePath(path.Dir(arg))
		programBytes, err := os.ReadFile(arg)
		if err != nil {
			printAndExit("[FATAL] Couldn't read file contents: %s", err)
		}

		program = string(programBytes)

	default:
		printAndExit("unknown flag %q", flag)
	}

	// Run the program; if there's a problem, print out the error and abort.
	if _, err := knight.ExecuteProgram(program, os.Args[3:]); err != nil {
		printAndExit("%s", err)
	}
}
