package main

import (
	"crypto/md5"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	fmt.Println("donnez un pseudo")
	var pseudo string
	fmt.Scanln(&pseudo)
	const imageSize = 300
	const gridCount = 5
	cellSize := imageSize / gridCount

	hash := md5.Sum([]byte(pseudo))

	img := image.NewRGBA(image.Rect(0, 0, imageSize, imageSize))

	mainColor := color.RGBA{R: hash[0], G: hash[1], B: hash[2], A: 255}

	bgColor := color.RGBA{R: 240, G: 240, B: 240, A: 255}

	for x := 0; x < imageSize; x++ {
		for y := 0; y < imageSize; y++ {
			img.Set(x, y, bgColor)
		}
	}

	for col := 0; col < 3; col++ {
		for row := 0; row < 5; row++ {

			if hash[col*5+row]%2 == 0 {

				for i := col * cellSize; i < (col+1)*cellSize; i++ {
					for j := row * cellSize; j < (row+1)*cellSize; j++ {

						img.Set(i, j, mainColor)

						img.Set(imageSize-i-1, j, mainColor)
					}
				}
			}
		}
	}

	f, _ := os.Create("identicon.png")
	defer f.Close()
	png.Encode(f, img)
}
