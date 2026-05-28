package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"strings"
	"syscall"
	"time"
)

type Command struct {
	TestPath string
	ReportName string
	ExitCode int
}

type RunnerConfig struct {
	Cmd string
	Args string
	GrepFlag string
}

func extractReportName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// buildCommands reads FILELIST env var and creates a Command per file
func buildCommands() []Command {
	var commands []Command
	testFiles := strings.Split(os.Getenv("FILELIST"), ",")
	for _, test := range testFiles {
		test = strings.TrimSpace(test)
		if len(test) > 0 {
			commands = append(commands, Command{
				TestPath: test,
				ReportName: extractReportName(test),
			})
		}
	}	
	return commands
}

func loadRunnerConfig() RunnerConfig {
	cfg := RunnerConfig{
		Cmd: os.Getenv("TEST_RUNNER_CMD"),
		Args: os.Getenv("TEST_RUNNER_ARGS"),
		GrepFlag: os.Getenv("TEST_RUNNER_GREP_FLAG"),
	}
	if cfg.Cmd == "" {
		cfg.Cmd = "npx"
	}
	if cfg.Args == "" {
		cfg.Args = "playwright test"
	}
	if cfg.GrepFlag == "" {
		cfg.GrepFlag = "--grep"
	}
	return cfg
}

func buildRunnerArgs(template string, file string) []string {
	parts := strings.Fields(template)
	for i, part := range parts {
		parts[i] = strings.ReplaceAll(part, "{file}", file)
	}
	return parts
}

// runCommand executes a single feature file using the configured test runne
// this runs inside a goroutine - one per feature file
func runCommand(cmd Command, runner RunnerConfig, wg *sync.WaitGroup, failedCh chan<- Command, index int) {
	defer wg.Done()

	args := buildRunnerArgs(runner.Args, cmd.TestPath)
	
	// Append tag filter if set
	if tag := os.Getenv("GREP_TAG"); tag != "" {
		args = append(args, runner.GrepFlag)
		args = append(args, strings.Fields(tag)...)
	}

	c := exec.Command(runner.Cmd, args...)
	c.Dir = "."
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	
	// stagger start times to avoid hammering the backend simultaneously
	time.Sleep(time.Duration(index*10) * time.Second)

	err := c.Run()
	if err != nil {
		exitCode := -1
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			}
		}
		cmd.ExitCode = exitCode
		failedCh <- cmd
	}
}

func main() {
	commandList := buildCommands()
	if len(commandList) == 0 {
		fmt.Println("No feature files found in FILELIST")
		os.Exit(0)
	}

	runner := loadRunnerConfig()

	var wg sync.WaitGroup
	failedCh := make(chan Command, len(commandList))

	for i, cmd := range commandList {
		wg.Add(1)
		go runCommand(cmd, runner, &wg, failedCh, i)
	}

	go func() {
		wg.Wait()
		close(failedCh)
	}()

	failedCount := 0
	for failed := range failedCh {
		fmt.Printf("FAILED: %s (exit code %d)\n", failed.ReportName, failed.ExitCode)
		failedCount++
	}
	
	fmt.Printf("\n%d of %d feature files failed\n", failedCount, len(commandList))
	if failedCount > 0 {
		os.Exit(1)
	}
}
