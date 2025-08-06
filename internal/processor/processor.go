
package processor

import (
    "fmt"
    "image"
    "github.com/your-username/pixel-forge/internal/driver"
)

// Processor handles the image manipulation logic.
type Processor struct {
    driver driver.ImageDriver
}

// New creates a new Processor with the default driver.
func New() (*Processor, error) {
    // In a real app, you would select the driver based on config.
    d, err := driver.NewDriver("native")
    if err != nil {
        return nil, err
    }
    return &Processor{driver: d}, nil
}

// Load uses the driver to load an image.
func (p *Processor) Load(path string) (image.Image, error) {
    return p.driver.Load(path)
}

// Save uses the driver to save an image.
func (p *Processor) Save(img image.Image, path string) error {
    return p.driver.Save(img, path)
}

// Resize uses the driver to resize an image.
func (p *Processor) Resize(img image.Image, width, height int) image.Image {
    return p.driver.Resize(img, width, height)
}

// ApplyFilter applies a named filter with optional parameters.
func (p *Processor) ApplyFilter(img image.Image, name string, params ...interface{}) image.Image {
    fmt.Printf("Applying filter '%s'\n", name)
    // Placeholder logic
    return img
}
