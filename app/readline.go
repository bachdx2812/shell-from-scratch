package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// readLine reads a line of input in raw terminal mode, supporting tab completion
// for builtin commands. Returns the trimmed input or an error on EOF/Ctrl+D.
func readLine() (string, error) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	fmt.Print("$ ")

	var buf []byte
	b := make([]byte, 1)

	for {
		_, err := os.Stdin.Read(b)
		if err != nil {
			return "", err
		}

		switch b[0] {
		case '\r', '\n':
			fmt.Print("\r\n")
			return string(buf), nil
		case 4: // Ctrl+D
			return "", io.EOF
		case 127, 8: // Backspace / Ctrl+H
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				fmt.Print("\b \b")
			}
		case '\t':
			input := string(buf)
			if completed := autocompleteBuiltin(input); completed != input {
				extra := completed[len(input):]
				fmt.Print(extra)
				buf = []byte(completed)
			} else {
				fmt.Print("\a") // bell — no valid completion
			}
		case 27: // ESC — consume escape sequences (arrow keys, etc.)
			discard := make([]byte, 2)
			os.Stdin.Read(discard)
		default:
			if b[0] >= 32 { // printable characters only
				buf = append(buf, b[0])
				os.Stdout.Write(b)
			}
		}
	}
}

// autocompleteBuiltin returns the completed command with trailing space if
// exactly one builtin matches the given prefix, otherwise returns input unchanged.
func autocompleteBuiltin(input string) string {
	if input == "" {
		return input
	}
	var matches []string
	for name := range builtins {
		if strings.HasPrefix(name, input) {
			matches = append(matches, name)
		}
	}
	if len(matches) == 1 {
		return matches[0] + " "
	}
	return input
}
