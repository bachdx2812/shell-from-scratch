package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

// pipeSegment holds a parsed pipeline segment — either a builtin or external command.
type pipeSegment struct {
	name    string
	args    []string
	handler func([]string) // non-nil for builtins
}

// executePipeline runs multiple commands connected by pipes.
// Supports both external executables and shell builtins in any position.
func executePipeline(segments []string) {
	n := len(segments)

	// Parse each segment
	parsed := make([]pipeSegment, n)
	for i, seg := range segments {
		tokens := parseArgs(strings.TrimSpace(seg))
		name := tokens[0]
		args := tokens[1:]
		ps := pipeSegment{name: name, args: args}
		if h, ok := builtins[name]; ok {
			ps.handler = h
		}
		parsed[i] = ps
	}

	// Create pipes between adjacent commands
	type pipeEnds struct{ r, w *os.File }
	pipes := make([]pipeEnds, n-1)
	for i := 0; i < n-1; i++ {
		r, w, _ := os.Pipe()
		pipes[i] = pipeEnds{r, w}
	}

	// Capture originals before any goroutine can swap them
	origStdout := os.Stdout
	origStderr := os.Stderr

	var wg sync.WaitGroup
	var extCmds []*exec.Cmd

	for i, seg := range parsed {
		// Determine this segment's stdin/stdout pipe ends
		var stdinF, stdoutF *os.File
		if i > 0 {
			stdinF = pipes[i-1].r
		}
		if i < n-1 {
			stdoutF = pipes[i].w
		}

		if seg.handler != nil {
			// Builtin: run in goroutine with redirected os.Stdout/os.Stdin
			wg.Add(1)
			go func(handler func([]string), args []string, in, out *os.File) {
				defer wg.Done()
				prevStdout := os.Stdout
				prevStdin := os.Stdin
				if out != nil {
					os.Stdout = out
				}
				if in != nil {
					os.Stdin = in
				}
				handler(args)
				os.Stdout = prevStdout
				os.Stdin = prevStdin
				if out != nil {
					out.Close()
				}
				if in != nil {
					in.Close()
				}
			}(seg.handler, seg.args, stdinF, stdoutF)
		} else {
			// External: exec.Command
			execPath, _ := findExecutable(seg.name)
			cmd := exec.Command(execPath, seg.args...)
			cmd.Args[0] = seg.name
			cmd.Stderr = origStderr
			if stdinF != nil {
				cmd.Stdin = stdinF
			}
			if stdoutF != nil {
				cmd.Stdout = stdoutF
			} else {
				cmd.Stdout = origStdout
			}
			cmd.Start()
			extCmds = append(extCmds, cmd)
		}
	}

	// Close parent's copies of pipe FDs given to external commands.
	// Builtins close their own FDs in their goroutine.
	for i := 0; i < n-1; i++ {
		if parsed[i].handler == nil {
			pipes[i].w.Close() // write end given to external cmd i
		}
		if parsed[i+1].handler == nil {
			pipes[i].r.Close() // read end given to external cmd i+1
		}
	}

	// Wait for all goroutines and external commands
	wg.Wait()
	for _, cmd := range extCmds {
		cmd.Wait()
	}
}
