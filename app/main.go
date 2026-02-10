package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var builtins map[string]func(args string)

func init() {
	builtins = map[string]func(args string){
		"exit": cmdExit,
		"echo": cmdEcho,
		"type": cmdType,
	}
}

func cmdExit(_ string) {
	os.Exit(0)
}

func cmdEcho(args string) {
	fmt.Println(args)
}

func cmdType(args string) {
	if _, ok := builtins[args]; ok {
		fmt.Printf("%s is a shell builtin\n", args)
	} else if path, found := findExecutable(args); found {
		fmt.Printf("%s is %s\n", args, path)
	} else {
		fmt.Printf("%s: not found\n", args)
	}
}

// findExecutable searches PATH directories for an executable file with the given name.
func findExecutable(name string) (string, bool) {
	pathEnv := os.Getenv("PATH")
	for dir := range strings.SplitSeq(pathEnv, ":") {
		full := filepath.Join(dir, name)
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		if info.Mode()&0111 != 0 {
			return full, true
		}
	}
	return "", false
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")

		command, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		command = strings.TrimSpace(command)
		name, args, _ := strings.Cut(command, " ")

		if handler, ok := builtins[name]; ok {
			handler(args)
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
