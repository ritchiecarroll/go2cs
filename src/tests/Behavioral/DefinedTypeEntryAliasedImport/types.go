package main

import metav1 "DefinedTypeEntryAliasedImport/meta"

// List is defined over another package's struct through an ALIASED import, and this file calls none of that package's
// methods: Go gives List every method meta.List promotes, and nothing else here names meta's namespace.
type List metav1.List
