package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/disintegration/imaging"
	"github.com/fogleman/gg"
	"golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

func sum(name string, im image.Image) {
	b := im.Bounds()
	n := image.NewNRGBA(b)
	draw.Draw(n, b, im, b.Min, draw.Src)
	fmt.Printf("%s %v %T %x\n", name, b, im, sha256.Sum256(n.Pix))
}

func main() {
	src := image.NewNRGBA(image.Rect(0, 0, 97, 61))
	for y := range 61 {
		for x := range 97 {
			src.SetNRGBA(x, y, color.NRGBA{uint8(x * 255 / 96), uint8(y * 255 / 60), uint8((x * y) % 256), uint8(255 - x%50)})
		}
	}
	for name, f := range map[string]imaging.ResampleFilter{} {
		_, _ = name, f
	}
	sum("lanczos", imaging.Resize(src, 40, 0, imaging.Lanczos))
	sum("cubic", imaging.Resize(src, 200, 100, imaging.CatmullRom))
	sum("nearest", imaging.Resize(src, 33, 33, imaging.NearestNeighbor))
	sum("fit", imaging.Fit(src, 50, 50, imaging.MitchellNetravali))
	sum("fill", imaging.Fill(src, 50, 50, imaging.Center, imaging.Box))
	sum("crop", imaging.CropAnchor(src, 30, 20, imaging.BottomRight))
	sum("blur", imaging.Blur(src, 1.7))
	sum("sharpen", imaging.Sharpen(src, 0.5))
	sum("gamma", imaging.AdjustGamma(src, 0.75))
	sum("contrast", imaging.AdjustContrast(src, 20))
	sum("saturation", imaging.AdjustSaturation(src, -30))
	sum("sigmoid", imaging.AdjustSigmoid(src, 0.5, 3))
	sum("gray", imaging.Grayscale(imaging.Invert(src)))
	sum("rotate", imaging.Rotate(src, 33.3, color.NRGBA{1, 2, 3, 200}))
	sum("flip", imaging.FlipH(imaging.Rotate90(src)))
	sum("overlay", imaging.Overlay(src, imaging.New(20, 20, color.Black), image.Pt(5, 5), 0.4))
	sum("convolve", imaging.Convolve3x3(src, [9]float64{-1, -1, 0, -1, 1, 1, 0, 1, 1}, nil))
	h := imaging.Histogram(src)
	fmt.Println(h[:4])
	for _, q := range []int{10, 75, 100} {
		var b bytes.Buffer
		jpeg.Encode(&b, src, &jpeg.Options{Quality: q})
		im, err := jpeg.Decode(&b)
		fmt.Println(q, err)
		sum("jpeg", im)
	}
	var b bytes.Buffer
	png.Encode(&b, src)
	fmt.Printf("png %d %x\n", b.Len(), sha256.Sum256(b.Bytes()))
	b.Reset()
	gif.Encode(&b, src, &gif.Options{NumColors: 16})
	fmt.Printf("gif %d %x\n", b.Len(), sha256.Sum256(b.Bytes()))
	b.Reset()
	bmp.Encode(&b, src)
	im, err := bmp.Decode(&b)
	fmt.Println(err)
	sum("bmp", im)
	b.Reset()
	tiff.Encode(&b, src, &tiff.Options{Compression: tiff.Deflate, Predictor: true})
	im, err = tiff.Decode(&b)
	fmt.Println(err)
	sum("tiff", im)
	_, err = webp.Decode(bytes.NewReader([]byte("RIFFxxxxWEBPVP8 ")))
	fmt.Println(err)
	dst := image.NewRGBA(image.Rect(0, 0, 64, 64))
	xdraw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), xdraw.Over, nil)
	sum("bilinear", dst)
	dc := gg.NewContext(200, 200)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	dc.DrawCircle(100, 100, 60)
	dc.SetRGBA(0.2, 0.4, 0.8, 0.7)
	dc.FillPreserve()
	dc.SetLineWidth(3.5)
	dc.SetRGB(0, 0, 0)
	dc.Stroke()
	dc.MoveTo(10, 10)
	dc.CubicTo(50, 190, 150, 10, 190, 190)
	dc.SetDash(8, 4)
	dc.Stroke()
	dc.RotateAbout(math.Pi/7, 100, 100)
	dc.DrawRoundedRectangle(70, 80, 60, 40, 9)
	g := gg.NewLinearGradient(70, 80, 130, 120)
	g.AddColorStop(0, color.RGBA{255, 0, 0, 255})
	g.AddColorStop(1, color.RGBA{0, 0, 255, 128})
	dc.SetFillStyle(g)
	dc.Fill()
	ft, err := opentype.Parse(goregular.TTF)
	face, err2 := opentype.NewFace(ft, &opentype.FaceOptions{Size: 24, DPI: 72})
	fmt.Println(err, err2)
	dc.SetFontFace(face)
	w, hh := dc.MeasureString("Gopher é")
	fmt.Println(w, hh)
	dc.SetRGB(0, 0.3, 0)
	dc.DrawStringAnchored("Gopher é", 100, 100, 0.5, 0.5)
	sum("gg", dc.Image())
}
