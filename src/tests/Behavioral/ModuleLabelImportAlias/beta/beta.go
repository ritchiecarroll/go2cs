// Package beta takes its name from a label ANOTHER module in the importer's closure declares: beta.io/x makes
// go.beta a namespace.
package beta

func Greek(i int) string { return []string{"alpha", "beta", "gamma"}[i] }
