# AI Agent Development Guidelines for revfind

This document provides guidelines for AI agents and developers working on the revfind project.

## Project Overview

revfind is a Go utility that finds files and directories by glob pattern within Git repository boundaries. It was developed using AI assistance and follows modern Go development practices.

## Development Process

### Initial Development (AI-Assisted)

The project was initially developed with AI assistance following this process:

1. **Requirements Analysis**: AI analyzed the user requirements and clarified the scope
2. **Architecture Design**: AI designed the core functionality and data structures
3. **Implementation**: AI wrote the initial Go code with proper error handling
4. **Build System**: AI created a `justfile` for build automation
5. **Testing**: AI implemented comprehensive unit tests using Go's standard testing framework
6. **Documentation**: AI created README and agent documentation

### Key Architectural Decisions

- **Git Boundary Enforcement**: The tool only searches within Git repository boundaries for performance and security
- **Upward Search**: Searches from current directory upward to git root, not recursively through entire repository
- **Standard Go Patterns**: Uses idiomatic Go with proper error handling and testing
- **Build Automation**: Uses `just` for declarative build recipes

## Code Structure

```
revfind/
├── main.go           # Core application logic
├── main_test.go      # Comprehensive unit tests
├── justfile          # Build automation recipes
├── go.mod           # Go module definition
├── README.md        # User documentation
└── AGENTS.md        # This file - AI development guidelines
```

### Core Functions

- `main()`: Entry point, argument parsing, git root detection
- `getGitRoot()`: Detects Git repository root using `git rev-parse`
- `searchRepository()`: Initiates recursive search through repository
- `searchDir()`: Recursively searches directories (internal function)
- `findMatches()`: Finds files/directories matching glob pattern in a single directory

## Testing Strategy

### Test Categories

1. **Unit Tests**: Test individual functions in isolation
2. **Integration Tests**: Test end-to-end functionality
3. **Error Handling**: Test error conditions (non-git directories, invalid patterns)
4. **Edge Cases**: Test with temporary directories and files

### Test Infrastructure

- Uses temporary directories for isolated testing
- Creates mock Git repositories for testing
- Tests both success and failure scenarios
- Validates both file and directory matching

### Running Tests

```bash
# Run all tests
just test

# Run with verbose output
go test -v ./...

# Run specific test
go test -run TestFindMatches
```

## AI Agent Guidelines

### When Modifying Code

1. **Preserve Functionality**: Ensure all existing tests pass after changes
2. **Update Tests**: Add tests for new functionality
3. **Follow Patterns**: Maintain consistent code style and error handling
4. **Update Documentation**: Keep README and this file current

### Code Review Checklist

- [ ] All tests pass (`just test`)
- [ ] Code builds without warnings (`just build`)
- [ ] Follows Go idioms and conventions
- [ ] Includes appropriate error handling
- [ ] Has comprehensive test coverage
- [ ] Documentation is updated

### Common Patterns to Follow

#### Error Handling
```go
if err != nil {
    fmt.Fprintln(os.Stderr, "Error: descriptive message:", err)
    os.Exit(1)
}
```

#### Testing with Temporary Directories
```go
tempDir, err := os.MkdirTemp("", "test_prefix")
if err != nil {
    t.Fatalf("Failed to create temp dir: %v", err)
}
defer os.RemoveAll(tempDir)
```

#### Glob Pattern Matching
```go
matched, err := filepath.Match(pattern, filename)
if err != nil {
    // Handle invalid pattern
}
```

## Development Workflow

### Adding New Features

1. **Write Tests First**: Define expected behavior with tests
2. **Implement Feature**: Write the code to make tests pass
3. **Refactor**: Clean up code while maintaining test coverage
4. **Update Documentation**: Add usage examples and update this guide

### Bug Fixes

1. **Reproduce Issue**: Create a test that demonstrates the bug
2. **Fix Implementation**: Make the code pass the test
3. **Verify Fix**: Ensure all existing tests still pass
4. **Update Tests**: Keep regression test for the bug

### Performance Improvements

1. **Profile First**: Identify actual bottlenecks
2. **Optimize Carefully**: Ensure correctness is maintained
3. **Measure Impact**: Verify improvements with benchmarks
4. **Update Tests**: Add performance regression tests if needed

## File Organization

### main.go
- Entry point and argument validation
- Git repository detection
- Main search logic coordination

### main_test.go
- Unit tests for all public functions
- Integration tests for end-to-end functionality
- Test utilities and helpers

### justfile
- Build recipes for common tasks
- Cross-platform compatibility
- Standardized development workflow

## Communication Guidelines

When working with human developers:

1. **Explain Reasoning**: Document why architectural decisions were made
2. **Provide Context**: Include relevant background and constraints
3. **Suggest Alternatives**: Mention other approaches considered
4. **Ask Questions**: Clarify requirements when uncertain

## Future Enhancements

Potential areas for future development:

- **Performance**: Parallel directory traversal for large repositories
- **Features**: Additional pattern matching options (regex, case-insensitive)
- **Output**: JSON output format, colorized output
- **Configuration**: Config files for default behaviors
- **Integration**: Git hooks, editor integrations

## Lessons Learned

### What Worked Well
- Comprehensive test suite caught issues early
- Iterative development with frequent testing
- Clear separation of concerns in code structure
- Documentation during development process

### Areas for Improvement
- Could benefit from benchmarking for performance optimization
- More extensive edge case testing
- Integration with CI/CD pipelines
- Automated releases and versioning

## Contact

For questions about this project or AI development guidelines, refer to the main README or create an issue in the repository.