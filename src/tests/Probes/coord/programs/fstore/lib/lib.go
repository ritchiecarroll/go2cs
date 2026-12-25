package lib

type Def func(string) int

type Holder struct{ F Def }

type Logger func(format string, args ...any) string
