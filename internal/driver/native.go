
package driver

import (
    "image"
    "image/jpeg"
    "image/png"
    "os"
    "path/filepath"
    "golang.org/x/image/draw"
    "errors"
)

// NativeDriver uses Go's standard library for image processing.
type NativeDriver struct{}

// Load loads an image using native Go libraries.
func (d *NativeDriver) Load(path string) (image.Image, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    img, _, err := image.Decode(file)
    return img, err
}

// Save saves an image using native Go libraries.
func (d *NativeDriver) Save(img image.Image, path string) error {
    file, err := os.Create(path)
    if err != nil {
        return err
    }
    defer file.Close()

    ext := filepath.Ext(path)
    switch ext {
    case ".jpg", ".jpeg":
        return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
    case ".png":
        return png.Encode(file, img)
    default:
        return errors.New("unsupported format for native driver: " + ext)
    }
}

// Resize resizes an image using a high-quality resampler.
func (d *NativeDriver) Resize(img image.Image, width, height int) image.Image {
    dst := image.NewRGBA(image.Rect(0, 0, width, height))
    // Using CatmullRom for good quality.
    draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
    return dst
}

// Crop is a placeholder.
func (d *NativeDriver) Crop(img image.Image, rect image.Rectangle) image.Image {
    // Placeholder for crop implementation.
    return img
}

// Rotate is a placeholder.
func (d *NativeDriver) Rotate(img image.Image, angle float64) image.Image {
    // Placeholder for rotate implementation.
    return img
}
