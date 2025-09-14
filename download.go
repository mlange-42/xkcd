package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"

	"golang.org/x/image/draw"
)

type downloader struct {
	URL       string
	Scale     int
	MaxWidth  int
	MaxHeight int
	Invert    bool
	Target    *os.File
}

func (d *downloader) Download() error {
	resp, err := http.Get(d.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download image: status code %d", resp.StatusCode)
	}

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		panic(err)
	}

	scale := d.Scale
	newHeight := img.Bounds().Dy() * scale / 100
	if newHeight > d.MaxHeight && d.MaxHeight > 0 {
		scale = d.MaxHeight * 100 / img.Bounds().Dy()
	}
	newWidth := img.Bounds().Dx() * scale / 100
	if newWidth > d.MaxWidth && d.MaxWidth > 0 {
		scale = d.MaxWidth * 100 / img.Bounds().Dx()
	}

	if scale != 100 {
		newWidth := img.Bounds().Dx() * scale / 100
		newHeight := img.Bounds().Dy() * scale / 100
		newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
		draw.CatmullRom.Scale(newImg, newImg.Bounds(), img, img.Bounds(), draw.Over, nil)
		img = newImg
	}

	if d.Invert {
		img = invertImage(img)
	}

	err = png.Encode(d.Target, img)
	if err != nil {
		return err
	}

	return nil
}

func invertImage(img image.Image) *image.RGBA {
	bounds := img.Bounds()
	inverted := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			inverted.Set(x, y, color.RGBA{
				R: uint8(255 - r>>8),
				G: uint8(255 - g>>8),
				B: uint8(255 - b>>8),
				A: uint8(a >> 8),
			})
		}
	}
	return inverted
}
