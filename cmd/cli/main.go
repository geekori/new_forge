
package main

import (
    "fmt"
    "log"

    "github.com/your-username/pixel-forge/pkg/forge"
)

// main is the entry point for the command-line application.
func main() {
    fmt.Println("Pixel Forge CLI - A tool for image manipulation.")

    // Example usage:
    img, err := forge.Load("assets/example.jpg")
    if err != nil {
        log.Fatalf("Could not load image: %v\n", err)
    }

    err = img.Grayscale().Save("output/example_gray.png")
    if err != nil {
        log.Fatalf("Could not process image: %v\n", err)
    }

    fmt.Println("Successfully processed example image.")
}
