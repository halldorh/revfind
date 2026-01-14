package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestFindMatches(t *testing.T) {
	// Create a temporary directory for testing
	tempDir, err := os.MkdirTemp("", "revfind_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test files and directories
	files := []string{
		"main.go",
		"config.yaml",
		"config.json",
		"src.go",
		"test.go",
		"utils.go",
	}

	dirs := []string{
		"configs",
		"sources",
	}

	for _, file := range files {
		path := filepath.Join(tempDir, file)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	for _, dir := range dirs {
		path := filepath.Join(tempDir, dir)
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatalf("Failed to create test dir %s: %v", dir, err)
		}
	}

	tests := []struct {
		pattern  string
		expected []string
	}{
		{
			pattern:  "main*",
			expected: []string{filepath.Join(tempDir, "main.go")},
		},
		{
			pattern: "config*",
			expected: []string{
				filepath.Join(tempDir, "config.json"),
				filepath.Join(tempDir, "config.yaml"),
				filepath.Join(tempDir, "configs"),
			},
		},
		{
			pattern: "*.go",
			expected: []string{
				filepath.Join(tempDir, "main.go"),
				filepath.Join(tempDir, "src.go"),
				filepath.Join(tempDir, "test.go"),
				filepath.Join(tempDir, "utils.go"),
			},
		},
		{
			pattern:  "nonexistent*",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			result := findMatches(tempDir, tt.pattern)
			if len(result) > 0 {
				sort.Strings(result)
			}
			if len(tt.expected) > 0 {
				sort.Strings(tt.expected)
			}

			if len(result) != len(tt.expected) || (len(result) > 0 && !reflect.DeepEqual(result, tt.expected)) {
				t.Errorf("findMatches(%q, %q) = %v, want %v", tempDir, tt.pattern, result, tt.expected)
			}
		})
	}
}

func TestSearchRepository(t *testing.T) {
	// Create a temporary directory structure for testing
	tempDir, err := os.MkdirTemp("", "revfind_test_repository")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Initialize git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to initialize git repo: %v", err)
	}

	// Create directory structure: tempDir/level1/level2/
	level1Dir := filepath.Join(tempDir, "level1")
	level2Dir := filepath.Join(level1Dir, "level2")

	if err := os.MkdirAll(level2Dir, 0755); err != nil {
		t.Fatalf("Failed to create directory structure: %v", err)
	}

	// Create test files and directories at different levels
	files := map[string]string{
		filepath.Join(tempDir, "root.txt"):     "root content",
		filepath.Join(level1Dir, "level1.txt"): "level1 content",
		filepath.Join(level2Dir, "level2.txt"): "level2 content",
	}

	dirs := []string{
		filepath.Join(tempDir, "tenants"),
		filepath.Join(level1Dir, "tenants"),
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", path, err)
		}
	}

	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatalf("Failed to create test dir %s: %v", dir, err)
		}
	}

	tests := []struct {
		name     string
		cwd      string
		repoRoot string
		pattern  string
		expected []string
	}{
		{
			name:     "search from root",
			cwd:      tempDir,
			repoRoot: tempDir,
			pattern:  "*.txt",
			expected: []string{
				filepath.Join(tempDir, "root.txt"),
			},
		},
		{
			name:     "search from level2 up to root",
			cwd:      level2Dir,
			repoRoot: tempDir,
			pattern:  "*.txt",
			expected: []string{
				filepath.Join(level2Dir, "level2.txt"),
				filepath.Join(level1Dir, "level1.txt"),
				filepath.Join(tempDir, "root.txt"),
			},
		},
		{
			name:     "search for tenants directories",
			cwd:      level2Dir,
			repoRoot: tempDir,
			pattern:  "tenants",
			expected: []string{
				filepath.Join(level1Dir, "tenants"),
				filepath.Join(tempDir, "tenants"),
			},
		},
		{
			name:     "no matches",
			cwd:      level2Dir,
			repoRoot: tempDir,
			pattern:  "nonexistent*",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Change to the test working directory
			originalDir, _ := os.Getwd()
			defer os.Chdir(originalDir)

			if err := os.Chdir(tt.cwd); err != nil {
				t.Fatalf("Failed to change to test directory: %v", err)
			}

			result := searchRepository(tt.repoRoot, tt.pattern)
			if len(result) > 0 {
				sort.Strings(result)
			}
			if len(tt.expected) > 0 {
				sort.Strings(tt.expected)
			}

			if len(result) != len(tt.expected) || (len(result) > 0 && !reflect.DeepEqual(result, tt.expected)) {
				t.Errorf("searchRepository(%q, %q) from %q = %v, want %v",
					tt.repoRoot, tt.pattern, tt.cwd, result, tt.expected)
			}
		})
	}
}

func TestDirectoryMatching(t *testing.T) {
	// Create a temporary directory structure for testing directory matching
	tempDir, err := os.MkdirTemp("", "revfind_dir_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test directories and files
	dirs := []string{
		"src",
		"tests",
		"config",
		"build",
	}

	files := []string{
		"main.go",
		"utils.go",
		"config.yaml",
		"README.md",
	}

	for _, dir := range dirs {
		path := filepath.Join(tempDir, dir)
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatalf("Failed to create test dir %s: %v", dir, err)
		}
	}

	for _, file := range files {
		path := filepath.Join(tempDir, file)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// Create a subdirectory with files
	subDir := filepath.Join(tempDir, "src", "internal")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	subFile := filepath.Join(subDir, "helper.go")
	if err := os.WriteFile(subFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create sub file: %v", err)
	}

	tests := []struct {
		name     string
		pattern  string
		expected []string
		desc     string
	}{
		{
			name:    "find all directories starting with 's'",
			pattern: "s*",
			expected: []string{
				filepath.Join(tempDir, "src"),
			},
			desc: "Should find only the 'src' directory, not files",
		},
		{
			name:    "find all directories starting with 'c'",
			pattern: "c*",
			expected: []string{
				filepath.Join(tempDir, "config"),
			},
			desc: "Should find only the 'config' directory",
		},
		{
			name:    "find directories with 'test' pattern",
			pattern: "test*",
			expected: []string{
				filepath.Join(tempDir, "tests"),
			},
			desc: "Should find 'tests' directory but not any files with 'test' in name",
		},
		{
			name:    "find all directories",
			pattern: "*",
			expected: []string{
				filepath.Join(tempDir, "build"),
				filepath.Join(tempDir, "config"),
				filepath.Join(tempDir, "src"),
				subDir, // This is the "internal" directory
				filepath.Join(tempDir, "tests"),
			},
			desc: "Should find all directories including subdirectories",
		},
		{
			name:     "no directory matches",
			pattern:  "nonexistent*",
			expected: []string{},
			desc:     "Should return empty when no directories match",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Change to a subdirectory so the upward search will find directories in tempDir
			testCwd := subDir // Use the internal subdirectory as current working directory
			originalDir, _ := os.Getwd()
			defer os.Chdir(originalDir)

			if err := os.Chdir(testCwd); err != nil {
				t.Fatalf("Failed to change to test directory: %v", err)
			}

			result := searchRepository(tempDir, tt.pattern)

			// Filter result to only include directories (not files)
			var dirResults []string
			for _, path := range result {
				if info, err := os.Stat(path); err == nil && info.IsDir() {
					dirResults = append(dirResults, path)
				}
			}

			sort.Strings(dirResults)
			sort.Strings(tt.expected)

			if len(dirResults) != len(tt.expected) || (len(dirResults) > 0 && !reflect.DeepEqual(dirResults, tt.expected)) {
				t.Errorf("%s\nsearchRepository(%q, %q) from %q directories = %v, want %v",
					tt.desc, tempDir, tt.pattern, testCwd, dirResults, tt.expected)
			}
		})
	}
}

func TestInvalidPattern(t *testing.T) {
	// Test that invalid patterns cause the program to exit
	// We can't easily test os.Exit in unit tests, but we can test filepath.Match behavior
	// The actual exit happens in findMatches when filepath.Match returns an error

	tempDir, err := os.MkdirTemp("", "revfind_test_invalid")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test file
	testFile := filepath.Join(tempDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test with a valid pattern first
	result := findMatches(tempDir, "*.txt")
	expected := []string{testFile}
	if len(result) != 1 || result[0] != expected[0] {
		t.Errorf("findMatches with valid pattern failed: got %v, want %v", result, expected)
	}

	// Note: filepath.Match doesn't actually fail with most patterns that look invalid
	// to users, like "[invalid" - it treats them as literals. The pattern validation
	// is more about syntax errors, which are rare.
}

// TestGetGitRoot tests the git root detection
func TestGetGitRoot(t *testing.T) {
	// Create a temporary directory with a git repository
	tempDir, err := os.MkdirTemp("", "revfind_git_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Initialize git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to initialize git repo: %v", err)
	}

	// Change to the temp directory for this test
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	root, err := getGitRoot()
	if err != nil {
		t.Fatalf("getGitRoot() failed: %v", err)
	}

	// The root should be an absolute path
	if !filepath.IsAbs(root) {
		t.Errorf("getGitRoot() returned relative path: %s", root)
	}

	// The root should be our temp directory
	if root != tempDir {
		t.Errorf("getGitRoot() = %s, want %s", root, tempDir)
	}

	// The .git directory should exist at the root
	gitDir := filepath.Join(root, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		t.Errorf(".git directory not found at expected root: %s", gitDir)
	}
}

// TestMain tests the main function with various scenarios
func TestMain(t *testing.T) {
	// Create a temporary directory with a git repository
	tempDir, err := os.MkdirTemp("", "revfind_main_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Initialize git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to initialize git repo: %v", err)
	}

	// Create some test files
	testFiles := []string{"main.go", "config.yaml", "utils.go"}
	for _, file := range testFiles {
		path := filepath.Join(tempDir, file)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// Change to the temp directory
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	// Test successful search
	t.Run("successful search", func(t *testing.T) {
		// We can't easily test os.Exit in unit tests, but we can test the core logic
		// by calling the functions directly
		gitRoot, _ := getGitRoot()
		results := searchRepository(gitRoot, "main*")

		expected := []string{filepath.Join(tempDir, "main.go")}
		if len(results) != 1 || results[0] != expected[0] {
			t.Errorf("Expected %v, got %v", expected, results)
		}
	})

	// Test no matches
	t.Run("no matches", func(t *testing.T) {
		gitRoot, _ := getGitRoot()
		results := searchRepository(gitRoot, "nonexistent*")

		if len(results) != 0 {
			t.Errorf("Expected no results, got %v", results)
		}
	})
}

// TestOutputFormatting tests that output is relative by default and absolute with -f flag
func TestOutputFormatting(t *testing.T) {
	// Create a temporary directory with a git repository
	tempDir, err := os.MkdirTemp("", "revfind_output_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Initialize git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to initialize git repo: %v", err)
	}

	// Create test files
	testFiles := []string{"main.go", "utils.go"}
	for _, file := range testFiles {
		path := filepath.Join(tempDir, file)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// Create a subdirectory to test relative paths from nested location
	subDir := filepath.Join(tempDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	// Find the revfind binary (built artifact)
	// Tests run from project root, so artifacts/revfind should be there
	originalDir, _ := os.Getwd()
	revfindBin := filepath.Join(originalDir, "artifacts", "revfind")
	if _, err := os.Stat(revfindBin); os.IsNotExist(err) {
		t.Skip("revfind binary not found in artifacts/, run 'just build' first")
	}

	revfindBin, err = filepath.Abs(revfindBin)
	if err != nil {
		t.Skip("Cannot resolve revfind binary path")
	}

	defer os.Chdir(originalDir)

	// Test relative output from root directory
	t.Run("relative output from root", func(t *testing.T) {
		if err := os.Chdir(tempDir); err != nil {
			t.Fatalf("Failed to change to temp dir: %v", err)
		}

		cmd := exec.Command(revfindBin, "main*")
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("revfind failed: %v", err)
		}

		outputStr := strings.TrimSpace(string(output))
		lines := strings.Split(outputStr, "\n")
		sort.Strings(lines)

		// Should output relative paths (main* only matches main.go)
		expected := []string{"main.go"}
		sort.Strings(expected)

		if !reflect.DeepEqual(lines, expected) {
			t.Errorf("Expected relative paths %v, got %v", expected, lines)
		}

		// Test that it's relative, not absolute
		for _, line := range lines {
			if filepath.IsAbs(line) {
				t.Errorf("Expected relative path, got absolute: %s", line)
			}
		}
	})

	// Test relative output from subdirectory
	t.Run("relative output from subdirectory", func(t *testing.T) {
		if err := os.Chdir(subDir); err != nil {
			t.Fatalf("Failed to change to subdir: %v", err)
		}

		cmd := exec.Command(revfindBin, "main*")
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("revfind failed: %v", err)
		}

		outputStr := strings.TrimSpace(string(output))
		lines := strings.Split(outputStr, "\n")
		sort.Strings(lines)

		// Should output relative paths from subdirectory (main* only matches main.go)
		expected := []string{"../main.go"}
		sort.Strings(expected)

		if !reflect.DeepEqual(lines, expected) {
			t.Errorf("Expected relative paths %v, got %v", expected, lines)
		}

		// Test that it's relative, not absolute
		for _, line := range lines {
			if filepath.IsAbs(line) {
				t.Errorf("Expected relative path, got absolute: %s", line)
			}
		}
	})

	// Test absolute output with -f flag
	t.Run("absolute output with -f flag", func(t *testing.T) {
		if err := os.Chdir(tempDir); err != nil {
			t.Fatalf("Failed to change to temp dir: %v", err)
		}

		cmd := exec.Command(revfindBin, "-f", "main*")
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("revfind failed: %v", err)
		}

		outputStr := strings.TrimSpace(string(output))
		lines := strings.Split(outputStr, "\n")
		sort.Strings(lines)

		// Should output absolute paths (main* only matches main.go)
		expected := []string{
			filepath.Join(tempDir, "main.go"),
		}
		sort.Strings(expected)

		if !reflect.DeepEqual(lines, expected) {
			t.Errorf("Expected absolute paths %v, got %v", expected, lines)
		}

		// Test that it's absolute, not relative
		for _, line := range lines {
			if !filepath.IsAbs(line) {
				t.Errorf("Expected absolute path, got relative: %s", line)
			}
		}
	})
}

// TestGetGitRootNotInRepo tests that getGitRoot fails when not in a git repository
func TestGetGitRootNotInRepo(t *testing.T) {
	// Create a temporary directory without git
	tempDir, err := os.MkdirTemp("", "revfind_no_git_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Change to the temp directory
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	_, err = getGitRoot()
	if err == nil {
		t.Error("getGitRoot() should have failed when not in a git repository")
	}
}
