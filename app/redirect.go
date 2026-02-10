package main

import "os"

// redirect holds info about an output redirection (e.g. > file, 1> file, 2> file).
type redirect struct {
	file   string // target file path
	stdout bool   // redirect stdout (> or 1>)
	stderr bool   // redirect stderr (2>)
}

// extractRedirects scans tokens for redirection operators (>, 1>, 2>)
// and returns the remaining command tokens plus any redirections found.
func extractRedirects(tokens []string) ([]string, []redirect) {
	var remaining []string
	var redirects []redirect

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		switch {
		case (tok == ">" || tok == "1>") && i+1 < len(tokens):
			redirects = append(redirects, redirect{file: tokens[i+1], stdout: true})
			i++
		case tok == "2>" && i+1 < len(tokens):
			redirects = append(redirects, redirect{file: tokens[i+1], stderr: true})
			i++
		default:
			remaining = append(remaining, tok)
		}
	}
	return remaining, redirects
}

// applyRedirects opens redirect files and swaps os.Stdout/os.Stderr as needed.
// Returns a cleanup function that restores original state and closes files.
func applyRedirects(redirects []redirect) (func(), error) {
	origStdout := os.Stdout
	origStderr := os.Stderr
	var files []*os.File

	for _, r := range redirects {
		f, err := os.Create(r.file)
		if err != nil {
			return nil, err
		}
		files = append(files, f)

		if r.stdout {
			os.Stdout = f
		}
		if r.stderr {
			os.Stderr = f
		}
	}

	cleanup := func() {
		os.Stdout = origStdout
		os.Stderr = origStderr
		for _, f := range files {
			f.Close()
		}
	}
	return cleanup, nil
}
