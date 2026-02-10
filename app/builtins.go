package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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

// saveHistory writes in-memory history to HISTFILE if set.
func saveHistory() {
	if histFile := os.Getenv("HISTFILE"); histFile != "" {
		historyWriteFile(histFile)
	}
}

// cmdExit saves history and terminates the shell with exit code 0.
func cmdExit(_ []string) {
	saveHistory()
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

// historyAppendedIdx tracks how many entries have been appended by history -a,
// so subsequent calls only append new commands.
var historyAppendedIdx int

// cmdHistory prints the command history with 1-based line numbers.
// Flags: -r <file> reads and appends file contents to history.
// If a numeric argument n is provided, only the last n entries are shown.
func cmdHistory(args []string) {
	if len(args) >= 2 {
		switch args[0] {
		case "-r":
			historyReadFile(args[1])
			return
		case "-w":
			historyWriteFile(args[1])
			return
		case "-a":
			historyAppendFile(args[1])
			return
		}
	}

	start := 0
	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil && n < len(commandHistory) {
			start = len(commandHistory) - n
		}
	}
	for i := start; i < len(commandHistory); i++ {
		fmt.Printf("%5d  %s\n", i+1, commandHistory[i])
	}
}

// historyAppendFile appends only new commands (since last -a call) to path.
func historyAppendFile(path string) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "history: %s\n", err)
		return
	}
	defer f.Close()

	for _, cmd := range commandHistory[historyAppendedIdx:] {
		fmt.Fprintln(f, cmd)
	}
	historyAppendedIdx = len(commandHistory)
}

// historyWriteFile writes all commandHistory entries to path, one per line, with a trailing newline.
func historyWriteFile(path string) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "history: %s\n", err)
		return
	}
	defer f.Close()

	for _, cmd := range commandHistory {
		fmt.Fprintln(f, cmd)
	}
}

// historyReadFile reads non-empty lines from path and appends them to commandHistory.
func historyReadFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "history: %s\n", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			commandHistory = append(commandHistory, line)
		}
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
