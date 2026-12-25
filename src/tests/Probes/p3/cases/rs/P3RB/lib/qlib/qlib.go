package qlib

type Decoder interface{ Decode() string }

type Inner struct{ Decoder }
type Inner2 struct{ Inner }

type T struct{}

func (T) Decode() string { return "lib T" }

type DT struct{ T }

func IsDecoder(value any) string {
	d, ok := value.(Decoder)
	if !ok {
		return "no"
	}
	return d.Decode()
}

func Kind(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case interface{ Other() }:
		return "other"
	case Decoder:
		return "decoder " + v.Decode()
	}
	return "neither"
}
