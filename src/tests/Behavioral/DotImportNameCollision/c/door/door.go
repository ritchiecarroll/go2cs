// Package door hands out b/keys's type, so that its importer reaches that package without an import of it.
package door

import "DotImportNameCollision/b/keys"

func Open(id int) *keys.Key { return keys.NewKey(id) }
