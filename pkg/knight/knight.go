package knight

import (
	"fmt"
	"os"
	"strings"
)

// usePaths is a list of directories that the `USE` will search if given a relative path. If a file
// isn't found in any of these paths, then `USE` results in an error.
//
// This is initially populated in this file's `init` function to the env var `KNIGHTLIB` (which is
// colon-separated), and can be prepended to via `PrependUsePath`.
var usePaths []string

// Evaluate parses source as Knight code, and then executes it. Any errors that occur when parsing
// or executing the code are returned.
func Evaluate(source string) (Value, error) {
	parser := NewParser(source)

	value, err := parser.NextValue()
	if err != nil {
		return nil, fmt.Errorf("parse error: %v", err)
	}

	result, err := value.Execute()
	if err != nil {
		return nil, fmt.Errorf("runtime error: %v", err)
	}

	return result, nil
}

// Adds a directory to the list of directories that `USE` searches when trying to load files.
func PrependUsePath(path string)  {
	usePaths = append([]string{path}, usePaths...)
}

func init() {
	knightLib := os.Getenv("KNIGHTLIB")
	if knightLib != "" {
		usePaths = strings.Split(knightLib, ":")
	}
}

