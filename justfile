# Default recipe: build the project
default: build

# Build the revfind binary
build:
    go build -o artifacts/revfind .

# Build with optimizations (smaller binary)
release:
    go build -ldflags="-s -w" -o artifacts/revfind .

# Run tests
test:
    go test -v ./...

# Clean build artifacts
clean:
    rm -rf artifacts/

# Install to $GOPATH/bin
install:
    go install .

# Run the program with arguments
run *ARGS:
    go run . {{ARGS}}
