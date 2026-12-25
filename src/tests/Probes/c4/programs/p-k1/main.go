package main

import "fmt"

type Code uint8

const (
	Base    uint8   = 0x10
	Version uint16  = 3
	Off     int64   = 5
	Rate    float32 = 1.5
	OK      Code    = 1
	Neg     int8    = -100
)

type Attr struct {
	Key string
	Val any
}

func put(v any) string {
	switch x := v.(type) {
	case uint8:
		return fmt.Sprint("uint8 ", x)
	case uint16:
		return fmt.Sprint("uint16 ", x)
	case int8:
		return fmt.Sprint("int8 ", x)
	case int16:
		return fmt.Sprint("int16 ", x)
	case int32:
		return fmt.Sprint("INT32 ", x)
	case int:
		return fmt.Sprint("INT ", x)
	case int64:
		return fmt.Sprint("int64 ", x)
	case float32:
		return fmt.Sprint("float32 ", x)
	case float64:
		return fmt.Sprint("float64 ", x)
	case Code:
		return fmt.Sprint("Code ", uint8(x))
	}
	return fmt.Sprintf("other %T", v)
}

func main() {
	fmt.Println(put(Base+1), put(Base|1), put(Base<<1), put(Base), put(Version+1), put(Version*2), put(Off+1), put(Rate*2), put(OK+1), put(OK<<2), put(Neg+1), put(-Neg), put(Neg/2), put(^Base), put(uint8(1)+1), put(int16(1)-2), put(byte('a')+1), put(Base&^1), put(Base%3))
	a := []Attr{{"v", Version + 1}, {"b", Base | 2}}
	fmt.Println(put(a[0].Val), put(a[1].Val))
	m := map[any]string{Base + 1: "x", Version + 1: "y"}
	fmt.Println(m[uint8(0x11)], m[uint16(4)])
	var v any = Base + 1
	x, ok := v.(uint8)
	fmt.Println(x, ok, v == any(uint8(0x11)))
	y := Base + 1
	fmt.Println(put(y))
	ch := make(chan any, 1)
	ch <- Version + 1
	fmt.Println(put(<-ch))
	f := func() any { return Version << 1 }
	fmt.Println(put(f()))
	fmt.Printf("%T %T %02x\n", Base+1, Version+1, Neg-1)
	const loc uint8 = 7
	fmt.Println(put(loc+1), put(loc*loc), put((loc+1)), put(loc+Base))
}
