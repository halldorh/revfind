package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: revfind <pattern>")
		fmt.Fprintln(os.Stderr, "Example: revfind 'config*' or revfind 'src*'")
		os.Exit(1)
	}

	pattern := os.Args[1]

	// Get the git repository root
	gitRoot, err := getGitRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: not in a git repository")
		os.Exit(1)
	}

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: cannot get current directory:", err)
		os.Exit(1)
	}

	// Search from current directory up to git root
	found := searchUpwards(cwd, gitRoot, pattern)

	if len(found) == 0 {
		fmt.Fprintln(os.Stderr, "No matches found for pattern:", pattern)
		os.Exit(1)
	}

	for _, match := range found {
		fmt.Println(match)
	}
}

// getGitRoot returns the root directory of the current git repository
func getGitRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// searchUpwards searches for files/directories matching the pattern
// starting from startDir and going up to (and including) stopDir
func searchUpwards(startDir, stopDir, pattern string) []string {
	var results []string
	currentDir := startDir

	for {
		// Search in current directory
		matches := findMatches(currentDir, pattern)
		results = append(results, matches...)

		// Check if we've reached the git root
		if currentDir == stopDir {
			break
		}

		// Move to parent directory
		parentDir := filepath.Dir(currentDir)

		// Safety check: if parent is the same as current, we've hit filesystem root
		if parentDir == currentDir {
			break
		}

		// Check if parent is still within or at git root
		// (handles edge case where startDir might be outside gitRoot somehow)
		rel, err := filepath.Rel(stopDir, parentDir)
		if err != nil || strings.HasPrefix(rel, "..") {
			break
		}

		currentDir = parentDir
	}

	return results
}

// findMatches finds all files/directories in dir matching the glob pattern
func findMatches(dir, pattern string) []string {
	var results []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return results
	}

	for _, entry := range entries {
		name := entry.Name()
		matched, err := filepath.Match(pattern, name)
		if err != nil {
			// Invalid pattern
			fmt.Fprintln(os.Stderr, "Error: invalid pattern:", err)
			os.Exit(1)
		}
		if matched {
			results = append(results, filepath.Join(dir, name))
		}
	}

	return results
}
