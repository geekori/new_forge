
#!/bin/bash
#
# A simple build script for the project.

echo "Building Pixel Forge..."
go build -v ./...
if [ $? -ne 0 ]; then
    echo "Build failed."
    exit 1
fi

echo "Running tests..."
go test -v ./...
if [ $? -ne 0 ]; then
    echo "Tests failed."
    exit 1
fi

echo "Build and tests completed successfully."
# Create a binary for the cli tool
go build -o build/pixel-forge-cli ./cmd/cli/
echo "CLI tool available at build/pixel-forge-cli"
