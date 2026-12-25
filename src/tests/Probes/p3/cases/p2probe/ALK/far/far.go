// Package far is the third package of PromotedPointerEmbedUnexportedTail: an exported type whose unexported value embed
// holds the methods, so a lib type that embeds it promotes them across two package seams.
package far

type ring struct{ n int }

func (r *ring) Spin() int { r.n += 10; return r.n }
func (r ring) Peek() int  { return r.n }

// Shell is the exported type lib embeds by value.
type Shell struct{ ring }
