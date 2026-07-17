package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

func cropCircle(src image.Image, mode string) *image.RGBA {
	bounds := src.Bounds()

	width := bounds.Dx()
	height := bounds.Dy()

	dst := image.NewRGBA(image.Rect(0, 0, width, height))

	// Center of the image
	cx := 0
	cy := 0

	if mode == "centered" {
		cx = width / 2
		cy = height / 2
	}

	if mode == "top-left" {
		min := min(width, height)
		middle := min / 2
		cx = middle
		cy = middle
	}
	if mode == "top-right" {
		min := min(width, height)
		middle := min / 2
		cx = width - middle
		cy = middle
	}
	if mode == "bot-left" {
		min := min(width, height)
		middle := min / 2
		cx = middle
		cy = height - middle
	}

	// Use the smaller dimension as circle diameter
	radius := width
	if height < width {
		radius = height
	}
	radius /= 2

	r2 := radius * radius

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {

			dx := x - cx
			dy := y - cy

			// Inside circle?
			if dx*dx+dy*dy <= r2 {
				dst.Set(x, y, src.At(
					x+bounds.Min.X,
					y+bounds.Min.Y,
				))
			} else {
				// Transparent pixel
				dst.Set(x, y, color.RGBA{
					R: 0,
					G: 0,
					B: 0,
					A: 0,
				})
			}
		}
	}

	return dst
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: circlecrop <input-image> <output-png> <round-crop-target>")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]
	mode := os.Args[3]

	// Open input image
	input, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("cannot open input image: %v", err)
	}
	defer input.Close()

	src, _, err := image.Decode(input)
	if err != nil {
		log.Fatal(err)
	}

	result := cropCircle(src, mode)

	output, err := os.Create(outputPath)
	if err != nil {
		log.Fatal(err)
	}
	defer output.Close()

	// PNG keeps alpha channel
	err = png.Encode(output, result)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Created %v", output)
}
