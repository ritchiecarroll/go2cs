package carriershadow

// Two returns 2. Its import path starts with "go/", so its C# namespace is go.go,
// which shadows the root namespace for every root-qualified name its importer writes.
func Two() int {
	return 2
}
