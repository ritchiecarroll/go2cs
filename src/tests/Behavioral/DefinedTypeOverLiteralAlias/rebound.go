package main

// This file binds `fs` to lib, not to io/fs: the aliases main.go declares spell io/fs's types through `fs`, and the
// defined types over them, declared here, must still name io/fs's.
import fs "DefinedTypeOverLiteralAlias/lib"

type RP PA
type REI EIA

func reboundLib() int { return len(fs.SA{0, 0}) }
