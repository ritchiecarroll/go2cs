// Identifiers outside ASCII, and identifiers that differ only by case or by an underscore.
package main

import "fmt"

type Größe struct{ Länge, breite int }
type 世界 struct{ 名前 string }
type Ω float64

func (g Größe) Fläche() int  { return g.Länge * g.breite }
func (w 世界) aisatsu() string { return "こんにちは " + w.名前 }
func résumé(naïve int) int   { return naïve + 1 }

var π = 3.14159
var _x, x_, x__, __x = 1, 2, 3, 4
var a, A = "lower", "upper"

const ñ = "ñ"

type point struct{ x, X int }

func value() int { return 1 }
func Value() int { return 2 }
func vAlue() int { return 3 }

func main() {
	café, cafe := 1, 2
	Δ := café - cafe
	αβγ := []string{"α", "β"}
	ȷ, ı := 1, 2
	p := point{1, 2}
	p.x, p.X = p.X, p.x
	var 数 = map[string]Ω{"オーム": 4.7}
	x1, X1, x_1, _x1 := 1, 2, 3, 4
	fmt.Println(Größe{2, 3}.Fläche(), 世界{"世界"}.aisatsu(), résumé(1), π, _x, x_, x__, __x, a, A, ñ, café, cafe, Δ, αβγ, ȷ+ı, p, 数, value(), Value(), vAlue(), x1, X1, x_1, _x1)
	fmt.Println(fmt.Sprintf("%T %T %T %+v", Größe{}, 世界{}, Ω(1), Größe{1, 2}))
}
