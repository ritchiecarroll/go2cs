// Package rf declares the anonymous struct and publishes its lift, the role protoreflect plays.
package rf

type FullName string

type Methods = struct {
	Unmarshal func(unmarshalInput) int
}

type unmarshalInput = struct {
	Resolver interface {
		FindByName(name FullName) (int, error)
	}
	Depth int
}
