// Package mesh stands in an element with a digit first and a hyphen inside.
package mesh

type Point [3]float64

type Shape interface{ Points() []Point }
