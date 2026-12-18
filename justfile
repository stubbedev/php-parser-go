# php-parser-go dev tasks.

# List all recipes with their descriptions.
default:
    @just --list

# Run every release gate in order: vet, lint, test, build.
check: vet lint test build

# Static analysis of every package with go vet.
vet:
    go vet ./...

# Lint every package; settings live in .golangci.yml.
lint:
    golangci-lint run

# Run the test suite for every package.
test:
    go test ./...

# Compile-check every package; the output is discarded.
build:
    go build -o /dev/null ./...

# Format every Go source in place with gofmt.
fmt:
    gofmt -w .

# Regenerate ast/nodes_generated.go from ast/gen/schema.go.
generate:
    go generate ./ast

# Install the PHP corpus the comparison tests and benchmarks read.
corpus:
    composer install --working-dir=testdata/corpus --no-interaction --no-progress --no-scripts

# Run the tests with the corpus installed, comparing with each PHP in PHP_TOKENIZERS (default: php).
compare: corpus
    go test ./...
