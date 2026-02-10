package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// findExecutable searches each directory in PATH for an executable file matching name.
// Returns the full path and true if found, or empty string and false otherwise.
// Skips files that exist but lack execute permissions (user/group/other).
func findExecutable(name string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	for dir := range strings.SplitSeq(pathEnv, ":") {
		full := filepath.Join(dir, name)
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		// Check if any execute bit is set (owner, group, or other)
		if info.Mode()&0111 != 0 {
			return full, true
		}
	}
	return "", false
}

// runExternal searches PATH for the command and executes it with the given arguments.
// Returns true if the executable was found and run, false otherwise.
func runExternal(name string, args []string) bool {
	execPath, found := findExecutable(name)
	if !found {
		return false
	}
	cmd := exec.Command(execPath, args...)
	cmd.Args[0] = name
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
	return true
}

func main() {
	// Load history from HISTFILE if set
	if histFile := os.Getenv("HISTFILE"); histFile != "" {
		historyReadFile(histFile)
		historyAppendedIdx = len(commandHistory)
	}

	// REPL: Read-Eval-Print Loop
	for {
		// Read user input with raw terminal mode (supports tab completion)
		command, err := readLine()
		if err != nil {
			break
		}

		command = strings.TrimSpace(command)
		if command == "" {
			continue
		}

		// Record command in history
		commandHistory = append(commandHistory, command)

		// Check for pipeline (|)
		segments := splitPipeline(command)
		if len(segments) > 1 {
			executePipeline(segments)
			continue
		}

		tokens := parseArgs(command)
		if len(tokens) == 0 {
			continue
		}

		// Extract redirections (>, 1>) before dispatching
		tokens, redirects := extractRedirects(tokens)
		cleanup, err := applyRedirects(redirects)
		if err != nil {
			fmt.Fprintf(os.Stderr, "redirect error: %s\n", err)
			continue
		}

		name := tokens[0]
		args := tokens[1:]

		// Dispatch to builtin handler, external executable, or report unknown command
		if handler, ok := builtins[name]; ok {
			handler(args)
		} else if runExternal(name, args) {
			// executed successfully
		} else {
			fmt.Fprintf(os.Stderr, "%s: command not found\n", command)
		}

		cleanup()
	}

	saveHistory()
}
