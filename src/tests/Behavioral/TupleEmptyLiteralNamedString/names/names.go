package names

// FullName and Name stand in for protoreflect's: defined string types of another package.
type FullName string

type Name string

func (n FullName) Parent() FullName {
	for i := len(n) - 1; i >= 0; i-- {
		if n[i] == '.' {
			return n[:i]
		}
	}
	return ""
}
