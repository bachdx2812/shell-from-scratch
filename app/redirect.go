package main

import "os"

// redirect holds info about an output redirection.
type redirect struct {
	file   string // target file path
	stdout bool   // redirect stdout (>, 1>, >>, 1>>)
	stderr bool   // redirect stderr (2>)
	append bool   // append mode (>>) vs overwrite (>)
}

// extractRedirects scans tokens for redirection operators
// and returns the remaining command tokens plus any redirections found.
func extractRedirects(tokens []string) ([]string, []redirect) {
	var remaining []string
	var redirects []redirect

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		switch {
		case (tok == ">>" || tok == "1>>") && i+1 < len(tokens):
			redirects = append(redirects, redirect{file: tokens[i+1], stdout: true, append: true})
			i++
		case (tok == ">" || tok == "1>") && i+1 < len(tokens):
			redirects = append(redirects, redirect{file: tokens[i+1], stdout: true})
			i++
		case tok == "2>>" && i+1 < len(tokens):
			redirects = append(redirects, redirect{file: tokens[i+1], stderr: true, append: true})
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

// openRedirectFile opens a file for writing, using append or truncate mode.
func openRedirectFile(r redirect) (*os.File, error) {
	if r.append {
		return os.OpenFile(r.file, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	}
	return os.Create(r.file)
}

// applyRedirects opens redirect files and swaps os.Stdout/os.Stderr as needed.
// Returns a cleanup function that restores original state and closes files.
func applyRedirects(redirects []redirect) (func(), error) {
	origStdout := os.Stdout
	origStderr := os.Stderr
	var files []*os.File

	for _, r := range redirects {
		f, err := openRedirectFile(r)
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
