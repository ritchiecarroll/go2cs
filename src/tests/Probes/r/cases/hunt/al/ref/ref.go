package ref

type TypeAdapter interface{ NativeToValue(v any) string }

type Val interface {
	Size() int
	NativeToValue(v any) string
}
