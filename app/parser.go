package main

import "strings"

// Characters that backslash can escape inside double quotes
const doubleQuoteEscapable = "\\\"$`\n"

// splitPipeline splits a command line on unquoted '|' characters into segments.
func splitPipeline(input string) []string {
	var segments []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		switch {
		case ch == '\\' && !inSingleQuote:
			current.WriteByte(ch)
			if i+1 < len(input) {
				i++
				current.WriteByte(input[i])
			}
		case ch == '\'' && !inDoubleQuote:
			inSingleQuote = !inSingleQuote
			current.WriteByte(ch)
		case ch == '"' && !inSingleQuote:
			inDoubleQuote = !inDoubleQuote
			current.WriteByte(ch)
		case ch == '|' && !inSingleQuote && !inDoubleQuote:
			segments = append(segments, current.String())
			current.Reset()
		default:
			current.WriteByte(ch)
		}
	}
	segments = append(segments, current.String())
	return segments
}

// parseArgs splits a command line into tokens, respecting quoted strings and backslash escaping.
// Single quotes (') preserve all characters literally (no escape processing).
// Double quotes (") preserve whitespace; backslash only escapes \, ", $, `, and newline.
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
		case ch == '\\' && !inSingleQuote:
			hasContent = true
			i = handleBackslash(input, i, inDoubleQuote, &current)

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

// handleBackslash processes a backslash at position i and writes the result to current.
// Outside double quotes: always escapes the next character.
// Inside double quotes: only escapes characters in doubleQuoteEscapable, otherwise keeps the backslash.
// Returns the updated index.
func handleBackslash(input string, i int, inDoubleQuote bool, current *strings.Builder) int {
	if i+1 >= len(input) {
		return i
	}

	next := input[i+1]

	if !inDoubleQuote || strings.ContainsRune(doubleQuoteEscapable, rune(next)) {
		// Escape: consume backslash, write next char literally
		current.WriteByte(next)
		return i + 1
	}

	// Inside double quotes with non-escapable char: keep the backslash
	current.WriteByte('\\')
	return i
}
