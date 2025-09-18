#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_message() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed or not in PATH"
        exit 1
    fi
    
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    print_message "Go version: $GO_VERSION"
}

run_tests() {
    print_message "Running tests..."
    if ! go test ./... -v; then
        print_error "Tests failed"
        exit 1
    fi
    print_message "All tests passed"
}

build_binary() {
    print_message "Building binary..."
    
    CGO_ENABLED=0
    GOOS=linux
    GOARCH=amd64
    
    if ! go build -ldflags="-w -s" -o bin/cherry-pick-manager ./cmd/cherry-pick-manager; then
        print_error "Build failed"
        exit 1
    fi
    
    print_message "Binary built successfully: bin/cherry-pick-manager"
}

build_docker() {
    print_message "Building Docker image..."
    
    if ! command -v docker &> /dev/null; then
        print_warning "Docker is not installed, skipping Docker build"
        return
    fi
    
    if ! docker build -t cherry-pick-manager:latest .; then
        print_error "Docker build failed"
        exit 1
    fi
    
    print_message "Docker image built successfully: cherry-pick-manager:latest"
}

clean() {
    print_message "Cleaning up..."
    rm -rf bin/
    print_message "Cleanup completed"
}

main() {
    print_message "Starting build process..."
    
    mkdir -p bin
    
    check_go
    
    if [ "$1" != "--skip-tests" ]; then
        run_tests
    else
        print_warning "Skipping tests"
    fi
    
    build_binary
    
    if [ "$1" != "--no-docker" ]; then
        build_docker
    else
        print_warning "Skipping Docker build"
    fi
    
    print_message "Build process completed successfully!"
}

case "${1:-}" in
    "clean")
        clean
        ;;
    "test")
        check_go
        run_tests
        ;;
    "binary")
        check_go
        build_binary
        ;;
    "docker")
        check_go
        build_docker
        ;;
    *)
        main "$@"
        ;;
esac
