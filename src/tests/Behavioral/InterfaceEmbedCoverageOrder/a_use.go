// Guards the iface->iface coverage decision against FILE and SOURCE ORDER. Every conversion site in this file is
// visited BEFORE b_decl.go declares localRC and before any site converts a value TO io.ReadWriteCloser. The
// converter used to decide "the source already is the target in C#" from a table it filled in as it went, so these
// sites took a redundant value adapter and [GoImplement] record that the same code in the other file order did not.
// A source that EMBEDS the target (directly or transitively) needs no adapter. The lookalike control is not an
// embed (its structural base is not read), so it keeps its adapter.
package main

import "io"

func foreignAsReader(rwc io.ReadWriteCloser) io.Reader { return rwc } // io's own embed

func localAsReader(rc localRC) io.Reader { return rc } // local declaration, visited later

func deepAsReader(d deepRC) io.Reader { return d } // deepRC embeds localRC embeds io.Reader

func deepAsCloser(d deepRC) io.Closer { return d }

func lookalikeAsReader(l lookalike) io.Reader { return l } // not an embed (its structural base is not read): adapter stays
