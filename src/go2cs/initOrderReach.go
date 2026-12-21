// initOrderReach.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "go/types"

// funcReach answers, for each function of a package, what it reaches TRANSITIVELY through the package's call graph:
// the package vars it reads, the initialized-field consts it reads, whether it reads a hoisted literal field, and
// whether it starts a goroutine. collectMovedInitVars asks these four questions about every initializer's callees.
//
// The answers are computed once over the strongly connected components of the call graph, so each member of a cycle
// gets the whole component's answer. A memoized depth-first walk cannot do that: a function reached while one of its
// callers is still being walked sees that caller as empty, and caching that partial answer made a later initializer's
// relocation depend on which initializer, and which map order, got there first. `var W = q`, with q -> p -> r and r
// reading a var of another file, stayed a field initializer when an earlier `var E = p(0)` had walked q from inside p,
// and was relocated when it had not (initOrderReach_test.go). Map order varies the walk too: runtime's -tests windows
// variant once left `var Open = open` and its two siblings, whose callee throw sits in a cycle, unrelocated.
type funcReach struct {
	component map[*types.Func]int
	vars      []map[*types.Var]bool
	consts    []map[*types.Const]bool
	hoisted   []bool
	goroutine []bool

	readsHoisted func(*types.Func) bool
	starts       map[*types.Func]bool
}

// computeFuncReach builds the four answers from each function's DIRECT facts: calls holds every function with a body
// and the functions its body references; vars and consts what that body reads; startsGoroutine whether it starts one;
// readsHoisted whether a function's own body reads a hoisted literal (asked of callees with no body too, as before).
func computeFuncReach(
	calls map[*types.Func]map[*types.Func]bool,
	vars map[*types.Func]map[*types.Var]bool,
	consts map[*types.Func]map[*types.Const]bool,
	startsGoroutine map[*types.Func]bool,
	readsHoisted func(*types.Func) bool,
) *funcReach {
	reach := &funcReach{
		component:    map[*types.Func]int{},
		readsHoisted: readsHoisted,
		starts:       startsGoroutine,
	}

	// Tarjan's algorithm. It completes a component only after every component it reaches, so each component's answer
	// is the union of its members' direct facts and the answers of the components they call, all already final.
	index := map[*types.Func]int{}
	lowLink := map[*types.Func]int{}
	onStack := map[*types.Func]bool{}
	var stack []*types.Func
	next := 0

	var visit func(fn *types.Func)

	visit = func(fn *types.Func) {
		index[fn] = next
		lowLink[fn] = next
		next++
		stack = append(stack, fn)
		onStack[fn] = true

		for callee := range calls[fn] {
			if _, seen := index[callee]; !seen {
				visit(callee)
				lowLink[fn] = min(lowLink[fn], lowLink[callee])
			} else if onStack[callee] {
				lowLink[fn] = min(lowLink[fn], index[callee])
			}
		}

		if lowLink[fn] != index[fn] {
			return
		}

		id := len(reach.vars)
		var members []*types.Func

		for {
			member := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[member] = false
			reach.component[member] = id
			members = append(members, member)

			if member == fn {
				break
			}
		}

		componentVars := map[*types.Var]bool{}
		componentConsts := map[*types.Const]bool{}
		componentHoisted := false
		componentGoroutine := false

		for _, member := range members {
			for varObj := range vars[member] {
				componentVars[varObj] = true
			}

			for constObj := range consts[member] {
				componentConsts[constObj] = true
			}

			componentHoisted = componentHoisted || readsHoisted(member)
			componentGoroutine = componentGoroutine || startsGoroutine[member]

			for callee := range calls[member] {
				calleeID := reach.component[callee]

				if calleeID == id {
					continue
				}

				for varObj := range reach.vars[calleeID] {
					componentVars[varObj] = true
				}

				for constObj := range reach.consts[calleeID] {
					componentConsts[constObj] = true
				}

				componentHoisted = componentHoisted || reach.hoisted[calleeID]
				componentGoroutine = componentGoroutine || reach.goroutine[calleeID]
			}
		}

		reach.vars = append(reach.vars, componentVars)
		reach.consts = append(reach.consts, componentConsts)
		reach.hoisted = append(reach.hoisted, componentHoisted)
		reach.goroutine = append(reach.goroutine, componentGoroutine)
	}

	for fn := range calls {
		if _, seen := index[fn]; !seen {
			visit(fn)
		}
	}

	return reach
}

// varsOf answers the package vars fn reads, directly or through any function it reaches (nil for a function outside
// the package's call graph: imported or bodyless).
func (reach *funcReach) varsOf(fn *types.Func) map[*types.Var]bool {
	if id, ok := reach.component[fn]; ok {
		return reach.vars[id]
	}

	return nil
}

// constsOf answers the initialized-field consts fn reads, directly or through any function it reaches.
func (reach *funcReach) constsOf(fn *types.Func) map[*types.Const]bool {
	if id, ok := reach.component[fn]; ok {
		return reach.consts[id]
	}

	return nil
}

// readsHoistedOf answers whether fn, or any function it reaches, reads a hoisted literal field.
func (reach *funcReach) readsHoistedOf(fn *types.Func) bool {
	if id, ok := reach.component[fn]; ok {
		return reach.hoisted[id]
	}

	return reach.readsHoisted(fn)
}

// startsGoroutineOf answers whether fn, or any function it reaches, starts a goroutine.
func (reach *funcReach) startsGoroutineOf(fn *types.Func) bool {
	if id, ok := reach.component[fn]; ok {
		return reach.goroutine[id]
	}

	return reach.starts[fn]
}
