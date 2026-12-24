// Package lib declares its interfaces as aliases of unnamed ones, as cockroachdb/redact does.
package lib

type Messager = interface {
	Message() string
}

type Temporary = interface {
	error
	Temporary() bool
}

func Kind(v any) string {
	switch v := v.(type) {
	case Temporary:
		return "temporary " + v.Error()
	case Messager:
		return "messager " + v.Message()
	}
	return "other"
}
