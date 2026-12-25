// KeywordPackageFieldPointers takes pointers to fields of a struct, embedded ones too, whose package is named by a C#
// keyword (params). The struct's type names its field accessors, `.of(@params.ClientConfig.ᏑThreshold)`; without the `@`
// that spelling was a syntax error.
package main

import (
	"fmt"

	"go2cs/KeywordPackageFieldPointers/params"
)

var global params.ClientConfig

type holder struct{ cfg params.ClientConfig }

func embeddedOfCopy(c params.ClientConfig) int            { p := &c.ChainConfig; p.ID++; return c.ID }
func promotedOnCopy(c params.ClientConfig) int            { return c.Add("x") }
func embedded(c *params.ClientConfig) int                 { p := &c.ChainConfig; p.ID++; return c.ID }
func promoted(c *params.ClientConfig) int                 { return c.Add("x") }
func embeddedOfGlobal() int                               { p := &global.ChainConfig; p.ID++; return global.ID }
func promotedOnGlobal() int                               { return global.Add("x") }
func promotedThroughField(h *holder) int                  { return h.cfg.Add("x") }
func embeddedThroughField(h *holder) *params.ChainConfig  { return &h.cfg.ChainConfig }
func fieldOfCopy(c params.ClientConfig) *int              { return &c.Threshold }
func field(c *params.ClientConfig) *int                   { return &c.Threshold }
func promotedField(c *params.ClientConfig) *int           { return &c.ID }
func promotedFieldOfCopy(c params.ClientConfig) *[]string { return &c.Forks }
func fieldOfElement(c []params.ClientConfig) *int         { return &c[0].Threshold }
func promotedOnElement(c []params.ClientConfig) int       { return c[0].Add("x") }
func methodValue(c params.ClientConfig) func() int        { return c.Total }
func promotedValue(c params.ClientConfig) func(string) int {
	return c.Add
}
func arrayField(c *params.ClientConfig) []byte { return c.Hash[:] }

func main() {
	var c params.ClientConfig
	h := &holder{}
	s := []params.ClientConfig{c}

	fmt.Println(embeddedOfCopy(c), promotedOnCopy(c), c.ID, c.Forks)
	fmt.Println(embedded(&c), promoted(&c), c.ID, c.Forks)
	fmt.Println(embeddedOfGlobal(), promotedOnGlobal(), global.ID, global.Forks)

	embeddedThroughField(h).ID = 7
	fmt.Println(promotedThroughField(h), h.cfg.ID, h.cfg.Forks)

	*fieldOfCopy(c) = 5
	fmt.Println(c.Threshold)
	*field(&c) = 6
	*promotedField(&c) = 8
	fmt.Println(c.Threshold, c.ID)

	fmt.Println(len(*promotedFieldOfCopy(c)))
	*fieldOfElement(s) = 9
	fmt.Println(promotedOnElement(s), s[0].Threshold, s[0].Forks)

	fmt.Println(methodValue(c)(), promotedValue(c)("y"), c.Forks)
	arrayField(&c)[1] = 3
	fmt.Println(c.Hash)
}
