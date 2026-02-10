package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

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

		switch name {
		case "exit":
			os.Exit(0)
		case "echo":
			fmt.Println(args)
		case "type":
			if args == "echo" || args == "exit" || args == "type" {
				fmt.Printf("%s is a shell builtin\n", args)
			} else {
				fmt.Printf("%s: not found\n", args)
			}
		default:
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
