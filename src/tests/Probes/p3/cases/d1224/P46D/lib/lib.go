package lib

// None is golib's empty struct under a name of the package's own.
type None = struct{}

type Set map[string]None

func Mark() None { return None{} }
