package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/goregular"
)

func main() {
	at := time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)
	for _, compress := range []bool{false, true} {
		pdf := fpdf.New("P", "mm", "A4", "")
		pdf.SetCompression(compress)
		pdf.SetCreationDate(at)
		pdf.SetModificationDate(at)
		pdf.SetCatalogSort(true)
		pdf.SetTitle("T é", true)
		pdf.SetHeaderFunc(func() {
			pdf.SetFont("Arial", "B", 15)
			pdf.CellFormat(30, 10, "Title", "1", 0, "C", false, 0, "")
			pdf.Ln(20)
		})
		pdf.SetFooterFunc(func() {
			pdf.SetY(-15)
			pdf.SetFont("Arial", "I", 8)
			pdf.CellFormat(0, 10, fmt.Sprintf("Page %d/{nb}", pdf.PageNo()), "", 0, "C", false, 0, "")
		})
		pdf.AliasNbPages("")
		pdf.AddPage()
		pdf.SetFont("Times", "", 12)
		for i := 1; i <= 40; i++ {
			pdf.CellFormat(0, 10, fmt.Sprintf("Printing line number %d", i), "", 1, "", false, 0, "")
		}
		pdf.MultiCell(80, 5, strings.Repeat("Lorem ipsum dolor sit amet. ", 20), "LR", "J", false)
		pdf.SetDrawColor(200, 10, 10)
		pdf.SetFillColor(10, 200, 10)
		pdf.SetLineWidth(0.7)
		pdf.Circle(100, 100, 30, "FD")
		pdf.Polygon([]fpdf.PointType{{X: 10, Y: 10}, {X: 50, Y: 20}, {X: 30, Y: 60}}, "D")
		pdf.CurveBezierCubic(10, 100, 40, 10, 80, 200, 120, 90, "D")
		pdf.LinearGradient(20, 150, 50, 30, 255, 0, 0, 0, 0, 255, 0, 0, 1, 1)
		pdf.AddUTF8FontFromBytes("go", "", goregular.TTF)
		pdf.SetFont("go", "", 14)
		pdf.Text(20, 200, "Üñí Ελλ Кир")
		fmt.Println(pdf.GetStringWidth("Üñí"), pdf.PageCount(), pdf.SplitText("a b c d e f g h i j k l m n o p", 20))
		pdf.Bookmark("B1", 0, -1)
		pdf.LinkString(10, 10, 20, 5, "http://x.y")
		pdf.TransformBegin()
		pdf.TransformRotate(30, 60, 60)
		pdf.Rect(50, 50, 20, 10, "D")
		pdf.TransformEnd()
		var b bytes.Buffer
		err := pdf.Output(&b)
		fmt.Printf("%v %d %x\n", err, b.Len(), sha256.Sum256(b.Bytes()))
	}
	bad := fpdf.New("P", "mm", "A4", "")
	bad.SetFont("NoSuch", "", 1)
	bad.AddPage()
	fmt.Println(bad.Error(), bad.Ok())
}
