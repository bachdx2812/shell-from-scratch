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
	fmt.Print("$ ")

	// Capture the user's command in the "command" variable
	command, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		fmt.Println("Error reading command:", err)
		return
	}

	command = strings.TrimSpace(command)

	// Echo the command back to the user
	fmt.Printf("%s: command not found\n", command)
}
