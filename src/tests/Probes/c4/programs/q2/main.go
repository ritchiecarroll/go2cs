package main

import "example.com/q2/lib"

type PrivateKey lib.Key

func Set(k *PrivateKey, v PrivateKey) { *k = v }

func main() {
	k := new(PrivateKey)
	Set(k, PrivateKey{})
	println(k != nil)
}
