// GoReflect.InteriorAlias.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;

namespace go;

// ---------------------------------------------------------------------------------------------
// INTERIOR ALIAS RESOLUTION — Q44 seat (c), M4 (ruled 2026-09-26, ledger 19ab026dca).
//
// THE SITE. reflect's own `setField` writes `*(*V)(unsafe.Add(unsafe.Pointer(&in), offset))` over a
// REFERENCE-BEARING struct S. Such storage has no address, so the number the uintptr operator receives
// is S's box ORDER TOKEN plus a Go-layout byte offset, and before this step both of the operator's
// arms that see it only ever refused: arm 2a at offset 0 (a live token of another pointee type) and
// the token-arithmetic refusal at any other offset.
//
// THE STEP. Given the BASE box and the offset k, walk the base's GO layout — the struct field whose
// [offset, offset + GoSizeOf) contains k (GoFieldOffsets, the same memoized pass that stamps Size_),
// or the array element k / stride — repeating on the remainder. It STOPS only where the remainder is
// 0 AND the node's type IS V (exact System.Type equality), and answers with golib's EXISTING alias
// boxes (FieldAliasBox, reflect's Field(i).Addr() factory, and the element box `at` builds), so the
// write lands in the real field and `&s.f == &s.f` holds across two resolutions.
//
// IT REINTERPRETS NOTHING. Every other outcome — a remainder inside a scalar, a type mismatch (which
// would be a reinterpret), a promoted-embed box hop, padding, an array whose dims are unknown, an
// unknowable layout — answers null, and the operator keeps TODAY's refusal exactly as it was. A
// layout-identical DEFINED type (Go's `type T int64` against `int64`) is a type mismatch here by
// ruling; widening that is a named follow-up, not a silent extension.
//
// THAT RULING IS REVERSED FOR ONE SHAPE, the size-equal pun at the walk's offset-0 terminal (C45-INTERIOR-REACH
// (b), train 34). The walk itself is unchanged and still stops on exact type only; it now also REPORTS the scalar
// node it refused at offset 0, and ж<T>.resolveInterior answers that node through the reinterpret view the
// DIRECT conversion already builds, where the node holds no reference, T holds none, the two CLR sizes are equal
// and ReinterpretAliasing.HoldsForRoot holds. Every other refusal above stands: a smaller node (int32 asked as
// int64), a node holding a reference (a pointer slot asked as int64), and every remainder inside a scalar.
// reflect.NewAt keeps the exact walk.
// Provenance, 2026-12-10. Owner ruling, relayed by COORD (181212Z): "Yes on go-toml and other fixes in train 34", which
//      COORD's order states covers reversing this exactness ruling for (b). The consumer is json-iterator's
//      reflect2 field access over a defined integer field (`type MyInt int64` read through *int64), which panicked
//      at the refusal ("dereference of a managed pointer with no address (*Int64 over 0x8...)"); priced in P5's
//      C45-REACH-PRICING (W1), row UnsafeInteriorReach cases 6-9.
//      Pun scope: EQUAL CLR size, ruled right by COORD (210931Z) beside the owner's words. A node smaller or larger
//      than T is not punned (an int32 read as int64 would read a neighbour's bytes; a wider node would answer half
//      of itself), so only a same-width reinterpretation of one reference-free scalar is admitted.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    /// <summary>
    /// reflect.NewAt's resolution of its pointer: the box over REAL storage that <paramref name="number"/>
    /// names as a <paramref name="target"/>, or <c>null</c> when it names none, and NewAt keeps the zero
    /// box it has always returned.
    /// </summary>
    /// <remarks>
    /// <para>
    /// go-cmp reads an unexported field as <c>reflect.NewAt(f.Type, unsafe.Pointer(v.UnsafeAddr() +
    /// f.Offset)).Elem()</c>. NewAt ignored its pointer, so every such field read as zero and two
    /// structs that differed only there compared equal (cmpopts IgnoreUnexported, IgnoreFields).
    /// </para>
    /// <para>
    /// EXACT ONLY (COORD ruling, 2026-10-04): the number must be a live registered token (or a pinned
    /// address the table still validates), resolved at offset 0, or a live token's own block plus an
    /// offset; and the resolution is the interior-alias walk above, which answers only where the Go
    /// offset lands exactly on a <paramref name="target"/>-typed node. A token whose box has been
    /// collected does not resolve (the table holds boxes WEAKLY), so a stale pointer answers
    /// <c>null</c> too. No token value is minted or changed here.
    /// </para>
    /// </remarks>
    public static object? ResolveNewAtPointee(nuint number, Type target)
    {
        if (number == 0)
            return null;

        // Every live registrant of the number is asked, not only the latest (G2): a container and its first element
        // or field share the number, and the one registered last need not be the one this NewAt names.
        if (ManagedPointerTokens.Resolve(number) is not null)
            return ManagedPointerTokens.ResolveWhere(number, box => ResolveInteriorAlias(box, 0, target, out _));

        if (ManagedPointerTokens.IsTokenArithmetic(number) &&
            ManagedPointerTokens.ResolveArithmeticBase(number, out nuint offset) is not null)
        {
            return ManagedPointerTokens.ResolveWhere(number - offset, box => ResolveInteriorAlias(box, offset, target, out _));
        }

        return null;
    }

    /// <summary>
    /// reflect.NewAt's resolution of a pointer that CARRIES its source: the box over that source's storage as a
    /// <paramref name="target"/>, or <c>null</c> when the pointer does not name its source at offset 0, and NewAt goes on
    /// to resolve the number as before (<see cref="ResolveNewAtPointee"/>).
    /// </summary>
    /// <remarks>
    /// An interface header's Data word (<c>(*eface)(unsafe.Pointer(&amp;i)).data</c>) is minted over the box the interface
    /// holds and keeps it, but its number is the box's TRANSIENT slot address, which no table resolves; so NewAt over it
    /// read a zero, and a store through it landed nowhere (reflect2's addrOf and valueAt; the eface pointer-family seat,
    /// COORD 2026-12-07). The source names offset 0 under the same predicate <c>unsafe.Pointer</c>'s own conversion
    /// uses: a managed, non-nil, non-zerobase box, and a number that is its address rather than a token, or that is
    /// the box's own order token (a box whose pointee holds a reference has no address). Every derivation
    /// (<c>unsafe.Add</c>) replaces the source, so a carried source is never offset. The resolution is the same EXACT
    /// interior-alias walk at offset 0, so a type the source does not hold there is a miss, never a reinterpret.
    /// </remarks>
    public static object? ResolveNewAtSource(object? source, nuint number, Type target)
    {
        if (number == 0 || source is not IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false })
            return null;

        if (ManagedPointerTokens.IsTaggedToken(number) && (source is not INilPointer pointer || pointer.PointerOrderToken != number))
            return null;

        return ResolveInteriorAlias(source, 0, target, out _);
    }

    /// <summary>
    /// reflect.NewAt's door for a pointer to a POINTER array, <c>*[N]*E</c>, over memory the Go runtime did not
    /// allocate: the foreign pointer array E's registered opener builds (NativeArrayOpeners), or <c>null</c> when
    /// <paramref name="number"/> is not such an address or <paramref name="target"/> is not such an array, and NewAt
    /// keeps the zero box it has always returned.
    /// </summary>
    /// <remarks>
    /// <para>
    /// A <c>reflect.NewAt(ArrayOf(N, PointerTo(E)), p)</c> over native words reads the addresses they hold in Go. The
    /// zero box read nil for every element. An E no compilation spells has no registered opener, so it refuses by
    /// name rather than reading nil (G's ruling, 2026-10-19).
    /// </para>
    /// <para>
    /// Only a REAL user address reaches the opener: never a tagged token or a number derived from one, never a pinned
    /// managed object the token table still validates (<see cref="ResolveNewAtPointee"/> answered those first), and
    /// never the runtime's own memory (<see cref="GoOsMemory"/>), whose words are the runtime's own boxes.
    /// </para>
    /// </remarks>
    public static object? OpenNewAtPointerArray(nuint number, Type target, nint[]? dims)
    {
        if (!target.IsGenericType || target.GetGenericTypeDefinition() != typeof(array<>) || dims is not [var length, ..] || length < 0)
            return null;

        Type pointer = target.GetGenericArguments()[0];

        if (!pointer.IsGenericType || pointer.GetGenericTypeDefinition() != typeof(ж<>))
            return null;

        if (number == 0 || ManagedPointerTokens.NamesNoUserMemory(number) || ManagedPointerTokens.IsTokenArithmetic(number) ||
            ManagedPointerTokens.Resolve(number) is not null || GoOsMemory.Owns(number))
            return null;

        return NativeArrayOpeners.OpenPointerArray(pointer.GetGenericArguments()[0], number, length);
    }

    /// <summary>
    /// Resolves the Go interior pointer <c>(*V)(base + offset)</c> to an alias box over the real
    /// storage of <paramref name="baseBox"/>, or returns <c>null</c> when the offset does not land
    /// EXACTLY on a <paramref name="target"/>-typed node of the base's Go layout.
    /// </summary>
    /// <param name="baseBox">The live <c>ж&lt;S&gt;</c> the order token named.</param>
    /// <param name="offset">The Go-layout byte offset from the base.</param>
    /// <param name="target">The requested pointee type V.</param>
    /// <param name="shape">The PATH SHAPE taken (<c>.f[i].g</c>) or, on a refusal, its NAME — the census record.</param>
    internal static object? ResolveInteriorAlias(object baseBox, nuint offset, Type target, out string shape)
    {
        return resolveInteriorNode(baseBox, offset, target, out _, out shape, out _);
    }

    /// <summary>
    /// <see cref="ResolveInteriorAlias(object, nuint, Type, out string)"/>, also reporting in
    /// <paramref name="scalarTerminal"/> the alias box of the SCALAR node the walk refused as a type mismatch at
    /// offset 0 (null for every other outcome), for the size-equal pun the caller decides (header, C45-INTERIOR-REACH (b)).
    /// </summary>
    internal static object? ResolveInteriorAlias(object baseBox, nuint offset, Type target, out string shape, out object? scalarTerminal)
    {
        return resolveInteriorNode(baseBox, offset, target, out _, out shape, out scalarTerminal);
    }

    /// <summary>
    /// Resolves <c>base + offset</c> to the FUNC or WORD slot Go's layout puts exactly there: an alias box whose
    /// pointee is a delegate type or <c>uintptr</c>, and that type in <paramref name="slotType"/>. It is the walk of
    /// <see cref="ResolveInteriorAlias"/> with the pointee type read from the layout instead of asked for, which is
    /// what a func stored through an <c>unsafe.Pointer</c> needs (<c>unsafe.Pointer.StoreFunc</c>;
    /// docs/phase4/DESIGN-interior-pointer-root.md 10.4): the store's own func type says nothing about whether the
    /// slot holds a func or its word. Returns <c>null</c>, with the refusal named in <paramref name="shape"/>, when
    /// the offset lands on anything else.
    /// </summary>
    internal static object? ResolveInteriorFuncSlot(object baseBox, nuint offset, out Type? slotType, out string shape)
    {
        return resolveInteriorNode(baseBox, offset, null, out slotType, out shape, out _);
    }

    // Whether a node of the layout is one a func store can land on: a func, or the word a func is carried as.
    private static bool isFuncOrWord(Type nodeType)
    {
        return nodeType == typeof(uintptr) || typeof(Delegate).IsAssignableFrom(nodeType);
    }

    // The walk both resolutions share. `target` is the pointee type asked for, or null for the func-or-word slot.
    private static object? resolveInteriorNode(object baseBox, nuint offset, Type? target, out Type? found, out string shape, out object? scalarTerminal)
    {
        shape = "";
        found = null;
        scalarTerminal = null;

        if (boxPointeeType(baseBox) is not { } nodeType)
        {
            shape = "refused: unresolvable base";
            return null;
        }

        object node = baseBox;
        nint[]? dims = KindOf(nodeType) == Array ? ArrayDimsOfValue(readBoxValue(baseBox)) : null;

        for (int depth = 0; depth <= MaxLayoutDepth; depth++)
        {
            if (offset == 0 && (target is null ? isFuncOrWord(nodeType) : nodeType == target))
            {
                found = nodeType;
                return node;
            }

            switch (KindOf(nodeType))
            {
                case Struct:
                {
                    if (GoFieldOffsets(nodeType) is not { } offsets)
                    {
                        shape += " refused: unknowable layout";
                        return null;
                    }

                    GoFieldInfo[] fields = GoFields(nodeType);
                    int chosen = -1;

                    for (int i = 0; i < fields.Length; i++)
                    {
                        nint[]? fieldDims = KindOf(fields[i].Type) == Array ? fields[i].ArrayDims : null;

                        // A zero-size field contains no byte, so it can never be the one k lands in.
                        if (!TryGoSizeOf(fields[i].Type, fieldDims, out nuint size) || size == 0)
                            continue;

                        nuint start = (nuint)offsets[i];

                        if (offset >= start && offset - start < size)
                        {
                            chosen = i;
                            break;
                        }
                    }

                    if (chosen < 0)
                    {
                        shape += " refused: offset in padding";
                        return null;
                    }

                    GoFieldInfo field = fields[chosen];

                    // A promoted embed held through a ж<T> box is a SECOND allocation in the managed
                    // model and a contiguous one in Go's: no offset may cross it.
                    if (System.Array.IndexOf(field.BoxHop, true) >= 0)
                    {
                        shape += $" refused: box hop at .{field.Name}";
                        return null;
                    }

                    node = FieldAliasBox(node, field);
                    offset -= (nuint)offsets[chosen];
                    nodeType = field.Type;
                    dims = KindOf(field.Type) == Array ? field.ArrayDims : null;
                    shape += $".{field.Name}";
                    continue;
                }

                case Array:
                {
                    dims ??= DeclaredArrayDims(nodeType);

                    if (dims is not { Length: > 0 } || dims[0] < 0 || ElementType(nodeType) is not { } elemType)
                    {
                        shape += " refused: unknown-dims array";
                        return null;
                    }

                    nint[]? innerDims = dims.Length > 1 ? dims[1..] : null;

                    if (!TryGoSizeOf(elemType, innerDims, out nuint stride) || stride == 0)
                    {
                        shape += " refused: unknowable stride";
                        return null;
                    }

                    nuint index = offset / stride;

                    if (index >= (nuint)dims[0])
                    {
                        shape += " refused: past the array";
                        return null;
                    }

                    node = ElementAliasBoxOfBox(node, elemType, (nint)index);
                    offset -= index * stride;
                    nodeType = elemType;
                    dims = innerDims;
                    shape += $"[{index}]";
                    continue;
                }

                default:
                    if (offset == 0 && target is not null)
                        scalarTerminal = node;

                    shape += offset == 0
                        ? $" refused: type mismatch ({nodeType.Name} is not {target?.Name ?? "a func or a uintptr"})"
                        : " refused: offset inside a scalar";
                    return null;
            }
        }

        shape += " refused: depth";
        return null;
    }

    // The T of the ж<T> a box derives from — the pointee's static Go type.
    private static Type? boxPointeeType(object box)
    {
        for (Type? type = box.GetType(); type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    private static object? readBoxValue(object box) => ReadPointerSlot(box);
}
