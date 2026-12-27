package aliased

// User names the second util package's type by the alias alone.
type User struct{}

// Use returns the type's value plus one.
func (User) Use(k Second) (Second, error) { return k + 1, nil }
