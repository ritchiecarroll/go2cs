// NoUncountedBackingAllocationsTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Runtime.CompilerServices;
using System.Text;
using System.Text.RegularExpressions;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// The guard <c>AllocationCounter</c>'s documentation names: every raw array backing golib creates goes
/// through <c>AllocationCounter</c> (NewArray / CopyOf / Materialize / Utf8ToBytes), or it is on a NAMED allow-list.
/// </summary>
/// <remarks>
/// <para>
/// A counted allocation is only as honest as its census: a golib site that allocates a Go-visible backing
/// without charging it makes <c>testing.AllocsPerRun</c> read LOW, and nothing else notices. This guard scans
/// golib's own source for the raw forms (<c>new T[n]</c>, <c>.ToArray()</c>, <c>GC.Allocate*Array</c>,
/// <c>Encoding.UTF8.GetBytes</c>) outside <c>AllocationCounter.cs</c> and compares them, as a multiset keyed
/// by file and normalized source line, against two allow-list blocks:
/// </para>
/// <list type="bullet">
///   <item><description>
///     <see cref="ByDesign"/>, the (b) block: allocations on a Go construct's path where Go's OWN construct
///     allocates nothing (a compiler stack temp, <c>runtime.zerobase</c>), so charging them would report a
///     malloc Go does not make. Each reason cites Go's source for the equivalent construct. The block began
///     as V-fix 11's 21 unclassified sites; the follow-on seat routed the real undercounts and the sites
///     whose charge the scan could not see, and these five are what remained. The stack-append seat added a
///     sixth, the buffer of Go's stack backing store for a non-escaping append, which Go keeps in the frame,
///     and parity seat #30 the backing of a slice literal, which Go keeps in the frame when it does not escape.
///     The profilers' own stack storage is listed here too: Go takes it from <c>persistentalloc</c> and the
///     M's <c>profStack</c>, outside <c>mallocgc</c>.
///   </description></item>
///   <item><description>
///     <see cref="Infrastructure"/>, the (c) block: allocations that are not Go-visible backings at all
///     (reflection metadata, delegate and expression arrays, runtime bookkeeping), each with its reason.
///   </description></item>
/// </list>
/// <para>
/// A NEW raw site fails the guard until it is routed or allow-listed by name, and an allow-list entry that no
/// longer matches any site fails too, so each block stays one exact list. The scan is
/// textual on purpose: it reads the source the golib assembly is built from, located through this file's own
/// compile-time path.
/// </para>
/// </remarks>
[TestClass]
public class NoUncountedBackingAllocationsTests
{
    // (b) BY-DESIGN: Go's own construct allocates nothing here; the reason cites where Go keeps it instead.
    // Key: "<golib-relative path>|<normalized source line>". Duplicates are listed once per occurrence.
    private static readonly (string Site, string Reason)[] ByDesign =
    [
        ("ж.RefusedArrayBox.cs|m_lengths = lengths.ToArray();", "the lengths of the array type a refused pointer points at, copied from the caller's stack span for equality and the panic text; Go's conversion allocates nothing, and the box itself is counted"),
        ("ж.PointerExtensions.cs|return ж<T>.NilBoxOfDims(dims.ToArray());", "the lengths of a NIL pointer's typed nil, copied from the caller's stack span to key the intern table, which is keyed on a long[] (P2-E2-ALLOC; before it the call site's params array cost the same, uncounted, and a live pointer paid it too): Go's typed nil keeps the lengths in its static type, and converting a nil pointer to an interface stores it in the data word with no convT call (cmd/compile/internal/walk/convert.go, dataWord)"),
        ("ж.PointerExtensions.cs|return ж<T>.NilBoxOfKeyDims(keyDims.ToArray(), dims.ToArray());", "the lengths of a NIL pointer's typed nil, copied from the caller's stack span to key the intern table, which is keyed on a long[] (P2-E2-ALLOC; before it the call site's params array cost the same, uncounted, and a live pointer paid it too): Go's typed nil keeps the lengths in its static type, and converting a nil pointer to an interface stores it in the data word with no convT call (cmd/compile/internal/walk/convert.go, dataWord)"),
        ("ж.PointerExtensions.cs|return ж<T>.NilBoxOfKeyDims(keyDims.ToArray(), dims.ToArray());", "the lengths of a NIL pointer's typed nil, copied from the caller's stack span to key the intern table, which is keyed on a long[] (P2-E2-ALLOC; before it the call site's params array cost the same, uncounted, and a live pointer paid it too): Go's typed nil keeps the lengths in its static type, and converting a nil pointer to an interface stores it in the data word with no convT call (cmd/compile/internal/walk/convert.go, dataWord)"),
        ("GoMemProfile.cs|internal static slice<T> PersistentSlice<T>(nint length) => new(new T[length]);", "the profilers' own stack storage: Go takes a bucket's stack from persistentalloc (runtime/mprof.go, newBucket) and reads an event's stack into the M's profStack (saveblockevent), both outside mallocgc, so neither is a malloc, and a counted or sampled one under profInsertLock re-enters the profiler"),
        ("GoReflect.ElemKeyDims.cs|s = new slice<T>(new T[0]);", "a zero-length backing: Go's mallocgc answers size 0 with &zerobase and no malloc (runtime/malloc.go); the fresh object exists only as the key-dims table's identity key, as in WithElemDims"),
        ("GoReflect.TypeLayout.cs|T[] aligned = new T[count];", "reflection metadata: an interface method's per-parameter dims with the forwarder's receiver slot, built when its func type is asked for"),
        ("GoReflect.TypeLayout.cs|GoChanDir[] known = new GoChanDir[invoke.GetParameters().Length];", "reflection metadata: the channel directions of a func's parameters, read when reflect calls one that takes a channel"),
        ("GoReflect.TypeLayout.cs|s = new slice<T>(new T[0]);", "a zero-length backing: Go's mallocgc answers size 0 with &zerobase and no malloc (runtime/malloc.go); the fresh object exists only as the dims table's identity key"),
        ("builtin.cs|return (slice<T>)slice.Append(elems.Cast<object>().ToArray())!;", "the ISlice bridge's staging array: Go's append is a builtin that writes the elements in place, with no staging array"),
        ("channel.cs|ChanCore[] lockOrder = cores.ToArray();", "select scratch: Go's select statement keeps its lock/poll order in a compiler stack temp (cmd/compile/internal/walk/select.go, order TempAt)"),
        ("channel.cs|int[] pollOrder = new int[liveCount];", "select scratch: Go's select statement keeps its lock/poll order in a compiler stack temp (cmd/compile/internal/walk/select.go, order TempAt)"),
        ("map.cs|KeyValuePair<TKey, TValue>[] entries = count == 0 ? [] : new KeyValuePair<TKey, TValue>[count];", "the range snapshot: Go's range over a map keeps its iterator in a compiler stack temp (cmd/compile/internal/walk/order.go, Prealloc newTemp)"),
        ("IGoInlineArray.cs|object[] rows = new object[elements.Length];", "the staging of a copy of an array of arrays that its struct holds inline, for a defined array type: GoArrayShape.ValueOfElements copies the rows into a counted backing and this array is dropped; Go copies the array in one step, with no staging array"),
        ("IGoInlineArray.cs|object[] rows = new object[Unsafe.SizeOf<TArray>() / Unsafe.SizeOf<T>()];", "the staging of the windows on the rows of an array of arrays that its struct holds inline, for reflect's pointer to one of a defined array type: GoArrayShape.ValueOfElements puts them into a backing and this array is dropped; Go's pointer allocates nothing and the array lies in the struct"),
        ("SliceBuilder.cs|return new slice<T>(elements.ToArray());", "a slice literal's backing, spelled as a collection expression: its other spelling, slice<T>([...]), hands builtin.slice<T>(T[]) the array the C# compiler allocates, which is uncounted, and Go keeps a literal's backing in the frame unless it escapes (cmd/compile/internal/escape), so counting one spelling would move an allocation count with the literal's position"),
        ("stackAppend.cs|T[] store = new T[capacity];", "the stack backing store: Go 1.25+ gives a non-escaping append's first growth a 32-byte buffer in the function's own frame (cmd/compile/internal/ssagen/ssa.go, getBackingStoreInfo and the append lowering), so the buffer allocates nothing"),
        ("stackAppend.cs|T[] store = buffer.store ??= new T[bufferLength];", "the same stack backing store, taken by a variable whose capacity is observed: Go 1.26's growsliceBuf (runtime/slice.go) grows inside the 32-byte buffer in the function's own frame, and move2heap's copy out of it is the counted allocation, so the buffer allocates nothing"),
    ];

    // (c) INFRASTRUCTURE: not a Go-visible backing; the reason names what the array is.
    // The four debugger-view sites (DebuggerTypeProxy) run only when a debugger expands a value, never on
    // a path the program executes, so they are not program memory a Go allocation count could see.
    private static readonly (string Site, string Reason)[] Infrastructure =
    [
        ("GoReflect.TypeLayout.cs|nint[] lengths = new nint[dims.Length];", "reflection metadata: the lengths record of an interned nil slice or map box (P2-DIMS-FOLLOWON E2), made once per (type, lengths) inside the intern factory and kept for the process like a type descriptor; Go keeps the lengths in the static type and boxes a nil slice with no malloc (runtime.convTslice)"),
        ("ChanCargo.cs|GoChanDir[] chain = cargo.DirChain is { Length: > 0 } ? (GoChanDir[])cargo.DirChain.Clone() : new GoChanDir[1];", "type cargo: the direction chain of a narrowed channel whose element is a channel or has array lengths; Go keeps a channel's directions in its static type, and the conversion to <-chan T allocates nothing (a channel of anything else shares one interned record)"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, default, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), null);", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, default, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), null);", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|SizedAssert(target, keyDims, dims, out T value) ? value : throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), target, typeof(T), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed assertion's panic: the lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.SizedAssertions.cs|? (T)GoReflect.MakeSizedArray(typeof(T), dims.ToArray(), 0)", "reflection metadata: the asked lengths, copied from the caller's stack span to build the zero array a comma-ok assertion that fails answers with"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(object), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("builtin.ChanAssertions.cs|throw RuntimeErrorPanic.ChannelTypeAssertion(typeof(TSource), target, typeof(T), directions.ToArray(), dims.IsEmpty ? null : dims.ToArray(), keyDims.IsEmpty ? null : keyDims.ToArray());", "a failed channel assertion's panic: the directions and lengths it names, copied from the caller's stack span for the message; an assertion that holds allocates nothing here"),
        ("ArrayMemory.cs|T[] cell = new T[(Unsafe.SizeOf<nuint>() + Unsafe.SizeOf<T>() - 1) / Unsafe.SizeOf<T>()];", "the address of an array that lies in memory of another kind: one word, made once per pointer or per slice conversion, and no element's storage; Go's conversion allocates nothing"),
        ("PinnedRuns.cs|private static readonly Entry?[] s_lines = new Entry?[LineCount];", "runtime bookkeeping: the array found last for a line of 64 bytes, for a number computed from an address in it; one table for the process (issue 70)"),
        ("PinnedRuns.cs|private static readonly Entry?[] s_pages = new Entry?[PageCount];", "runtime bookkeeping: the array found last for a page of 4 KB, for a number computed from an address in it; one table for the process (issue 70)"),
        ("PinnedRuns.cs|private static readonly short[] s_bufferPlaces = new short[BufferCapacity];", "runtime bookkeeping: where the entries of one hash are among the buffers whose address was taken, so that taking it again costs one look; one table for the process (issue 70)"),
        ("PinnedRuns.cs|private static readonly WeakReference<FieldHold>?[] s_holds = new WeakReference<FieldHold>?[64];", "runtime bookkeeping: the fields held last because a number was made from their address, for a number computed from it; one table for the process (issue 70)"),
        ("PinnedRuns.cs|ulong[] bits = s_blocks[(int)(block >> LeafShift)] ??= new ulong[1 << LeafShift - 6];", "runtime bookkeeping: a bit for each 4 MB block of the address space that holds such an array, in leaves made once each when first needed (issue 70)"),
        ("FieldPlaces.cs|internal readonly nuint[] Numbers = new nuint[Remembered];", "thread state: the last eight numbers a thread made from pointers, once per thread, so that a system call can tell a field's number from its struct's"),
        ("FieldPlaces.cs|internal readonly bool[] Field = new bool[Remembered];", "thread state: beside those numbers, whether each was made from a field, once per thread"),
        ("array.cs|public T[] Items => value.ToSpan().ToArray();", "debugger view: the array's elements, built only when a debugger expands one"),
        ("map.cs|m_items = items.ToArray();", "debugger view: at most 1,000 of a map's pairs, built only when a debugger expands one"),
        ("slice.cs|public T[] Items => value.ToSpan().ToArray();", "debugger view: the len window's elements, built only when a debugger expands a slice"),
        ("string.cs|public byte[] Bytes => value.ToSpan().ToArray();", "debugger view: a string's bytes, built only when a debugger expands one"),
        ("KeptArrayDoorCensus.cs|private static readonly string?[] s_samples = Enabled ? new string?[SampleCount] : [];", "census instrument: the kept-array door census's eight sample slots, allocated once per process and only when GO2CS_KEPT_ARRAY_CENSUS_FILE is set; not a Go-visible backing"),
        ("StringLiteralCache.cs|private static Slot[] NewSlots(int log2) => new Slot[1 << log2];","the literal cache's slot table: process-wide, grown by doubling at half load, so O(log n) tables for n literals; not a Go-visible backing (the UTF-8 backing each slot holds is charged through Utf8ToBytes)"),
        ("AdapterBinder.cs|embedded ??= new GoTypeExtensions.EmbeddedMethod?[methodNames.Length];", "interface-shell binding: the methods that a type has through an embedded struct of another package, found once per (type, interface)"),
        ("AdapterBinder.cs|MethodInvoker?[] invokers = new MethodInvoker?[methodNames.Length];", "adapter binder plumbing: per-binding invoker tables and the reflection-invoke argument array of its fallback path"),
        ("AdapterBinder.cs|variadic ??= new Func<object, Delegate>?[methodNames.Length];", "adapter binder plumbing: the per-binding table of variadic-member binders, built once per (type, interface)"),
        ("AdapterBinder.cs|atCall ??= new Func<Type, object, Delegate>?[methodNames.Length];", "adapter binder plumbing: how a shell binds a variadic method of an embedded type, one array per (type, interface) pair"),
        ("AdapterBinder.cs|Delegate?[] delegates = new Delegate?[m_variadic.Length];", "adapter binder plumbing: an object shell's bound delegates for its variadic members, held by the shell, no Go backing"),
        ("AdapterBinder.cs|bool[] dereference = new bool[methodNames.Length];", "adapter binder plumbing: per-binding invoker tables and the reflection-invoke argument array of its fallback path"),
        ("AdapterBinder.cs|MethodInfo?[] valueMethods = new MethodInfo?[methodNames.Length];", "adapter binder plumbing: per-binding table of the value-receiver methods a pointer shell dereferences for, read only to word a nil receiver's panic, built once per (type, interface)"),
        ("AdapterBinder.cs|object?[] arguments = new object?[args.Length + 1];", "adapter binder plumbing: per-binding invoker tables and the reflection-invoke argument array of its fallback path"),
        ("GoReflect.FieldAccess.cs|GoFieldInfo[] ordered = new GoFieldInfo[count];", "reflection metadata: the cached, ordered Go field table of a struct type"),
        ("GoReflect.FieldAccess.cs|return result.ToArray();", "reflection metadata: the cached, ordered Go field table of a struct type"),
        ("GoReflect.MakeVariadicDelegate.cs|Type[] typeArguments = new Type[fixedCount + (hasResult ? 2 : 1)];", "reflection metadata: generic type arguments for a delegate type"),
        ("GoFuncViews.cs|Expression[] passed = new Expression[parameters.Length];", "expression-tree compilation of a func read as a func of another type (compiled once per pair of types, FuncViewBox)"),
        ("GoFuncViews.cs|MemberBinding[] each = new MemberBinding[results.Length];", "expression-tree compilation of a func read as a func of another type (compiled once per pair of types, FuncViewBox)"),
        ("GoFuncViews.cs|ParameterExpression[] arguments = new ParameterExpression[parameters.Length];", "expression-tree compilation of a func read as a func of another type (compiled once per pair of types, FuncViewBox)"),
        ("GoReflect.MethodSets.cs|Expression[] call = new Expression[ps.Length];", "expression-tree compilation of a method-set thunk (compiled once per method)"),
        ("GoReflect.MethodSets.cs|ParameterExpression[] args = new ParameterExpression[ps.Length];", "expression-tree compilation of a method-set thunk (compiled once per method)"),
        ("GoReflect.ChanDirections.cs|GoChanDir[] directions = new GoChanDir[positions.Length];", "reflection metadata: the channel directions of a func type's parameters or results, taken off its managed type once per type (s_splitFuncs keeps them)"),
        ("GoReflect.ChanDirections.cs|GoChanDir[] merged = new GoChanDir[Math.Max(stated.Length, given.Length)];", "reflection metadata: the directions of a type descriptor whose managed type states some and whose maker gives others, joined where the descriptor is made, which the descriptor table does once per type"),
        ("GoReflect.TypeLayout.cs|Type[] flattened = new Type[count];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|Type[] typeArguments = new Type[fixedCount + (hasResult ? 2 : 1)];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|byte[] mask = new byte[size / (nuint)GoWordSize];", "type-layout metadata: the pointer mask of a Go type, computed once per type"),
        ("GoReflect.TypeLayout.cs|ins = new Type[parameters.Length];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|nint[] offsets = new nint[fields.Length];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|nint[] result = new nint[dims.Length];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|nint[] result = new nint[dims.Length];", "type-layout metadata: field offsets, array dims and signature types, computed per type"),
        ("GoReflect.TypeLayout.cs|return dims.Count == 0 ? null : dims.ToArray();", "type-layout metadata: the dims a defined array type's marker declares, parsed once per type"),
        ("GoReflect.TypeLayout.cs|nested ??= new GoSigDims?[declared.Length];", "reflection metadata: a method's per-parameter signature dims, built once per method (paramSigs caches it, s_paramSigs.GetOrAdd keyed on the MethodInfo)"),
        ("GoReflect.MemberRecords.cs|signatures = new string?[parameters.Length + 1];", "reflection metadata: one method record's per-parameter signature texts and its own results' text at the slot past them, built once per method record (ParamSigDimsRecords caches the declaring type's records, s_paramSigDimsRecords.GetOrAdd keyed on the type)"),
        ("GoSigDims.cs|return new GoSigDims(ins.ToArray(), outs?.ToArray(), nestedIns.ToArray(), nestedOuts?.ToArray());", "reflection metadata: a parsed signature's slot tables, built once per signature text (GoSigDims.Parse interns on the text, s_parsed.GetOrAdd; parseSig is reached only from that factory)"),
        ("GoSigDims.cs|return new GoSigDims(ins.ToArray(), outs?.ToArray(), nestedIns.ToArray(), nestedOuts?.ToArray());", "reflection metadata: a parsed signature's slot tables, built once per signature text (GoSigDims.Parse interns on the text, s_parsed.GetOrAdd; parseSig is reached only from that factory)"),
        ("GoSigDims.cs|return new GoSigDims(ins.ToArray(), outs?.ToArray(), nestedIns.ToArray(), nestedOuts?.ToArray());", "reflection metadata: a parsed signature's slot tables, built once per signature text (GoSigDims.Parse interns on the text, s_parsed.GetOrAdd; parseSig is reached only from that factory)"),
        ("GoSigDims.cs|return new GoSigDims(ins.ToArray(), outs?.ToArray(), nestedIns.ToArray(), nestedOuts?.ToArray());", "reflection metadata: a parsed signature's slot tables, built once per signature text (GoSigDims.Parse interns on the text, s_parsed.GetOrAdd; parseSig is reached only from that factory)"),
        ("GoSigDims.cs|dims.Add(slotDims.ToArray());", "reflection metadata: one slot's array dims in a parsed signature, built once per signature text (GoSigDims.Parse interns on the text, s_parsed.GetOrAdd; parseSlots is reached only from parseSig)"),
        ("GoSigDims.cs|T?[] joined = new T?[Math.Max(one.Length, other.Length)];", "reflection metadata: the slots of a func signature that a defined type's declaration and a value state together"),
        ("GoReflect.ValueMarshalling.cs|long[] dims = new long[arrayDims.Length];", "reflection metadata: the dims of a nested array type"),
        ("GoStructSynthesis.cs|Type[] signature = new Type[targetParameters.Length - skip + 1];", "runtime struct-type synthesis: signature and dims metadata of a synthesized type"),
        ("GoStructSynthesis.cs|Type[] named = new Type[fields.Length];", "runtime struct-type synthesis: the field types a synthesized type names, asked for the assemblies they come from"),
        ("GoStructSynthesis.cs|int[] result = new int[dims.Length];", "runtime struct-type synthesis: signature and dims metadata of a synthesized type"),
        ("GoStructSynthesis.cs|long[] result = new long[dims.Length];", "runtime struct-type synthesis: signature and dims metadata of a synthesized type"),
        ("string.cs|byte[][] table = new byte[256][];", "the one-byte string table: Go's runtime.staticuint64s, static data every one-byte string([]byte) views (runtime/string.go:144-150), built once, not an allocation of any conversion"),
        ("GoZeroSize.cs|internal static readonly T[] Storage = IsZeroSize ? new T[1] : [];", "a per-type static singleton: the one storage slot every zero-size value of T shares"),
        ("GoFrame.cs|Sequence[] entries = state.Sequences ??= new Sequence[16];", "runtime bookkeeping: the per-thread panic-sequence entries captureCallers pairs with GoFrame.Run frames (held in the thread's GoThreadState), allocated on the thread's first panic and reused"),
        ("GoZeroSize.cs|internal static readonly T[] Backing = GoZeroSizeFacts<T>.IsZeroSize ? GoZeroSizeFacts<T>.Storage : new T[1];", "a per-type static singleton: the one slot a non-nil zero-capacity slice's data pointer names (GoZeroCapacitySlot)"),
        ("runtime/GoCgoPin.cs|m_words = new nint[storage.Length];", "cgo marshalling: the word array a cgo wrapper hands C for a Go array of C pointers, for one call; Go hands C the array's own words, so it allocates nothing (cgo .5 item 2)"),
        ("runtime/GoCgoPin.cs|m_copiedIn = new nint[storage.Length];", "cgo marshalling: the words copied in, kept for one call so the copy-back can tell which words C changed; no Go counterpart (cgo .5 item 2)"),
        ("runtime/GoCgoElements.cs|m_mirrors = GC.AllocateArray<M>(backing.Length, pinned: true);", "cgo marshalling: door 1's mirror of a Go array of C structs, the array C reads and writes for one call, pinned for it; Go hands C the array itself, so it allocates nothing (DESIGN-cgo-struct-array-element.md)"),
        ("runtime/GoTimer.cs|private static GoTimer[] s_heap = new GoTimer[16];", "runtime bookkeeping: GoTimer's heap of armed timers, Go's per-P timer heap (runtime/time.go, ts.heap), grown by doubling; not a Go-visible backing"),
        ("runtime/GoTimer.cs|GoTimer[] due = new GoTimer[16];", "runtime bookkeeping: the timer service thread's batch of due timers, allocated once when the thread starts and reused; Go runs due timers straight off ts.heap"),
        ("runtime/BoringCaches.cs|Action[] updated = new Action[s_caches.Length + 1];", "runtime bookkeeping: the registered cache-cleanup callbacks (copy-on-register)"),
        ("runtime/GoroutineThreadPool.cs|(saved ??= new object?[swaps.Length])[i] = slot;", "runtime bookkeeping: a multiplexed goroutine's saved slots for the packages' goroutine-scoped thread-statics (GoroutineThreadState.SwapMounted, M:N N10), made once per goroutine and only when a swap first stores something; Go keeps that state on the g, not in a Go-visible backing"),
        ("runtime/CrashReport.cs|byte[] bytes = Encoding.UTF8.GetBytes(report);", "crash-report output: the UTF-8 text of a fatal report, written once as the process dies"),
        ("runtime/CrashReport.cs|bool[] repanicked = new bool[chain.Count];", "crash-report output: printpanics' per-link repanicked marks, computed once as the process dies"),
        ("runtime/CrashReport.cs|string?[] values = new string?[chain.Count];", "crash-report output: preprintpanics' per-link value texts, computed once as the process dies"),
        ("runtime/GcPauseRecorder.cs|private static readonly ulong[] s_pauseEndUnixNs = new ulong[RingLength];", "runtime bookkeeping: the static GC pause ring buffers behind ReadMemStats"),
        ("runtime/GcPauseRecorder.cs|private static readonly ulong[] s_pauseNs = new ulong[RingLength];", "runtime bookkeeping: the static GC pause ring buffers behind ReadMemStats"),
        ("runtime/GcPauseRecorder.cs|private static readonly ulong[] s_secondPauseNs = new ulong[RingLength];", "runtime bookkeeping: the static GC pause ring buffers behind ReadMemStats"),
        ("runtime/TypeExtensions.ExtensionMethodRegistry.cs|return Delegate.CreateDelegate(getMethodType(types.ToArray()), methodInfo);", "runtime metadata: the extension-method registry and delegate signature types"),
        ("runtime/TypeExtensions.ExtensionMethodRegistry.cs|return methods.ToArray();", "runtime metadata: the extension-method registry and delegate signature types"),
        ("runtime/TypeExtensions.ExtensionMethodRegistry.cs|WalkedExtensionHosts(assembly)?.Select(static host => host.Type).ToArray();", "runtime metadata: the extension-method registry and delegate signature types"),
        ("runtime/TypeExtensions.GoMethodSets.cs|Type[] typeArguments = new Type[open.GetGenericArguments().Length];", "reflection metadata: the type arguments that close a generic type's method"),
        ("runtime/WaitReason.cs|WaitReason[] parked = new WaitReason[all.Length - 1];", "runtime metadata: the static table of wait reasons"),
        ("ж.PointerExtensions.cs|Type[] fieldTypes = new Type[fields.Length];", "reflection metadata: the field types of a reinterpreted struct"),
        ("ж.PointerExtensions.cs|nint[] offsets = new nint[fields.Length];", "reflection metadata: the CLR field offsets of a reinterpreted struct, measured once per type and cached, so the alias rule compares where each field sits"),
        ("GoModInfoAttribute.cs|byte[] text = Encoding.UTF8.GetBytes(info.ToString());", "the program's build info: Go's runtime.modinfo is a static string the linker writes; it is composed once, on the first ReadBuildInfo, and every later read returns that same string"),
        ("GoModInfoAttribute.cs|byte[] data = new byte[s_infoStart.Length + text.Length + s_infoEnd.Length];", "the program's build info: Go's runtime.modinfo is a static string the linker writes; it is composed once, on the first ReadBuildInfo, and every later read returns that same string"),
        ("ж.ElemRefBox.cs|if (GoBoxTables.ArrayElementBoxes.GetValue(backing, static b => new ElemRefBox<T>?[(b.Length + ElementBoxChunk - 1) / ElementBoxChunk][]) is not ElemRefBox<T>?[]?[] chunks)", "runtime bookkeeping: the persistent element-box table of an array backing whose element type has field views (ElemRefBox<T>.OfArrayElement); Go's &a[i] computes an address and allocates nothing"),
        ("ж.ElemRefBox.cs|ElemRefBox<T>?[] chunk = chunks[chunkIndex] ?? Interlocked.CompareExchange(ref chunks[chunkIndex], new ElemRefBox<T>?[Math.Min(ElementBoxChunk, backing.Length - chunkIndex * ElementBoxChunk)], null) ?? chunks[chunkIndex]!;", "runtime bookkeeping: the persistent element-box table of an array backing whose element type has field views (ElemRefBox<T>.OfArrayElement); Go's &a[i] computes an address and allocates nothing"),
        ("ж.NativeDerivation.cs|T[] anchor = new T[0];", "a native-backed slice's anchor: a zero-length identity object that ties a slice built by unsafe.Slice over pinned Go memory to the pointer that holds its pin; Go's unsafe.Slice allocates nothing, and no Go program asks for this object"),
        ("ж.SliceHeaderBox.cs|object?[] held = t_held ??= new object?[Capacity];", "header-view bookkeeping: the four element boxes a thread keeps between the read of a header's Data number and the store that takes it; never a Go-visible backing"),
        ("ж.SliceHeaderBox.cs|public readonly object?[] Boxes = new object?[16];", "header-view bookkeeping: the header boxes whose words their variable does not show yet; never a Go-visible backing"),
        ("PointerWordViews.cs|public readonly NumberView?[] Views = new NumberView?[16];", "pointer-view bookkeeping: the last views of words in C's memory a goroutine was given the slot of, whose stores are written before C is called; never a Go-visible backing"),
        ("ж.PointerTokens.cs|internal WeakReference<object>[] Items = new WeakReference<object>[2];", "pointer-registry bookkeeping: the registrants of one pinned address that were displaced while alive and still pinned there, kept so their numbers keep resolving; registry state, never a Go-visible backing"),
        ("ж.NativeBox.cs|internal static readonly Delegate?[] At = new Delegate?[HasProvenFields ? Unsafe.SizeOf<T>() : 0];", "the field accessors of T proven to land at Go's offsets, one table for each type a native pointer's field is read through, for the life of the process: Go's compiler writes the offset into the instruction"),
        ("GoHeapNumbers.cs|private static readonly Marked?[] s_latestMarks = new Marked?[64];", "pointer-number bookkeeping: the latest marks of the words whose addresses became numbers; never a Go-visible backing"),
        ("GoHeapNumbers.cs|marks = s_marks.GetOrAdd(block, static _ => new uint[WordsInABlock / WordsInACell]);", "pointer-number bookkeeping: one table of marks for each 4 MB of the collector's memory that a number was taken in; never a Go-visible backing"),
        ("PointerWordViews.cs|internal readonly object?[] Made = new object?[words.Length]; // each word as this view made it", "pointer-view bookkeeping: the words a view of a []*A made for its elements, kept to see a word the program stored; Go reads the slice itself"),
        ("PointerWordViews.cs|object?[] unknown = new object?[length];", "pointer-view bookkeeping: the pointers those words were made from, kept to see an element that changed; Go reads the slice itself"),
        ("PointerWordViews.cs|object?[] added = new object?[words.Length]; // the *A of each word, resolved before the slice changes", "pointer-view bookkeeping: the staging of an append through such a view; the slice it grows is charged by ReflectGrow"),
    ];

    private static readonly Regex[] s_rawForms =
    [
        new(@"\bnew\s+[A-Za-z_][\w.<>, ?]*\[\s*[^\]\s][^\]]*\]", RegexOptions.Compiled),
        new(@"\.ToArray\(\)", RegexOptions.Compiled),
        new(@"\bGC\.Allocate(?:Uninitialized)?Array\b", RegexOptions.Compiled),
        new(@"\bEncoding\.UTF8\.GetBytes\(", RegexOptions.Compiled),
    ];

    private static string GolibRoot([CallerFilePath] string thisFile = "") =>
        Path.GetFullPath(Path.Combine(Path.GetDirectoryName(thisFile)!, "..", "..", "core", "golib"));

    [TestMethod]
    public void NoUncountedBackingAllocations()
    {
        string root = GolibRoot();

        if (!Directory.Exists(root))
            Assert.Inconclusive($"golib source not found at {root}; this guard reads the source tree it was built from");

        List<string> found = ScanGolib(root);
        List<string> allowed = ByDesign.Concat(Infrastructure).Select(entry => entry.Site).ToList();

        List<string> unlisted = MultisetMinus(found, allowed);
        List<string> stale = MultisetMinus(allowed, found);

        StringBuilder message = new();

        if (unlisted.Count > 0)
        {
            message.AppendLine($"{unlisted.Count} raw backing allocation(s) in golib bypass AllocationCounter and are not allow-listed; " +
                "route each through AllocationCounter.NewArray/CopyOf/Materialize/Utf8ToBytes, or list it BY NAME, with its reason, in ByDesign (b) or Infrastructure (c):");

            foreach (string site in unlisted)
                message.AppendLine($"    \"{site}\",");
        }

        if (stale.Count > 0)
        {
            message.AppendLine($"{stale.Count} allow-list entr(y/ies) match no site any more (routed, moved or edited); remove or update them:");

            foreach (string site in stale)
                message.AppendLine($"    \"{site}\",");
        }

        if (message.Length > 0)
            Assert.Fail(message.ToString());
    }

    [TestMethod]
    public void AllowListEntriesCarryAReason()
    {
        foreach ((string site, string reason) in ByDesign.Concat(Infrastructure))
            Assert.IsFalse(string.IsNullOrWhiteSpace(reason), $"allow-list entry without a reason: {site}");
    }

    // The scanner must be able to fail: each raw form is found in live code, and none is found inside a
    // comment or a string literal.
    [TestMethod]
    public void ScannerSeesEveryRawFormAndIgnoresCommentsAndStrings()
    {
        string source = string.Join("\n",
            "byte[] a = new byte[n];",
            "var b = span.ToArray();",
            "var c = GC.AllocateUninitializedArray<int>(4);",
            "var d = Encoding.UTF8.GetBytes(s);",
            "// byte[] e = new byte[n];",
            "/* var f = x.ToArray();",
            "   still a comment */ int g = 1;",
            "string h = \"new byte[n] .ToArray()\";",
            "public new ref T this[nint index] => ref x;");

        List<string> found = ScanSource("probe.cs", source);

        Assert.AreEqual(4, found.Count, "the scanner must find exactly the four live raw forms: " + string.Join(" | ", found));
    }

    private static List<string> ScanGolib(string root)
    {
        List<string> found = [];

        foreach (string file in Directory.EnumerateFiles(root, "*.cs", SearchOption.AllDirectories))
        {
            string relative = Path.GetRelativePath(root, file).Replace('\\', '/');

            if (relative.StartsWith("bin/") || relative.StartsWith("obj/") || relative.Contains("/Generated/") ||
                relative.StartsWith("Generated/") || relative == "AllocationCounter.cs")
                continue;

            found.AddRange(ScanSource(relative, File.ReadAllText(file)));
        }

        found.Sort(StringComparer.Ordinal);

        return found;
    }

    // Strips comments, string literals and char literals (keeping line structure), then reports one key per
    // raw form found on a line.
    internal static List<string> ScanSource(string relative, string source)
    {
        List<string> found = [];
        string[] originalLines = source.Replace("\r\n", "\n").Split('\n');
        string[] codeLines = StripNonCode(source.Replace("\r\n", "\n")).Split('\n');

        for (int i = 0; i < codeLines.Length; i++)
        {
            foreach (Regex form in s_rawForms)
            {
                foreach (Match match in form.Matches(codeLines[i]))
                {
                    // `public new ref T this[nint index]` is an indexer declaration with a `new` modifier.
                    if (match.Value.Contains("this["))
                        continue;

                    found.Add($"{relative}|{Normalize(originalLines[i])}");
                }
            }
        }

        return found;
    }

    private static string Normalize(string line) => Regex.Replace(line.Trim(), @"\s+", " ");

    private static string StripNonCode(string source)
    {
        StringBuilder code = new(source.Length);
        int i = 0;

        while (i < source.Length)
        {
            char c = source[i];

            if (c == '/' && i + 1 < source.Length && source[i + 1] == '/')
            {
                while (i < source.Length && source[i] != '\n')
                    i++;
            }
            else if (c == '/' && i + 1 < source.Length && source[i + 1] == '*')
            {
                i += 2;

                while (i < source.Length && !(source[i] == '*' && i + 1 < source.Length && source[i + 1] == '/'))
                {
                    if (source[i] == '\n')
                        code.Append('\n');

                    i++;
                }

                i += 2;
            }
            else if (c == '@' && i + 1 < source.Length && source[i + 1] == '"')
            {
                i += 2;

                while (i < source.Length && !(source[i] == '"' && (i + 1 >= source.Length || source[i + 1] != '"')))
                {
                    if (source[i] == '"')
                        i++;

                    if (source[i] == '\n')
                        code.Append('\n');

                    i++;
                }

                code.Append("\"\"");
                i++;
            }
            else if (c == '"' || c == '\'')
            {
                char quote = c;
                i++;

                while (i < source.Length && source[i] != quote && source[i] != '\n')
                {
                    if (source[i] == '\\')
                        i++;

                    i++;
                }

                code.Append(quote).Append(quote);
                i++;
            }
            else
            {
                code.Append(c);
                i++;
            }
        }

        return code.ToString();
    }

    private static List<string> MultisetMinus(List<string> left, List<string> right)
    {
        Dictionary<string, int> counts = right.GroupBy(site => site).ToDictionary(group => group.Key, group => group.Count());
        List<string> result = [];

        foreach (string site in left)
        {
            if (counts.TryGetValue(site, out int remaining) && remaining > 0)
                counts[site] = remaining - 1;
            else
                result.Add(site);
        }

        return result;
    }
}
