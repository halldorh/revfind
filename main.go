package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	fullPath := flag.Bool("f", false, "Display full paths instead of relative paths")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <pattern>\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nExamples:")
		fmt.Fprintln(os.Stderr, "  revfind 'config*'")
		fmt.Fprintln(os.Stderr, "  revfind -f 'src*'")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	pattern := flag.Arg(0)

	// Automatically append wildcard to pattern if not already present
	if !strings.HasSuffix(pattern, "*") {
		pattern = pattern + "*"
	}

	// Get the git repository root
	gitRoot, err := getGitRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: not in a git repository")
		os.Exit(1)
	}

	// Get current working directory for relative path conversion
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: cannot get current directory:", err)
		os.Exit(1)
	}

	// Resolve symlinks for consistent path handling
	realCwd, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		realCwd = cwd // Fallback to original if symlink resolution fails
	}

	// Search the entire git repository
	found := searchRepository(gitRoot, pattern)

	if len(found) == 0 {
		fmt.Fprintln(os.Stderr, "No matches found for pattern:", pattern)
		os.Exit(1)
	}

	for _, match := range found {
		if *fullPath {
			fmt.Println(match)
		} else {
			// Convert to relative path from current working directory
			relPath, err := filepath.Rel(realCwd, match)
			if err != nil {
				// If relative path fails, fall back to absolute
				fmt.Println(match)
			} else {
				fmt.Println(relPath)
			}
		}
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

// searchRepository searches for files/directories matching the pattern
// along the path from current directory up to git root
func searchRepository(repoRoot, pattern string) []string {
	var results []string

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return results
	}

	// Resolve symlinks for proper path comparison
	// Git returns the real path, so we need to compare against real paths
	realCwd, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		realCwd = cwd // Fallback to original if symlink resolution fails
	}

	realRepoRoot, err := filepath.EvalSymlinks(repoRoot)
	if err != nil {
		realRepoRoot = repoRoot // Fallback to original if symlink resolution fails
	}

	currentDir := realCwd

	for {
		// Search in current directory
		matches := findMatches(currentDir, pattern)
		results = append(results, matches...)

		// Check if we've reached the git root
		if currentDir == realRepoRoot {
			break
		}

		// Move to parent directory
		parentDir := filepath.Dir(currentDir)

		// Safety check: if parent is the same as current, we've hit filesystem root
		if parentDir == currentDir {
			break
		}

		// Check if parent is still within or at git root
		rel, err := filepath.Rel(realRepoRoot, parentDir)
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
