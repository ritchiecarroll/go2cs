// GoReflect.InteriorAlias.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Runtime.InteropServices;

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
// DIRECT conversion already builds, where the node and T both hold references or neither does, the two CLR sizes
// are equal and ReinterpretAliasing.HoldsForRoot holds. Every other refusal above stands: a smaller node (int32
// asked as int64), a node holding a reference asked as a type holding none (a pointer slot asked as int64), and
// every remainder inside a scalar.
// reflect.NewAt keeps the exact walk.
// Provenance, 2026-12-10. Owner ruling, relayed by COORD (181212Z): "Yes on go-toml and other fixes in train 34", which
//      COORD's order states covers reversing this exactness ruling for (b). The consumer is json-iterator's
//      reflect2 field access over a defined integer field (`type MyInt int64` read through *int64), which panicked
//      at the refusal ("dereference of a managed pointer with no address (*Int64 over 0x8...)"); priced in P5's
//      C45-REACH-PRICING (W1), row UnsafeInteriorReach cases 6-9.
//      Pun scope: EQUAL CLR size, ruled right by COORD (210931Z) beside the owner's words. A node smaller or larger
//      than T is not punned (an int32 read as int64 would read a neighbour's bytes; a wider node would answer half
//      of itself), so only a same-width reinterpretation is admitted.
// Provenance, 2026-12-21. The reference-free clause is dropped for a pair that BOTH hold references: json-iterator
//      reads a field of its own RawMessage as encoding/json's (config.go, both `[]byte` underneath), and the refusal
//      ended Marshal of any struct with such a field. HoldsForRoot is the rule that keeps it sound: the two CLR
//      layouts are field for field the same, so each reference is read as the reference it is.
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
    /// offset, or a slice element's token plus whole strides; and the resolution is the interior-alias walk above, which
    /// answers only where the Go offset lands exactly on a <paramref name="target"/>-typed node. A token whose box has been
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
        object? node = null;

        if (ManagedPointerTokens.Resolve(number) is not null)
        {
            node = ManagedPointerTokens.ResolveWhere(number, box => ResolveInteriorAlias(box, 0, target, out _));
        }
        else if (ManagedPointerTokens.IsTokenArithmetic(number) &&
                 ManagedPointerTokens.ResolveArithmeticBase(number, out nuint offset) is not null)
        {
            node = ManagedPointerTokens.ResolveWhere(number - offset, box => ResolveInteriorAlias(box, offset, target, out _));
        }

        // The element-stride step the number conversion takes (ж.ElementStorage.cs): `&s[0]` plus i strides is element i,
        // which no walk down from element 0 reaches. reflect2's UnsafeGetIndex hands such a number to an interface header.
        return node ?? (global::go.golib.ElementStorages.Element(number, out nuint remainder) is { } element ? ResolveInteriorAlias(element, remainder, target, out _) : null);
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
    /// interior-alias walk at offset 0, so a type the source does not hold there is a miss here; a pointee of another
    /// type is <see cref="ReinterpretNewAtSource"/>'s question, asked only after the number's own registrants.
    /// <para>
    /// THE OFFSET-0 INVARIANT IS KEPT BY THE MINT SITES, NOT HERE. A carried managed source whose number is not a tagged
    /// token names offset 0 because every door that mints such a pair mints it so: <c>FromBox</c> and
    /// <c>FromBoxObject</c> (the box's address, native address or transient slot), <c>FromPinnedBox</c> (the pinned
    /// address or the order token), and <c>Pointer.Moved</c> (which re-mints a native box, keeps the source only under
    /// a token this predicate rejects, or carries none). A new door that carries a source under any other number must
    /// keep the invariant or drop the source, or NewAt and the reinterpret below read the wrong storage.
    /// </para>
    /// </remarks>
    public static object? ResolveNewAtSource(object? source, nuint number, Type target)
    {
        if (!sourceNamesOffsetZero(source, number))
            return null;

        // A header view of a slice or a string variable, `s := (*sliceHeader)(p)`, is that variable's address: read as the
        // variable's own type it is the variable (segmentio/encoding's json grows a slice that way).
        return ResolveInteriorAlias(source!, 0, target, out _) ?? (source is IHeaderView view ? ResolveInteriorAlias(view.Variable, 0, target, out _) : null);
    }

    /// <summary>
    /// reflect.NewAt's resolution of a pointer MOVED from the variable it carries: the box over the field or element the
    /// number names in the carried variable's own allocation, or <c>null</c> where the pointer carries none, or one of
    /// another allocation, or the offset does not land exactly on a <paramref name="target"/>.
    /// </summary>
    /// <remarks>
    /// <see cref="ResolveNewAtPointee"/> finds an allocation by the box registered at its base. A pointer to a FIELD
    /// registers the field's own number only, so where nothing had converted a pointer to the whole struct,
    /// <c>unsafe.Pointer(uintptr(unsafe.Pointer(&amp;h.Embedded)) + f.Offset)</c> named no allocation and NewAt answered a zero:
    /// protobuf's reflection read every message and list field of a message held BY VALUE in a struct as absent
    /// (client_golang's constNativeHistogram, 2026-12-22). The conversion <c>(*T)(p)</c> already asks what the pointer
    /// carries (<see cref="ManagedPointerTokens.CarriedAt"/>); this is the same question for NewAt.
    /// </remarks>
    public static object? ResolveNewAtCarried(object? source, nuint number, Type target) =>
        ManagedPointerTokens.CarriedAt(source, number, out nuint offset) is { } root ? ResolveInteriorAlias(root, offset, target, out _) : null;

    /// <summary>
    /// reflect.NewAt over a pointer that carries a box of ANOTHER pointee type: the box viewed as a <paramref name="target"/>
    /// through <see cref="TryConvertPointer"/>, the door Go's <c>(*T2)(p)</c> takes, so the result aliases the source's
    /// storage; <c>null</c> when the pointer does not name its source at offset 0. Where the two pointees have no one
    /// representation the read is refused by name, never answered with a zero value.
    /// </summary>
    /// <remarks>
    /// Go reads the variable the pointer was taken from as <paramref name="target"/>: float64 bits as uint64, the low half
    /// of an int64 as int32 (every target go2cs ships is little-endian), a struct as a struct of the same fields. The
    /// exact resolutions run first (<see cref="ResolveNewAtSource"/>, then the number's registrants in
    /// <see cref="ResolveNewAtPointee"/>), so a container and its first field sharing a number still answer the
    /// container (COORD ruling 2026-12-07, I9-NEWAT-CROSS). A struct's first field starts the struct, so a pointer to
    /// it read as the struct answers the struct even when no pointer to the struct was taken (COORD 2026-12-08,
    /// I9-NEWAT-FIRSTFIELD). The view is <see cref="TryConvertPointer"/>'s, which reaches what go2cs's own cast aliases: a
    /// first-field container, the cast's aliasing arms, and each container outward, FIRSTFIELD's outward step, which the cast
    /// takes on its prefix downcast's miss (I9-CAST-OUTWARD-CONTAINER). A pointer that
    /// carries no source (a number round-tripped through <c>uintptr</c>) keeps NewAt's zero box (docs/KnownIssues.md), but where the
    /// number is a place in a variable that holds a pointer (FieldPlaces): that names the variable or its field, and is read as
    /// above or refused. segmentio/encoding's json reads such an unsafe.Pointer as the map it holds, and the zero box was a nil
    /// map with no message.
    /// </remarks>
    public static object? ReinterpretNewAtSource(object? source, nuint number, Type target, Type pointerType)
    {
        // The number names a variable or a field that holds a pointer, or one beside a pointer: read as if the pointer carried it.
        source ??= global::go.golib.FieldPlaces.NamedBy(number);

        // Not the number of a slice, map, channel or func (the identity band): it is no variable's.
        if (source is null && (ManagedPointerTokens.IsTaggedToken(number) && !ManagedPointerTokens.IsIdentityToken(number) || go.golib.GoHeapNumbers.IsReference(number)))
            throw new PanicException($"go2cs: reflect.NewAt: the number of a variable that holds a pointer read as *{GoTypeName(target)}: nothing holds that variable still, so the read is refused rather than answered with a zero value");

        if (!sourceNamesOffsetZero(source, number))
            return null;

        // The view door an interface header's store takes too, so the two read one pointer family (COORD 2026-12-08).
        if (TryConvertPointer(source, pointerType, out object? viewed) && pointerType.IsInstanceOfType(viewed))
            return viewed;

        throw new PanicException($"go2cs: reflect.NewAt: a pointer to {GoTypeName(boxPointeeType(source!.GetType()))} read as *{GoTypeName(target)}: the two types have no one representation in managed storage, so the read is refused rather than answered with a zero value");
    }

    /// <summary>
    /// A box over the map of type <paramref name="target"/> whose word the live <c>unsafe.Pointer</c> variable
    /// <paramref name="source"/> points to holds, one map, so the entries are shared; or <c>null</c>.
    /// </summary>
    /// <remarks>
    /// reflect2's UnsafeMakeMap answers <c>&amp;m</c> for the word makemap made, and MakeMap packs it under
    /// <c>*map[K]V</c>. In Go the variable's word IS the map; here it is the word that carries it.
    /// </remarks>
    public static object? MapBoxOfWordSlot(object? source, Type target) => KindOf(target) == Map ? BoxOfWordSlot(source, target) : null;

    /// <summary>
    /// A box over the value of type <paramref name="target"/>, a map, a channel, a func, or a struct or array of one
    /// pointer, whose word the live <c>unsafe.Pointer</c> variable <paramref name="source"/> points to holds; or <c>null</c>.
    /// </summary>
    /// <remarks>
    /// In Go such a value is one word, and an interface holds that word itself. So <c>p</c>, the data word of an interface
    /// that holds a map, is the map, and <c>*(*map[K]V)(unsafe.Pointer(&amp;p))</c> reads it (segmentio/encoding's json).
    /// Here p carries the map, or the copy of the value the interface's data word names.
    /// </remarks>
    public static object? BoxOfWordSlot(object? source, Type target)
    {
        if (source is not IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } slot ||
            boxPointeeType(source.GetType()) is not { IsClass: true } word || !typeof(IUnsafePointer).IsAssignableFrom(word))
            return null;

        int kind = KindOf(target);
        bool isWord = kind == Map || kind == Chan || kind == Func;

        if (!isWord && kind != Struct && kind != Array)
            return null;

        // A nil unsafe.Pointer is a null one, or one of number 0.
        IUnsafePointer? held = slot.ReadBoxSlot() as IUnsafePointer;

        // A struct of one pointer. An array's type says no length, so of an array only an interface's copy is read.
        bool isOnePointer = kind == Struct && GoIsDirectIface(target, null);

        if (held?.RetainedSource is not { } carried)
            return (isWord || isOnePointer) && held is null or INilPointer { IsNilPointer: true } ? NewPointerBox(target, ZeroValueOf(target)) : null;

        // The library reads a defined map type as the map: `(*map[string]string)` over a `type Labels map[string]string`.
        if (carried is IMap or IChannel or Delegate)
        {
            return isWord ? golib.InterfaceHeaders.OneWordValueAs(carried, target) is { } same ? NewPointerBox(target, same) : null :
                   isOnePointer ? golib.InterfaceHeaders.OnePointerBox(target, carried) : null;
        }

        // The copy of the value that an interface's data word names, or the pointer itself.
        if (carried is not IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } copy)
            return null;

        if (!isWord && golib.InterfaceHeaders.OnePointerIn(carried) is null)
            return isOnePointer ? golib.InterfaceHeaders.OnePointerBox(target, carried) : null;

        if (copy.ReadBoxSlot() is not { } value)
            return null;

        if (target.IsInstanceOfType(value))
            return NewPointerBox(target, value);

        if (!isWord)
            return null;

        // A struct or an array of one map, channel or func: the interface's word is that one. segmentio/encoding's json gives
        // the word of a struct of one map to the map's encoder. The word is nil where the one it holds is.
        if (KindOf(value.GetType()) is Struct or Array)
        {
            if (golib.InterfaceHeaders.OnePointerIn(carried) is not { } one)
                return held is INilPointer { IsNilPointer: true } ? NewPointerBox(target, ZeroValueOf(target)) : null;

            value = one;
        }

        return golib.InterfaceHeaders.OneWordValueAs(value, target) is { } typed ? NewPointerBox(target, typed) : null;
    }

    /// <summary>
    /// Whether an <c>unsafe.Pointer</c>'s <paramref name="number"/> has been moved off the box it carries, and if so the
    /// box of the <paramref name="target"/> there, in <paramref name="node"/>, or <c>null</c> when this runtime reaches none.
    /// </summary>
    /// <remarks>
    /// reflect2's UnsafeGetIndex answers <c>unsafe.Pointer(uintptr(header.Data) + i*size)</c> and hands it to an interface
    /// header as its Data word. Arithmetic keeps the box it started from (<c>unsafe.Pointer.Moved</c>): that box itself
    /// beside a token of its allocation, where it holds a reference and so has no address, or a byte view at the moved
    /// address, over the storage it pinned. Reading the carried box for the pointer answered element 0 for every element.
    /// </remarks>
    internal static bool TryStepped(object carried, nuint number, Type target, out object? node)
    {
        node = null;

        if (ManagedPointerTokens.IsTaggedToken(number))
        {
            if (carried is not IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false })
                return false;

            nuint own = ManagedPointerTokens.CurrentToken(carried);

            // One allocation, another place in it. A map's or a func's word is a number of another allocation.
            if (own == number || (own ^ number) > uint.MaxValue)
                return false;

            node = ResolveNewAtPointee(number, target);
            return true;
        }

        if (carried is not NativeBox<byte> { RetainedSource: not null } view || view.NativeAddress != number || target == typeof(byte))
            return false;

        node = ResolveNewAtPointee(number, target) ?? (GoTypeOps.Of(target) as GoTypeOps.INativeView)?.NativeViewOf(number, view);
        return true;
    }

    // The carried source names offset 0 of a managed box: a non-nil, non-zerobase box with no native address, and a
    // number that is its address rather than a tagged token, or that is the box's own order token or the word of the map
    // or channel the box holds.
    private static bool sourceNamesOffsetZero(object? source, nuint number)
    {
        if (number == 0 || source is not IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false })
            return false;

        return !ManagedPointerTokens.IsTaggedToken(number) || source is INilPointer pointer && pointer.PointerOrderToken == number ||
               ManagedPointerTokens.IsHeldWord(source, number);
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
    /// The machine word at <paramref name="offset"/> of the variable <paramref name="box"/> points to, where Go's layout puts
    /// numbers there and nothing else: <c>*(*unsafe.Pointer)(unsafe.Pointer(&amp;v))</c>, v a struct that begins with an int.
    /// False where the word holds a pointer or reaches past the variable.
    /// </summary>
    internal static bool TryReadNumberWord(object box, nuint offset, out nuint word)
    {
        word = 0;
        Span<byte> bytes = stackalloc byte[IntPtr.Size];

        if (offset == 0 && (box as IUntypedSlotAccess)?.CopyPlainBytes(bytes) == bytes.Length)
        {
            word = MemoryMarshal.Read<nuint>(bytes);
            return true;
        }

        if (boxPointeeType(box) is not { } type || !TryGoSizeOf(type, KindOf(type) == Array ? ArrayDimsOfValue(readBoxValue(box)) : null, out nuint size) ||
            size < offset || size - offset < (nuint)bytes.Length)
            return false;

        // Number by number: `struct{ A, B int32; S string }` holds two in its first word.
        for (int i = 0; i < bytes.Length;)
        {
            if ((ResolveInteriorAlias(box, offset + (nuint)i, typeof(uintptr), out string shape, out object? scalar) ?? scalar) is IUntypedSlotAccess number)
            {
                if (number.CopyPlainBytes(bytes[i..]) is not (> 0 and var count))
                    return false;

                i += count;
            }
            else if (shape.EndsWith(PaddingRefusal, StringComparison.Ordinal))
            {
                bytes[i++] = 0;
            }
            else
            {
                return false;
            }
        }

        word = MemoryMarshal.Read<nuint>(bytes);
        return true;
    }

    // How the walk names an offset that no field covers.
    private const string PaddingRefusal = " refused: offset in padding";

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
    /// The pointer to the <paramref name="target"/> that <paramref name="baseBox"/>'s variable begins with, or <c>null</c>. It
    /// is a question, where <see cref="ResolveInteriorAlias(object, nuint, Type, out string)"/> is a conversion: a field on the
    /// way whose address cannot be made is a no and not a panic.
    /// </summary>
    internal static object? StartOfType(object baseBox, Type target) =>
        resolveInteriorNode(baseBox, 0, target, out _, out _, out _, asks: true);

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

    /// <summary>
    /// The box of the element <paramref name="offset"/> bytes into the array <paramref name="arrayBox"/> points to, with the
    /// bytes left inside that element in <paramref name="remainder"/>; <c>null</c> past the array or for an unknown size.
    /// </summary>
    internal static object? ElementOfArrayBox(object arrayBox, nuint offset, out nuint remainder)
    {
        remainder = offset;

        if (boxPointeeType(arrayBox) is not { } arrayType || ElementType(arrayType) is not { } elemType ||
            ArrayDimsOfValue(readBoxValue(arrayBox)) is not { Length: > 0 } dims ||
            !TryGoSizeOf(elemType, dims.Length > 1 ? dims[1..] : null, out nuint stride) || stride == 0 || offset / stride >= (nuint)dims[0])
        {
            return null;
        }

        remainder = offset % stride;
        return ElementAliasBoxOfBox(inlineElements(arrayBox, arrayType), elemType, (nint)(offset / stride));
    }

    /// <summary>
    /// The outermost value with no reference in it around the byte <paramref name="offset"/> bytes into the variable
    /// <paramref name="baseBox"/> points to, as a pointer to it, and how far into it that byte is; <c>null</c> where the byte is
    /// in a reference, in padding, or in an array kept outside the variable.
    /// </summary>
    internal static object? PlainFieldAt(object baseBox, nuint offset, out nuint inside)
    {
        PlainNode plain = new();
        resolveInteriorNode(baseBox, offset, typeof(void), out _, out _, out _, plain);
        inside = plain.Inside;
        return plain.Node;
    }

    /// <summary>
    /// The pointer to the array of arrays held inline <paramref name="offset"/> bytes into what <paramref name="baseBox"/> points to, as a
    /// pointer to an <paramref name="arrayType"/>, golib's type of it, which does not say its lengths; or <c>null</c>.
    /// </summary>
    internal static object? ResolveInlineRows(object baseBox, nuint offset, Type arrayType) =>
        resolveInteriorNode(baseBox, offset, arrayType, out Type? found, out _, out _, inlineRows: true) is { } pointer && found != arrayType ? pointer : null;

    private sealed class PlainNode
    {
        internal object? Node;
        internal nuint Inside;
    }

    // Whether a node of the layout is one a func store can land on: a func, or the word a func is carried as.
    private static bool isFuncOrWord(Type nodeType)
    {
        return nodeType == typeof(uintptr) || typeof(Delegate).IsAssignableFrom(nodeType);
    }

    // The walk both resolutions share. `target` is the pointee type asked for, or null for the func-or-word slot.
    private static object? resolveInteriorNode(object baseBox, nuint offset, Type? target, out Type? found, out string shape, out object? scalarTerminal, PlainNode? plain = null, bool inlineRows = false, bool asks = false)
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
            if (plain is not null && node is global::go.golib.IFieldHolder { PointeeHoldsReferences: false })
            {
                (plain.Node, plain.Inside) = (node, offset);
                return null;
            }

            if (offset == 0 && (target is null ? isFuncOrWord(nodeType) : nodeType == target))
            {
                found = nodeType;
                return node;
            }

            if (inlineRows && offset == 0 && inlineRowsPointer(node, nodeType, target!) is { } rows)
            {
                found = nodeType;
                return rows;
            }

            node = inlineElements(node, nodeType);

            // An array held inline in its struct is no array<E>, but the pointer to it is one to an array<E>, as &x.f is.
            if (offset == 0 && target is not null && InlineArrayLength(nodeType) > 0 && boxPointeeType(node) == target)
            {
                found = target;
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
                        shape += PaddingRefusal;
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

                    if (asks && !HasFieldAliasBox(node, field))
                        return null;

                    // An inline array of arrays has no pointer for reflection. The walk goes on to an element of one.
                    node = field.IsInlineArray && InlineArrayLength(ElementType(field.Type)) > 0 ? inlineRows ? fieldBox(node, field) : inlineElements(fieldBox(node, field), field.Type) : FieldAliasBox(node, field);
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

                case Slice when offset is 8 or 16 && (target == typeof(nint) || target == typeof(uintptr)):
                {
                    // `(*int)(unsafe.Add(unsafe.Pointer(&b), 8))` is b's length, and 16 its capacity.
                    if (SliceWordBox.Of(node, (int)(offset / 8)) is not { } word)
                    {
                        shape += " refused: a slice with no words of its own";
                        return null;
                    }

                    node = target == typeof(nint) ? word : ((GoTypeOps.IStorageViews)GoTypeOps.Of(target!)).View(word)!;
                    nodeType = target!;
                    dims = null;
                    offset = 0;
                    continue;
                }

                case UnsafePointer when nodeType.IsValueType && offset == 0 && target is not null:
                {
                    // A defined unsafe.Pointer is a wrapper over the pointer, at the same address: `(*unsafe.Pointer)(p)`
                    // with p a *P names the pointer it holds. Its one field has no generated accessor (IGoFieldBoxSource
                    // tables Go fields, and this is none), so FieldAliasBox would emit one, which ends a Native AOT program.
                    GoFieldInfo held = GoFields(nodeType)[0];

                    node = ((GoTypeOps.IStorageViews)GoTypeOps.Of(held.Type)).View(node)!;
                    nodeType = held.Type;
                    dims = null;
                    shape += $".{held.Name}";
                    continue;
                }

                case Pointer when nodeType.IsValueType && offset == 0 && target is not null && TryNamedPointerWrapper(nodeType, out Type? held, out _) && held == target:
                {
                    // A defined pointer type (`type PT *int`) is a wrapper over its box the same way: `(**int)(p)` with p a
                    // *PT names the box it holds. Only that box's own type: the walk goes no further into a pointer.
                    node = ((GoTypeOps.IStorageViews)GoTypeOps.Of(held)).View(node)!;
                    nodeType = held;
                    dims = null;
                    shape += ".*";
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
