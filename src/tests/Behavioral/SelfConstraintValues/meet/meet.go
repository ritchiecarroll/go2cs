package meet

// Meeter is a constraint whose package declares no generic under it, so lib declares its witnesses.
type Meeter[T any] interface{ Meet(T) T }
