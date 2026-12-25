package lib

type Namer interface{ Name() string }

func Ask(v any) string {
	if n, ok := v.(Namer); ok {
		return n.Name()
	}
	return "none"
}
