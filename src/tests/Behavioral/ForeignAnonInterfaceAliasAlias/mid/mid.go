// Package mid is the shape of cockroachdb/redact: its API is aliases of another package's aliases.
package mid

import "ForeignAnonInterfaceAliasAlias/inner"

type Messager = inner.Messager

type Pair = inner.Pair

type None = inner.None

type Text string

func (t Text) Message() string { return "text " + string(t) }

func Describe(m Messager) string {
	if m == nil {
		return "nothing"
	}
	return "<" + m.Message() + ">"
}
