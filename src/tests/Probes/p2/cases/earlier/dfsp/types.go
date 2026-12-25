package main

import metav1 "dfsp/meta"

// List is defined over another package's struct; this file calls none of that package's methods.
type List metav1.List
