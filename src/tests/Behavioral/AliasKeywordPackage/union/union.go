// Package union is named by a word C# reserves only in type positions (csReservedTypeNames), which the import escaper
// marks as it marks a keyword.
package union

// Set is a defined type named in flags' method signature.
type Set uint8

// Members is an alias.
type Members = []Set
