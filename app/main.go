package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// builtins maps command names to their handler functions.
// Initialized in init() to avoid circular reference with cmdType.
var builtins map[string]func(args []string)

func init() {
	builtins = map[string]func(args []string){
		"exit": cmdExit,
		"echo": cmdEcho,
		"type": cmdType,
		"pwd":  cmdPwd,
		"cd":   cmdCd,
	}
}

// cmdExit terminates the shell with exit code 0.
func cmdExit(_ []string) {
	os.Exit(0)
}

// cmdEcho prints the provided arguments to stdout, separated by spaces.
func cmdEcho(args []string) {
	fmt.Println(strings.Join(args, " "))
}

// cmdPwd prints the current working directory.
func cmdPwd(_ []string) {
	dir, _ := os.Getwd()
	fmt.Println(dir)
}

// cmdCd changes the current working directory.
// Supports absolute paths, relative paths, and ~ for home directory.
func cmdCd(args []string) {
	dir := ""
	if len(args) > 0 {
		dir = args[0]
	}
	if dir == "~" {
		dir = os.Getenv("HOME")
	}
	if err := os.Chdir(dir); err != nil {
		fmt.Printf("cd: %s: No such file or directory\n", dir)
	}
}

// cmdType identifies whether a command is a builtin or an external executable.
// Priority: builtin > executable in PATH > not found.
func cmdType(args []string) {
	name := args[0]
	if _, ok := builtins[name]; ok {
		fmt.Printf("%s is a shell builtin\n", name)
	} else if path, found := findExecutable(name); found {
		fmt.Printf("%s is %s\n", name, path)
	} else {
		fmt.Printf("%s: not found\n", name)
	}
}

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

// parseArgs splits a command line into tokens, respecting single-quoted strings.
// Single quotes preserve all characters literally and prevent word splitting.
// Adjacent quoted and unquoted segments are concatenated into a single token.
func parseArgs(input string) []string {
	var args []string
	var current strings.Builder
	inSingleQuote := false
	hasContent := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		switch {
		case ch == '\'' && !inSingleQuote:
			inSingleQuote = true
			hasContent = true
		case ch == '\'' && inSingleQuote:
			inSingleQuote = false
		case ch == ' ' && !inSingleQuote:
			if hasContent {
				args = append(args, current.String())
				current.Reset()
				hasContent = false
			}
		default:
			current.WriteByte(ch)
			hasContent = true
		}
	}

	if hasContent {
		args = append(args, current.String())
	}
	return args
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// REPL: Read-Eval-Print Loop
	for {
		fmt.Print("$ ")

		// Read user input until newline; break on EOF (Ctrl+D)
		command, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		command = strings.TrimSpace(command)
		tokens := parseArgs(command)
		if len(tokens) == 0 {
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
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
