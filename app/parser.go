package main

import "strings"

// parseArgs splits a command line into tokens, respecting quoted strings and backslash escaping.
// Single quotes (') preserve all characters literally (no escape processing).
// Double quotes (") preserve whitespace and treat most characters literally.
// Backslash (\) outside quotes escapes the next character, treating it literally.
// Adjacent quoted and unquoted segments are concatenated into a single token.
func parseArgs(input string) []string {
	var args []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	hasContent := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		switch {
		// Backslash outside quotes: escape next character
		case ch == '\\' && !inSingleQuote && !inDoubleQuote:
			if i+1 < len(input) {
				i++
				current.WriteByte(input[i])
				hasContent = true
			}
		case ch == '\'' && !inDoubleQuote:
			inSingleQuote = !inSingleQuote
			hasContent = true
		case ch == '"' && !inSingleQuote:
			inDoubleQuote = !inDoubleQuote
			hasContent = true
		case ch == ' ' && !inSingleQuote && !inDoubleQuote:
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
