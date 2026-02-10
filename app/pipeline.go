package main

import (
	"os"
	"os/exec"
	"strings"
)

// executePipeline runs multiple commands connected by pipes.
// Each segment's stdout is piped to the next segment's stdin.
func executePipeline(segments []string) {
	n := len(segments)
	cmds := make([]*exec.Cmd, n)

	for i, seg := range segments {
		seg = strings.TrimSpace(seg)
		tokens := parseArgs(seg)
		tokens, _ = extractRedirects(tokens) // strip redirects (not wired yet)
		name := tokens[0]
		args := tokens[1:]

		execPath, _ := findExecutable(name)
		cmd := exec.Command(execPath, args...)
		cmd.Args[0] = name
		cmd.Stderr = os.Stderr
		cmds[i] = cmd
	}

	// Create pipes between adjacent commands
	var pipeFiles []*os.File
	for i := 0; i < n-1; i++ {
		r, w, _ := os.Pipe()
		cmds[i].Stdout = w
		cmds[i+1].Stdin = r
		pipeFiles = append(pipeFiles, r, w)
	}

	// Last command writes to stdout
	cmds[n-1].Stdout = os.Stdout

	// Start all commands
	for _, cmd := range cmds {
		cmd.Start()
	}

	// Close pipe FDs in parent so EOF propagates when children exit
	for _, f := range pipeFiles {
		f.Close()
	}

	// Wait for all commands to finish
	for _, cmd := range cmds {
		cmd.Wait()
	}
}
