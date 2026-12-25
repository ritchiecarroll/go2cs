// The uses that must keep working where the declaration builds: conversion both ways, a field read.
package main

import (
	"fmt"

	"dd2/lib"
)

type w struct{ lib.X }

type D w

var d = D(w{lib.NewX()})

var back = w(d)

var x = d.X

func main() { fmt.Println("v8 declared") }
