package main

import "os"

// redirect holds info about an output redirection (e.g. > file, 1> file).
type redirect struct {
	file   string // target file path
	stdout bool   // redirect stdout (> or 1>)
}

// extractRedirects scans tokens for redirection operators (>, 1>)
// and returns the remaining command tokens plus any redirections found.
func extractRedirects(tokens []string) ([]string, []redirect) {
	var remaining []string
	var redirects []redirect

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if (tok == ">" || tok == "1>") && i+1 < len(tokens) {
			redirects = append(redirects, redirect{file: tokens[i+1], stdout: true})
			i++ // skip the filename token
		} else {
			remaining = append(remaining, tok)
		}
	}
	return remaining, redirects
}

// applyRedirects opens redirect files and swaps os.Stdout as needed.
// Returns a cleanup function that restores original state and closes files.
func applyRedirects(redirects []redirect) (func(), error) {
	origStdout := os.Stdout
	var files []*os.File

	for _, r := range redirects {
		if r.stdout {
			f, err := os.Create(r.file)
			if err != nil {
				return nil, err
			}
			files = append(files, f)
			os.Stdout = f
		}
	}

	cleanup := func() {
		os.Stdout = origStdout
		for _, f := range files {
			f.Close()
		}
	}
	return cleanup, nil
}
