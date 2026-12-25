package main

import (
	"fmt"
	"math"
	"time"
)

const (
	KB = 1 << (10 * (iota + 1))
	MB
)

type Cents int64
type USD float64

const (
	TaxRate   = 0.0825
	Discount  = 0.15
	PerHour   = 45.50
	Cent      = 0.01
	Timeout   = 1.5 * 60
	SecPerDay = 24 * 60 * 60
	HalfLife  = SecPerDay / 2.0
)

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", int64(c)/100, int64(c)%100) }
func (c Cents) Mul(q int) Cents { return c * Cents(q) }

func main() {
	price := Cents(1999)
	total := price.Mul(3)
	tax := Cents(math.Round(float64(total) * TaxRate))
	fmt.Println(price, total, tax, total+tax)
	fmt.Printf("%v %d %s %8.2f\n", total, total, tax, float64(total)/100)
	fmt.Println(Cents(19.99*100), int(19.99*100), int64(1.1*1000), int(PerHour*8), Cents(PerHour*100))
	p := 19.99
	fmt.Println(int(p*100), int(math.Round(p*100)), p*3, p*100, 0.1+0.2, p*(1-Discount))
	var u USD = 10
	u *= 1 + TaxRate
	u -= u * Discount
	fmt.Println(u, u/3, USD(5)/2, 7/2, 7/2.0, -7/2, -7%3)
	fmt.Printf("%.2f %6.1f|%-8.3f|%+.1e %g\n", u, u, u, u, float32(0.1))
	d := 90 * time.Minute
	fmt.Println(d, d.Hours(), time.Duration(1.5*float64(time.Second)), 2*time.Hour+30*time.Second)
	fmt.Println(time.Duration(Timeout)*time.Second, time.Duration(0.25*1e9), time.Second/4, time.Duration(2.5*1000)*time.Millisecond)
	fmt.Println(KB, MB, HalfLife, SecPerDay*7, MB/KB, int(HalfLife))
	n := 3
	fmt.Println(time.Duration(n)*time.Second, time.Duration(float64(n)*0.5*float64(time.Second)))
	t := time.Date(2024, time.February, 28, 23, 30, 0, 0, time.UTC)
	fmt.Println(t.Add(d), t.AddDate(0, 0, 2).Format("2006-01-02 Mon"), t.Add(d).Sub(t), t.Weekday(), t.YearDay())
	fmt.Println(t.Format(time.RFC1123), t.Format("Jan 2, 2006 at 3:04pm (MST)"), t.Truncate(time.Hour).Format(time.Kitchen))
	pd, err := time.ParseDuration("1h15m30.5s")
	fmt.Println(pd, pd.Seconds(), err, pd.Round(time.Minute), pd.Truncate(time.Hour))
	_, err = time.Parse("2006-01-02", "2024-13-01")
	fmt.Println(err)
	c := 100.0
	f := c*9/5 + 32
	fmt.Println(f, (f-32)*5/9, math.Sqrt(2), math.MaxInt64, uint32(math.MaxUint32), math.Pi)
	fmt.Println(math.Inf(1), math.NaN(), -math.MaxFloat64, 1e6, 1e21, 123456789.0, 1e-7)
	var i8 int8 = 127
	i8++
	var u8 uint8 = 0
	u8--
	fmt.Println(i8, u8, 5.0/9, float32(1)/3, 1/3.0)
	amounts := []float64{10.10, 20.20, 30.30}
	sum := 0.0
	for _, a := range amounts {
		sum += a
	}
	fmt.Println(sum, sum == 60.6, math.Abs(sum-60.6) < Cent, len(amounts)*1.0)
}
