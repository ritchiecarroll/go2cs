// Package reflect is a local package named like the standard library package, reached only through the fork.
package reflect

// Equals is a name C# reserves (object.Equals), so this package declares it under another spelling.
type Equals int

// GetType is a name C# reserves too (object.GetType), here on a generic type.
type GetType[T any] struct{ V T }
