package wrap

import (
	"fmt"
	"image"
)

// Boxes takes the address of variables whose types image/color declares, in a file that imports only image: each
// box spells color's class from the root, since `image` names image's class here.
func Boxes() {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	c := img.RGBAAt(0, 0)
	red := &c
	red.R = 7
	img.SetRGBA(1, 1, c)

	model := img.ColorModel()
	m := &model
	fmt.Println("model box:", (*m).Convert(c) == c)

	d := img.RGBAAt(1, 1)
	green := &d.G
	*green = 9
	fmt.Println("struct box:", c, d)

	palette := image.NewPaletted(img.Rect, nil).Palette
	p := &palette
	*p = append(*p, d)
	fmt.Println("slice box:", len(palette), palette[0] == d)
}
