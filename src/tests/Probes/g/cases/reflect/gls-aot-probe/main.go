// Probe: the lazily built tables under Native AOT -- unicode's range tables and category/script maps, and internal/strconv's
// power-of-ten tables (through strconv), read after main starts. Output must equal Go's.
package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func main() {
	for _, r := range []rune{'A', 'Ä', 'ß', 'Σ', 'ж', '中', '٣', '😀'} {
		fmt.Printf("%q upper=%t lower=%t letter=%t digit=%t han=%t greek=%t fold=%q\n", r, unicode.IsUpper(r), unicode.IsLower(r),
			unicode.IsLetter(r), unicode.IsDigit(r), unicode.Is(unicode.Han, r), unicode.In(r, unicode.Greek), unicode.SimpleFold(r))
	}
	fmt.Println("categories", len(unicode.Categories), "scripts", len(unicode.Scripts), "properties", len(unicode.Properties))
	fmt.Println("Lu is Upper:", unicode.Categories["Lu"] == unicode.Upper, "R16 ranges:", len(unicode.Upper.R16))
	for _, s := range []string{"3.14159", "1e-300", "6.02214076e23", "1.7976931348623157e308", "5e-324", "0.1"} {
		f, err := strconv.ParseFloat(s, 64)
		fmt.Println(s, "->", strconv.FormatFloat(f, 'g', -1, 64), strconv.FormatFloat(f, 'e', 20, 64), err)
	}
	f32, _ := strconv.ParseFloat("3.4028235e38", 32)
	fmt.Println("float32", strconv.FormatFloat(f32, 'g', -1, 32))
}
