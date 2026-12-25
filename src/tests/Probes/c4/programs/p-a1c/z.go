package main

func Mk() []struct{ N int } { return []struct{ N int }{{1}} }
func MkAny() any            { return []struct{ N int }{{1}} }
func mk() []struct{ N int } { return []struct{ N int }{{1}} }

var Data = []struct{ N int }{{1}}
var data = []struct{ N int }{{1}}

func MkIfaces() []interface{ Name() string } { return []interface{ Name() string }{n1("a")} }
func MkIface() any                           { return []interface{ Name() string }{n1("a")} }

var Table = map[string]struct{ M int }{"a": {1}}

func MkT() any { return map[string]struct{ M int }{"a": {3}} }
