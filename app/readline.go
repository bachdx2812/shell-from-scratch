package main

import (
	"fmt"
	"io"
	"os"
	"sort"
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
	var lastWasTab bool
	histIdx := len(commandHistory) // one past the end = "new line"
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
			lastWasTab = false
		case '\t':
			input := string(buf)
			matches := collectMatches(input)
			switch {
			case len(matches) == 1:
				extra := matches[0][len(input):] + " "
				fmt.Print(extra)
				buf = []byte(matches[0] + " ")
			case len(matches) > 1:
				lcp := longestCommonPrefix(matches)
				if len(lcp) > len(input) {
					// Partial completion to LCP
					extra := lcp[len(input):]
					fmt.Print(extra)
					buf = []byte(lcp)
				} else if !lastWasTab {
					fmt.Print("\a") // first TAB, no further prefix — bell
				} else {
					// second TAB — show sorted matches, redisplay prompt
					sort.Strings(matches)
					fmt.Print("\r\n")
					fmt.Print(strings.Join(matches, "  "))
					fmt.Print("\r\n$ ")
					fmt.Print(input)
				}
			default:
				fmt.Print("\a") // no matches — bell
			}
			lastWasTab = true
			continue // skip resetting lastWasTab below
		case 27: // ESC — start of escape sequence
			seq := make([]byte, 2)
			os.Stdin.Read(seq)
			if seq[0] == '[' {
				switch seq[1] {
				case 'A': // Up arrow — recall older history entry
					if histIdx > 0 {
						histIdx--
						for range buf {
							fmt.Print("\b \b")
						}
						buf = []byte(commandHistory[histIdx])
						fmt.Print(string(buf))
					}
				case 'B': // Down arrow — recall newer history entry
					if histIdx < len(commandHistory)-1 {
						histIdx++
						for range buf {
							fmt.Print("\b \b")
						}
						buf = []byte(commandHistory[histIdx])
						fmt.Print(string(buf))
					}
				}
			}
			lastWasTab = false
		default:
			if b[0] >= 32 { // printable characters only
				buf = append(buf, b[0])
				os.Stdout.Write(b)
			}
			lastWasTab = false
		}
	}
}

// collectMatches returns all builtin and PATH executable names matching the given prefix.
func collectMatches(prefix string) []string {
	if prefix == "" {
		return nil
	}

	seen := make(map[string]bool)

	// Matching builtins
	for name := range builtins {
		if strings.HasPrefix(name, prefix) {
			seen[name] = true
		}
	}

	// Matching executables from PATH
	for dir := range strings.SplitSeq(os.Getenv("PATH"), ":") {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if seen[name] || !strings.HasPrefix(name, prefix) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			if info.Mode()&0111 != 0 {
				seen[name] = true
			}
		}
	}

	result := make([]string, 0, len(seen))
	for name := range seen {
		result = append(result, name)
	}
	return result
}

// longestCommonPrefix returns the longest string that is a prefix of all given strings.
func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]
	for _, s := range strs[1:] {
		for !strings.HasPrefix(s, prefix) {
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix
}

