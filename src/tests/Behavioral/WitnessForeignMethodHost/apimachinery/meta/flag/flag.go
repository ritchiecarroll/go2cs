// Package flag is named like the standard library's flag and shares the metav1 package's C# namespace.
package flag

var names = map[string]string{"n": "name", "ns": "namespace"}

// Long answers a short flag's long name.
func Long(short string) string { return names[short] }
