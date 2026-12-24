// Foreign-adapter lookup across two packages that share a NAME.
//
// The sub-library `json` and the standard `encoding/json` are both named json, and both declare a
// Marshaler. The standard package converts its own *RawMessage to its own Marshaler, so its metadata
// records that adapter. Every conversion below targets the SUB-LIBRARY's Marshaler, and each one must
// bind an adapter for that interface, never the standard package's.
//
// The sub-library's own conversions cover the pointer arm inside the package that shares the name;
// main's conversions cover the third-package arms, where both the struct and the interface are foreign.
package main

import (
	gojson "encoding/json"
	"encoding/xml"
	"fmt"

	"ForeignAdapterSameNamePackage/json"
)

func main() {
	r := gojson.RawMessage(`{"a":1}`)
	empty := gojson.RawMessage(nil)

	// Inside the sub-library: pointer and value conversions to its local Marshaler.
	fmt.Println(json.Encode(json.FromPointer(&r)))
	fmt.Println(json.Encode(json.FromValue(r)))
	fmt.Println(json.Encode(json.FromValue(empty)))

	// From a third package: the standard type converted to the sub-library's Marshaler.
	var byValue json.Marshaler = r
	var byPointer json.Marshaler = &r

	fmt.Println(json.Encode(byValue))
	fmt.Println(json.Encode(byPointer))

	// The standard interface still binds the standard implementation.
	var std gojson.Marshaler = r
	b, _ := std.MarshalJSON()
	fmt.Println(string(b))

	// Inside the sub-library: its own types converted to its Marshaler and to the standard one.
	text, upper := json.Own("own")
	fmt.Println(json.Encode(text), json.Encode(upper))

	stdText, stdUpper := json.Standard("standard")
	fmt.Println(json.Encode(stdText), json.Encode(stdUpper))
	b, err := gojson.Marshal([]gojson.Marshaler{stdText, stdUpper})
	fmt.Println(string(b), err)

	// Two imported interfaces of one name, one of them from the package that shares the sub-library's name.
	b, err = gojson.Marshal(json.BothJSON("both"))
	fmt.Println(string(b), err)
	b, err = xml.Marshal(json.BothXML("both"))
	fmt.Println(string(b), err)
}
