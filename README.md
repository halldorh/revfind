# revfind

A fast Go utility that finds files and directories by glob pattern within a Git repository.

## Features

- **Git-aware**: Only searches within the current Git repository boundaries
- **Upward search**: Searches from current directory upward to git root
- **Glob patterns**: Supports standard Go glob patterns (`*`, `?`, `[...]`)
- **Fast**: Written in Go with efficient directory traversal
- **Cross-platform**: Works on Linux, macOS, and Windows

## Installation

### Pre-built binaries

Download the latest release from the [releases page](https://github.com/yourusername/revfind/releases).

### Build from source

```bash
# Clone the repository
git clone https://github.com/yourusername/revfind.git
cd revfind

# Build using just (recommended)
just build

# Or build with Go directly
go build -o revfind .
```

### Install to system

```bash
# Install to $GOPATH/bin
just install

# Or manually
go install .
```

## Usage

```bash
revfind <pattern>
```

### Examples

```bash
# Find all Go files
revfind "*.go"

# Find files starting with "config"
revfind "config*"

# Find all files with "test" in the name
revfind "*test*"

# Find directories starting with "src"
revfind "src*"

# Find all YAML files
revfind "*.yaml"
```

### Pattern Syntax

revfind uses Go's `filepath.Match` for pattern matching:

- `*` matches any sequence of characters (excluding path separators)
- `?` matches any single character
- `[...]` matches any character in the set

## Requirements

- Go 1.19+ (for building from source)
- Must be run within a Git repository

## Development

### Prerequisites

- Go 1.19+
- [just](https://github.com/casey/just) (optional, for build automation)

### Building and Testing

```bash
# Build
just build

# Run tests
just test

# Build optimized release binary
just release

# Clean build artifacts
just clean
```

### Running Tests

```bash
# Run all tests
just test

# Run tests with verbose output
go test -v ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Changelog

### v1.0.0
- Initial release
- Basic glob pattern search within Git repositories
- Recursive directory traversal
- Comprehensive test suite
