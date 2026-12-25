package main

import (
	"fmt"
	"image"
)

func main() {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	c := img.RGBAAt(0, 0)
	p := &c
	p.R = 7
	img.SetRGBA(1, 1, c)
	fmt.Println(c, img.RGBAAt(1, 1))

	model := img.ColorModel()
	m := &model
	fmt.Println((*m).Convert(c) == c)

	list := [2]*image.RGBA{img, img}
	d := list[0].RGBAAt(1, 1)
	q := &d.G
	*q = 9
	fmt.Println(d)

	pal := image.NewPaletted(img.Rect, nil).Palette
	r := &pal
	*r = append(*r, d)
	fmt.Println(len(pal), pal[0] == d)
}
