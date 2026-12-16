// overlappedDoor.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// The user-owned IOCP door (golib GoOverlappedDoor). A Windows system call whose argument is a
// Go *Overlapped hands the kernel an address the kernel keeps writing after the call returns and
// hands back at a dequeue, where Go code recovers the enclosing struct from it (fsnotify, go-winio).
// The CLR moves that struct, and a struct holding references has no Go layout to read back, so a
// funnel call (syscallFunnelCall) that passes one is routed through the door instead:
//
//   - a SUBMIT passes the door's native copy (Submit), and the statement after the call reports how
//     the submission went (Submitted);
//   - PostQueuedCompletionStatus posts a token (Post, then Submitted);
//   - a LOOKUP by name — CancelIoEx, GetOverlappedResult, GetOverlappedResultEx and
//     WSAGetOverlappedResult — passes the copy the door already holds (Lookup), and the three
//     harvests report the result after the call (Harvested);
//   - a DEQUEUE — a `**T` argument whose T is an Overlapped or begins with one, at offset 0 and
//     recursively (GetQueuedCompletionStatus; go-winio's **ioOperation) — turns the dequeued
//     address back into the Go pointer after the call (Dequeue);
//   - CreateIoCompletionPort, SetFileCompletionNotificationModes and CloseHandle report the handle
//     state that decides whether a synchronous success will still queue a packet.
//
// The procedure is named by the funnel's first argument, `procXxx.Addr()`, the spelling every
// mkwinsyscall-generated wrapper uses (std syscall, internal/syscall/windows, x/sys/windows,
// go-winio). Every other funnel call is untouched, and a call with no Overlapped argument and none
// of the observed names emits nothing new. Design: H rev 1-3 and P3's reads, COORD GO 2026-12-16.
const overlappedDoorClass = "global::go.golib.GoOverlappedDoor"

// overlappedDoorStatementPrefix marks a pendingSyscallKeepAlive entry that is a whole statement to
// emit after the funnel call, rather than a temp to keep alive (keepAliveStatement).
const overlappedDoorStatementPrefix = "\x00door:"

var overlappedDoorLookupProcs = map[string]bool{
	"CancelIoEx":             false,
	"GetOverlappedResult":    true,
	"GetOverlappedResultEx":  true,
	"WSAGetOverlappedResult": true,
}

// overlappedPackagePaths are the packages whose `Overlapped` is the Win32 OVERLAPPED image.
var overlappedPackagePaths = map[string]bool{
	"syscall":                  true,
	"golang.org/x/sys/windows": true,
}

// keepAliveStatement renders one pendingSyscallKeepAlive entry as the statement a drain emits.
func keepAliveStatement(name string) string {
	if strings.HasPrefix(name, overlappedDoorStatementPrefix) {
		return name[len(overlappedDoorStatementPrefix):]
	}

	return "System.GC.KeepAlive(" + name + ");"
}

func (v *Visitor) queueOverlappedDoorStatement(statement string) {
	v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, overlappedDoorStatementPrefix+statement)
}

// funnelProcName reports the Win32 procedure a funnel call invokes, from its `procXxx.Addr()` first
// argument, or "" when the call has no such argument.
func funnelProcName(callExpr *ast.CallExpr) string {
	if len(callExpr.Args) == 0 {
		return ""
	}

	addr, ok := callExpr.Args[0].(*ast.CallExpr)

	if !ok || len(addr.Args) != 0 {
		return ""
	}

	sel, ok := addr.Fun.(*ast.SelectorExpr)

	if !ok || sel.Sel.Name != "Addr" {
		return ""
	}

	ident, ok := sel.X.(*ast.Ident)

	if !ok || !strings.HasPrefix(ident.Name, "proc") || len(ident.Name) == len("proc") {
		return ""
	}

	return ident.Name[len("proc"):]
}

// isOverlappedType reports whether t is a Win32 Overlapped, or (when firstField) a struct whose
// offset-0 field is one, recursively.
func isOverlappedType(t types.Type, firstField bool) bool {
	for depth := 0; t != nil && depth < 16; depth++ {
		if named, ok := t.(*types.Named); ok {
			obj := named.Obj()

			if obj.Name() == "Overlapped" && obj.Pkg() != nil && overlappedPackagePaths[obj.Pkg().Path()] {
				return true
			}
		}

		if !firstField {
			return false
		}

		st, ok := t.Underlying().(*types.Struct)

		if !ok || st.NumFields() == 0 {
			return false
		}

		t = st.Field(0).Type()
	}

	return false
}

// pointerDerivedOperand is the X of a funnel argument `uintptr(unsafe.Pointer(X))`.
func pointerDerivedOperand(info *types.Info, arg ast.Expr) ast.Expr {
	source := pointerDerivedArgSource(info, arg)

	if source == nil {
		return nil
	}

	conv, ok := source.(*ast.CallExpr)

	if !ok || len(conv.Args) != 1 || !exprNamesType(info, conv.Fun, "unsafe", "Pointer") {
		return nil
	}

	return conv.Args[0]
}

// handleTyped reports whether a funnel argument is `uintptr(h)` (or h itself) for h of a named
// type called Handle.
func handleTyped(info *types.Info, arg ast.Expr) bool {
	if conv, ok := arg.(*ast.CallExpr); ok && len(conv.Args) == 1 && exprNamesType(info, conv.Fun, "", "uintptr") {
		arg = conv.Args[0]
	}

	named, ok := info.TypeOf(arg).(*types.Named)

	return ok && named.Obj().Name() == "Handle"
}

// mentionsRoutine reports whether a funnel argument names a completion routine (mkwinsyscall
// spells the parameter completionRoutine, x/sys croutine).
func mentionsRoutine(arg ast.Expr) bool {
	found := false

	ast.Inspect(arg, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			name := strings.ToLower(ident.Name)

			if strings.Contains(name, "routine") {
				found = true
			}
		}

		return !found
	})

	return found
}

// applyOverlappedDoor rewrites a funnel call's arguments and queues its after-call statements, when
// the call is one the door covers. args are the converted arguments; temps names the keep-alive temp
// each pointer-derived argument was routed through.
func (v *Visitor) applyOverlappedDoor(callExpr *ast.CallExpr, args []string, temps map[int]string) {
	proc := funnelProcName(callExpr)

	if proc == "" {
		return
	}

	handle := "default"
	handleIndex := -1
	routine := "default"
	overlappedIndex := -1
	var dequeueTemps []string

	for i, arg := range callExpr.Args {
		if i == 0 {
			continue
		}

		if operand := pointerDerivedOperand(v.info, arg); operand != nil {
			t := v.info.TypeOf(operand)

			if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
				if isOverlappedType(ptr.Elem(), false) && overlappedIndex == -1 {
					overlappedIndex = i
				} else if inner, ok := types.Unalias(ptr.Elem()).(*types.Pointer); ok && isOverlappedType(inner.Elem(), true) {
					dequeueTemps = append(dequeueTemps, temps[i])
				}
			}

			continue
		}

		if handle == "default" && handleTyped(v.info, arg) {
			handle = args[i]
			handleIndex = i
		} else if routine == "default" && mentionsRoutine(arg) {
			routine = args[i]
		}
	}

	switch proc {
	case "CreateIoCompletionPort":
		if handle != "default" {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteAssociated(%s);", overlappedDoorClass, handle))
		}
	case "SetFileCompletionNotificationModes":
		// The flags are the argument after the handle, in SyscallN's form and in Syscall's (which counts first).
		if handleIndex != -1 && handleIndex+1 < len(args) {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteCompletionModes(%s, (byte)(nuint)(%s));", overlappedDoorClass, handle, args[handleIndex+1]))
		}
	case "CloseHandle":
		if handle != "default" {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteClosed(%s);", overlappedDoorClass, handle))
		}
	}

	if overlappedIndex != -1 {
		temp := temps[overlappedIndex]

		if harvest, lookup := overlappedDoorLookupProcs[proc]; lookup {
			args[overlappedIndex] = fmt.Sprintf("%s.Lookup(%s, %s)", overlappedDoorClass, temp, handle)

			if harvest {
				v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Harvested(%s);", overlappedDoorClass, temp))
			}
		} else if proc == "PostQueuedCompletionStatus" {
			args[overlappedIndex] = fmt.Sprintf("%s.Post(%s)", overlappedDoorClass, temp)
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Submitted(%s);", overlappedDoorClass, temp))
		} else {
			var retains []string

			for i := 1; i < len(callExpr.Args); i++ {
				if other, ok := temps[i]; ok && i != overlappedIndex {
					retains = append(retains, other)
				}
			}

			retainList := ""

			if len(retains) > 0 {
				retainList = ", " + strings.Join(retains, ", ")
			}

			args[overlappedIndex] = fmt.Sprintf("%s.Submit(%s, %s, %s%s)", overlappedDoorClass, temp, handle, routine, retainList)
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Submitted(%s);", overlappedDoorClass, temp))
		}
	}

	for _, temp := range dequeueTemps {
		v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Dequeue(%s);", overlappedDoorClass, temp))
	}
}
