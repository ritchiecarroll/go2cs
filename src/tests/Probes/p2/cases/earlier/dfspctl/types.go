package main

import metav1 "dfspctl/meta"

// List is defined over another package's struct; this file calls none of that package's methods.
type List metav1.List

func describe(m metav1.ListMeta) string { return m.Describe() }
