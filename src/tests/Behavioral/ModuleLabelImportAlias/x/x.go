// Package x lives in module beta.io/x. An importer aliases it as misc, the first label of misc.dev/beta.
package x

func Twice(n int) int { return n + n }
