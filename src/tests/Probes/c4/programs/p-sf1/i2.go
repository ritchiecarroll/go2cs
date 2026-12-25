package main

import "sf1/lib"
import "time"
func i2() { lib.Each(func(d time.Duration) { println(d.String()) }, time.Second) }