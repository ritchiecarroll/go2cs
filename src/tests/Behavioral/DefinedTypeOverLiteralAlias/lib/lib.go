// Package lib declares aliases of literal types for another package to define types over.
package lib

import "io/fs"

type SA = []fs.FileMode
type AR = [2]fs.FileMode
type MA = map[string]fs.FileMode
type CH = chan fs.FileMode
type PA = *fs.FileMode
type IA = interface{ IsDir() bool }
