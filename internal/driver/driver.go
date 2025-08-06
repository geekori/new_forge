
package driver

import (
    "fmt"
    "image"
)

// ImageDriver defines the interface for image processing backends.
type ImageDriver interface {
    Load(path string) (image.Image, error)
    Save(img image.Image, path string) error
    Resize(img image.Image, width, height int) image.Image
    Crop(img image.Image, rect image.Rectangle) image.Image
    Rotate(img image.Image, angle float64) image.Image
}

// NewDriver returns a driver instance based on the name.
func NewDriver(name string) (ImageDriver, error) {
    switch name {
    case "native":
        return &NativeDriver{}, nil
    case "imagick":
        return &ImagickDriver{}, nil
    default:
        return nil, fmt.Errorf("unknown driver: %s", name)
    }
}
