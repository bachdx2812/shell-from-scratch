package main

import (
	"fmt"
	"os"
	"strings"
)

// builtins maps command names to their handler functions.
// Initialized in init() to avoid circular reference with cmdType.
var builtins map[string]func(args []string)

func init() {
	builtins = map[string]func(args []string){
		"exit":    cmdExit,
		"echo":    cmdEcho,
		"type":    cmdType,
		"pwd":     cmdPwd,
		"cd":      cmdCd,
		"history": cmdHistory,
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

// commandHistory stores all executed commands for the history builtin.
var commandHistory []string

// cmdHistory prints the command history with 1-based line numbers.
func cmdHistory(_ []string) {
	for i, cmd := range commandHistory {
		fmt.Printf("%5d  %s\n", i+1, cmd)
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
