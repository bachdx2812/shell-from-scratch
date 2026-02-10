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

		if command == "exit" {
			os.Exit(0)
		} else if args, ok := strings.CutPrefix(command, "echo "); ok {
			fmt.Println(args)
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
