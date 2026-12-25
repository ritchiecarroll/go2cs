package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"sort"
	"time"

	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	defer f.Close()
	index, err := f.NewSheet("Sheet2")
	fmt.Println(index, err)
	f.SetCellValue("Sheet2", "A2", "Hello world.")
	f.SetCellValue("Sheet1", "B2", 100)
	f.SetActiveSheet(index)
	for r, row := range [][]any{{"Name", "Apple", "Orange"}, {"Small", 2, 3}, {"Normal", 5.5, 2}, {"Large", 6, 7}} {
		c, _ := excelize.CoordinatesToCellName(1, r+4)
		fmt.Println(c, f.SetSheetRow("Sheet1", c, &row))
	}
	f.SetCellValue("Sheet1", "F1", time.Date(2026, 12, 24, 12, 30, 0, 0, time.UTC))
	f.SetCellValue("Sheet1", "F2", true)
	f.SetCellFormula("Sheet1", "D5", "SUM(B5:C5)*2")
	st, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FF0000", Size: 14}, Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0EBF5"}, Pattern: 1}, Alignment: &excelize.Alignment{Horizontal: "center"}, NumFmt: 4, Border: []excelize.Border{{Type: "left", Color: "0000FF", Style: 3}}})
	fmt.Println(st, err, f.SetCellStyle("Sheet1", "A4", "C4", st), f.MergeCell("Sheet1", "H1", "J3"), f.SetColWidth("Sheet1", "A", "C", 20), f.SetRowHeight("Sheet1", 1, 30))
	fmt.Println(f.AddChart("Sheet1", "E8", &excelize.Chart{Type: excelize.Col3DClustered, Series: []excelize.ChartSeries{{Name: "Sheet1!$A$5", Categories: "Sheet1!$B$4:$C$4", Values: "Sheet1!$B$5:$C$5"}}, Title: excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: "Fruit"}}}}))
	fmt.Println(f.AddTable("Sheet1", &excelize.Table{Range: "A4:C7", Name: "T1", StyleName: "TableStyleMedium2"}))
	dv := excelize.NewDataValidation(true)
	dv.SetSqref("G1:G3")
	dv.SetDropList([]string{"1", "2"})
	fmt.Println(f.AddDataValidation("Sheet1", dv), f.AddComment("Sheet1", excelize.Comment{Cell: "A3", Author: "me", Text: "note"}), f.SetCellHyperLink("Sheet1", "A5", "https://x.y", "External"))
	for i, fm := range []string{"SUM(B5:C7)", "AVERAGE(B5:B7)", "IF(B5>1,\"y\",\"n\")", "VLOOKUP(\"Normal\",A5:C7,3,FALSE)", "CONCAT(A5,\"-\",A6)", "ROUND(PI(),4)", "TEXT(0.256,\"0.0%\")", "COUNTIF(B5:B7,\">3\")", "1/0", "LEFT(\"héllo\",2)&UPPER(\"x\")", "INDEX(A4:C7,2,3)", "DATE(2026,12,24)", "NOPE(1)", "PMT(0.05/12,60,-1000)", "MMULT({1,2;3,4},{1;1})", "NORM.DIST(1,0,1,TRUE)"} {
		c := fmt.Sprintf("K%d", i+1)
		f.SetCellFormula("Sheet1", c, fm)
		v, err := f.CalcCellValue("Sheet1", c)
		fmt.Println(fm, "=>", v, err)
	}
	sw, _ := f.NewStreamWriter("Sheet2")
	for r := 1; r <= 200; r++ {
		sw.SetRow(fmt.Sprint("A", r), []any{r, float64(r) / 3, fmt.Sprint("s", r%7), excelize.Cell{StyleID: st, Value: r * r}})
	}
	fmt.Println(sw.Flush(), f.SetDocProps(&excelize.DocProperties{Created: "2026-12-24T00:00:00Z", Modified: "2026-12-24T00:00:00Z", Title: "T"}))
	var buf bytes.Buffer
	fmt.Println(f.Write(&buf) == nil)
	z, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	var parts []string
	for _, zf := range z.File {
		r, _ := zf.Open()
		b, _ := io.ReadAll(r)
		if zf.Name == "[Content_Types].xml" { // written in the order of a map
			slices.Sort(b)
		}
		parts = append(parts, fmt.Sprintf("%s %d %x", zf.Name, len(b), sha256.Sum256(b)))
	}
	sort.Strings(parts)
	for _, p := range parts {
		fmt.Println(p)
	}
	g, err := excelize.OpenReader(&buf)
	fmt.Println(err, g.GetSheetList())
	rows, err := g.GetRows("Sheet1")
	for _, r := range rows {
		fmt.Printf("%q\n", r)
	}
	v, _ := g.GetCellValue("Sheet1", "F1")
	fm, _ := g.GetCellFormula("Sheet1", "D5")
	mc, _ := g.GetMergeCells("Sheet1")
	r2, _ := g.GetRows("Sheet2")
	cm, _ := g.GetComments("Sheet1")
	fmt.Println(v, fm, mc, len(r2), r2[199], cm[0].Text, g.RemoveRow("Sheet1", 5), g.InsertCols("Sheet1", "B", 1))
	v, _ = g.GetCellValue("Sheet1", "C5")
	fmt.Println(v, g.SetCellValue("Nope", "A1", 1), g.SetCellValue("Sheet1", "A", 1))
	_, err = excelize.OpenReader(bytes.NewReader([]byte("not a zip")))
	fmt.Println(err)
}
