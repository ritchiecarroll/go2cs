package qlib

type Decoder interface{ Decode() string }
type Taker interface{ Take() int }
type Both interface {
	Decode() string
	Take() int
}
type Sealed interface {
	Decode() string
	seal() string
}

type V struct{ Name string }

func (v V) Decode() string { return "decode " + v.Name }
func (v V) seal() string   { return "seal " + v.Name }
func (v *V) Take() int     { return len(v.Name) }

type DV struct{ V }
type PDV struct{ *V }
type DDV struct{ DV }

type W struct{ Name string }

func (w *W) Decode() string { return "w " + w.Name }
func (w W) Take() int       { return 100 }

type DW struct{ W }

func IsSealed(value any) string {
	sealed, ok := value.(Sealed)
	if !ok {
		return "no"
	}
	return sealed.Decode() + ", " + sealed.seal()
}

func Kind(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case Sealed:
		return "sealed: " + v.Decode()
	case Both:
		return fmt2("both: "+v.Decode(), v.Take())
	case Decoder:
		return "decoder: " + v.Decode()
	case Taker:
		return fmt2("taker", v.Take())
	}
	return "neither"
}

func fmt2(s string, n int) string {
	digits := ""
	if n == 0 {
		digits = "0"
	}
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return s + " " + digits
}
