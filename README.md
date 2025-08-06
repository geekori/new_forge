
# Pixel Forge

[![Build Status](https://img.shields.io/github/actions/workflow/status/user/pixel-forge/ci.yml?branch=main&style=for-the-badge)](https://github.com/user/pixel-forge/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/user/pixel-forge?style=for-the-badge)](https://goreportcard.com/report/github.com/user/pixel-forge)
[![Coverage Status](https://img.shields.io/codecov/c/github/user/pixel-forge?style=for-the-badge)](https://codecov.io/gh/user/pixel-forge)
[![Go.Dev](https://img.shields.io/badge/go.dev-reference-007d9c?style=for-the-badge&logo=go&logoColor=white)](https://pkg.go.dev/github.com/user/pixel-forge)
[![MIT License](https://img.shields.io/badge/license-MIT-blue?style=for-the-badge)](https://opensource.org/licenses/MIT)

**Pixel Forge** is a powerful Go library for image processing and manipulation. It provides a simple and expressive, chainable API to create, edit, and compose images. The library is built with a driver-based architecture, allowing you to seamlessly switch between different image processing engines like a native Go implementation or a wrapper around ImageMagick.

## Features

*   **Fluent & Expressive Interface:** Chain methods to apply multiple operations elegantly.
*   **Driver-Based Architecture:** Switch between processing engines without changing your code.
*   **Comprehensive Operations:** Includes resize, crop, rotate, flip, filters (grayscale, blur, sharpen), watermarking, and more.
*   **Format Support:** Read and write various image formats like JPEG, PNG, GIF, and BMP.
*   **Framework Agnostic:** Use it in any Go project, from web services to command-line tools.
*   **Extensible:** Easily add your own custom filters and operations.

## Installation

To install Pixel Forge, use `go get`:

```bash
go get -u github.com/your-username/pixel-forge
```

## Usage

Here is a quick example of how to resize an image and apply a grayscale filter.

```go
package main

import (
    "log"
    "github.com/your-username/pixel-forge/pkg/forge"
)

func main() {
    img, err := forge.Load("path/to/your/image.jpg")
    if err != nil {
        log.Fatalf("Failed to load image: %v", err)
    }

    // Chain operations
    err = img.Resize(800, 600).
        Grayscale().
        Sharpen(10).
        Save("path/to/output/processed-image.png")

    if err != nil {
        log.Fatalf("Failed to process and save image: %v", err)
    }

    log.Println("Image processed successfully!")
}
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
