package ref

type TypeAdapter interface {
	NativeToValue(v any) string
}
