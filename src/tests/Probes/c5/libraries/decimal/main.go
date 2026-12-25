package main

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/shopspring/decimal"
)

func main() {
	price, err := decimal.NewFromString("136.02")
	if err != nil {
		panic(err)
	}
	quantity := decimal.NewFromInt(3)
	fee, _ := decimal.NewFromString(".035")
	taxRate, _ := decimal.NewFromString(".08875")
	subtotal := price.Mul(quantity)
	preTax := subtotal.Mul(fee.Add(decimal.NewFromFloat(1)))
	total := preTax.Mul(taxRate.Add(decimal.NewFromFloat(1)))
	fmt.Println("Subtotal:", subtotal, "Pre-tax:", preTax, "Taxes:", total.Sub(preTax), "Total:", total, "Tax rate:", total.Sub(preTax).Div(preTax))
	d := decimal.RequireFromString("-12345.6789")
	fmt.Println(d.Round(2), d.RoundBank(3), d.RoundUp(1), d.RoundDown(1), d.RoundCeil(0), d.RoundFloor(0), d.RoundCash(25), d.Truncate(1), d.Ceil(), d.Floor(), d.Abs(), d.Neg(), d.Sign(), d.Exponent(), d.Coefficient(), d.NumDigits())
	fmt.Println(d.StringFixed(6), d.StringFixedBank(1), d.StringScaled(-2), d.IntPart(), d.InexactFloat64(), d.Rat(), d.BigInt(), d.IsInteger())
	for _, s := range []string{"1e5", "1.23E-7", "+.5", "0x1", "1.2.3", "", "-", "1e999999999999", "00012.50", "1_000"} {
		v, err := decimal.NewFromString(s)
		fmt.Println(s, v, err)
	}
	for _, f := range []float64{0.1, 1e21, 123.456, -0.0, 1.0 / 3, math.MaxFloat64 / 1e290, 5e-324} {
		fmt.Println(decimal.NewFromFloat(f), decimal.NewFromFloatWithExponent(f, -4), decimal.NewFromFloat32(float32(f)))
	}
	a, b := decimal.RequireFromString("10"), decimal.RequireFromString("3")
	q, r := a.QuoRem(b, 5)
	fmt.Println(a.Div(b), a.DivRound(b, 3), q, r, a.Mod(b), a.Neg().Mod(b), a.Pow(b), a.Shift(-3), decimal.Max(a, b), decimal.Min(a, b), decimal.Sum(a, b, d), decimal.Avg(a, b, b))
	p, err := a.PowWithPrecision(decimal.RequireFromString("0.5"), 20)
	fmt.Println(p, err)
	ln, err := a.Ln(25)
	fmt.Println(ln, err)
	e, err := decimal.NewFromInt(1).ExpTaylor(30)
	fmt.Println(e, err)
	eh, _ := decimal.NewFromInt(2).ExpHullAbrham(20)
	fmt.Println(eh, decimal.NewFromFloat(1).Atan(), decimal.NewFromFloat(1).Sin(), decimal.NewFromFloat(1).Cos(), decimal.NewFromFloat(1).Tan())
	fmt.Println(a.Cmp(b), a.Equal(decimal.RequireFromString("10.00")), a == decimal.RequireFromString("10"), a.GreaterThan(b), a.LessThanOrEqual(b), decimal.Zero.IsZero())
	type T struct {
		A decimal.Decimal     `json:"a"`
		N decimal.NullDecimal `json:"n"`
	}
	j, err := json.Marshal(T{A: price})
	fmt.Println(string(j), err)
	decimal.MarshalJSONWithoutQuotes = true
	j, _ = json.Marshal([]decimal.Decimal{price, d})
	fmt.Println(string(j))
	var t T
	fmt.Println(json.Unmarshal([]byte(`{"a":1.50,"n":"2.5"}`), &t), t.A, t.N, json.Unmarshal([]byte(`{"a":"x"}`), &t))
	fmt.Println(t.A.Scan([]byte("7.7")), t.A, t.A.Scan(int64(8)), t.A, t.A.Scan(true))
	bin, _ := d.MarshalBinary()
	var back decimal.Decimal
	fmt.Println(bin, back.UnmarshalBinary(bin), back)
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		a.Div(decimal.Zero)
	}()
	fmt.Printf("%v %s %+v\n", d, d, decimal.NewNullDecimal(a))
}
