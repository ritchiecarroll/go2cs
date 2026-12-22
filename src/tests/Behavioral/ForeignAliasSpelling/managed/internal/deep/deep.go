// Package deep is imported beside managed by managedtest.
package deep

import "ForeignAliasSpelling/managed/internal"

func New(c internal.Converter) *internal.Manager { return &internal.Manager{Conv: c} }
