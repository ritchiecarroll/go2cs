// ж.InterfaceHeaderBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using go.golib;

namespace go;

/// <summary>
/// The INTERFACE-HEADER reinterpretation: <c>(*eface)(unsafe.Pointer(&amp;i))</c> over an interface variable, Go's
/// (Type, Data) view of it, emitted as <c>Ꮡi.Reinterpret&lt;any, eface&gt;()</c>. protobuf's protoreflect reads it
/// (<c>typeOf</c>, <c>valueOfIface</c>) and writes it whole (<c>getIface</c>); reflect2 reads it, and its go2cs fork
/// writes it whole (COORD ruling 2026-12-06, option 1).
/// </summary>
/// <remarks>
/// <para>
/// An interface here is one object reference, not Go's two words, so the address route refused the pair ("its CLR
/// layout is not its Go layout"). This box MATERIALIZES the header from the live interface, anew when it changed (HeaderViewBox), as the
/// slice and string header boxes do:
/// </para>
/// <list type="bullet">
/// <item>TYPE is an <c>unsafe.Pointer</c> to the canonical <c>*abi.Type</c> of the dynamic type, the descriptor
/// <c>reflect.TypeOf</c> hands out, so one type has one word and reflect2's <c>unpackEFace(x).rtype ==
/// unpackEFace(reflect.TypeOf(x)).data</c> holds. golib is below <c>internal/abi</c>, which registers the descriptor
/// provider (<see cref="InterfaceHeaders.Register"/>); a nil interface reads nil.</item>
/// <item>DATA of a Go POINTER is the pointer itself, the box. A named pointer type (<c>type P *T</c>), which go2cs emits
/// as a generated struct over the <c>ж&lt;T&gt;</c>, is a pointer too: its Data is the box the struct holds, nil
/// for P's nil, so <c>unpackEFace(P(p)).data == unsafe.Pointer(p)</c> as in Go (COORD 2026-12-08). Every other dynamic
/// type reads a pointer to a fresh box holding a copy of the value. That box is new on each read, so such a Data word has no stable identity, where Go's
/// is stable per interface value. A map, chan, func or one-pointer struct, a DIRECT interface type in Go, reads this
/// way too: its Go word is the value itself, which golib's reference types cannot be an unsafe.Pointer to. The word of
/// a map, chan or func still has the one NUMBER Go's has (<see cref="InterfaceWordCopy"/>).</item>
/// </list>
/// <para>
/// WRITES commit through <see cref="OnHeaderStore"/>: a WHOLE store, <c>*(*eface)(unsafe.Pointer(&amp;i)) = h</c>,
/// which the converter emits as <see cref="HeaderStore.Store{T}"/>. The interface becomes the value the two words name:
/// nil for a nil Type; for a pointer type, the box Data carries (nil Data, that type's nil pointer), wrapped into the
/// class of a named pointer type, whose nil is that type's canonical nil instance; otherwise a copy of
/// the value Data's box holds. A Data word that carries no box, the number reflect hands out (<c>Value.UnsafePointer</c>),
/// names the box that number resolves to, as reflect.NewAt resolves it, so the header and reflect are one pointer family
/// (COORD 2026-12-07). A Data word that points at a struct, under a pointer to the type of the node at the struct's
/// offset 0 (its first field), names that node, as reflect.NewAt resolves it (COORD 2026-12-18). A Data whose value is of
/// the Type's own kind, a float64 beside <c>type LNumber float64</c>, is that value under the Type (gopher-lua,
/// 2026-12-24), and a number of another kind and the same size gives its bits. A word this runtime did not mint, a Data
/// whose value is not of the Type, and a value that does not implement a non-empty source interface are refused by name.
/// </para>
/// <para>
/// A FIELD store (<c>e.rtype = r; e.data = d</c>, reflect2's packEFace) commits too: the converter follows it with
/// <see cref="HeaderStore.Commit{T}"/> wherever the pointer's struct is one its package views an interface through
/// (2026-12-21). One word at a time passes through headers no interface value has: a Type whose Data is still nil, or
/// still the old value's. A header one store left that way is HELD, as the slice header's L2: the header reads back its
/// own words, the interface keeps its last value, and the store of the other word commits the two. If that store leaves
/// words that name no value, it is refused by name, and so is a second store of the same word before the other's. A header
/// never completed changes nothing in the interface, where Go would read the memory at the word as the Type. A store
/// through a field's ADDRESS (<c>p := &amp;e.data; *p = d</c>) is still L1: the box refuses by name on its next access,
/// and says nothing when it is never touched again. A tuple assignment through two views,
/// <c>(*eface)(p).rtype, (*eface)(p).data = r, d</c>, reads both headers before either store: the second commit takes
/// the word it did not store from the first view, or from the interface that view has changed.
/// </para>
/// <para>
/// THE ITAB HEADER (2026-12-22, reflect2's IFaceToEFace, UnsafeIFaceType.UnsafeIsNil and assertType). A NON-EMPTY interface's first word in Go is an
/// <c>*itab</c>, whose second word is the type. A header declared that way, <c>struct{ itab *itab; data unsafe.Pointer }</c>
/// with <c>itab struct{ inter, rtype unsafe.Pointer }</c>, reads a pointer to an itab holding the same type word: nil for a
/// nil interface, and one pointer per (interface type, dynamic type), as in Go. Its first field, Go's <c>*interfacetype</c>, reads nil: golib has no such descriptor. A store takes the type from
/// the itab stored.
/// </para>
/// <para>
/// SCOPE. The source is a variable of <c>any</c> or an interface type, known by its box and that type, so the header is
/// compiled once per header type. <typeparamref name="TDst"/> is a value type with
/// exactly two non-blank instance fields, in declaration order Type then Data: both the <c>unsafe.Pointer</c> class; or,
/// over a non-empty interface only, a pointer to a struct of exactly two <c>unsafe.Pointer</c> fields and an <c>unsafe.Pointer</c>;
/// or, over <c>any</c> only, a <c>uintptr</c> and an <c>unsafe.Pointer</c> (puzpuzpuz/xsync's <c>iface</c>): the Type word's number;
/// or a pointer to another type and an <c>unsafe.Pointer</c> (goccy/go-json's <c>typ *runtime.Type</c>), whose first word is one
/// pointer per descriptor, to compare, keep and store. Over a non-empty interface, where Go has an itab, it is the type
/// too, as an <c>unsafe.Pointer</c> first word is, and an itab's field read through it panics by name.
/// A blank field is admitted only when it is an EMPTY array (protobuf's <c>_ [0]any</c>), so the two words sit at Go
/// offsets 0 and 8. The standard library's own typed shapes (abi.EmptyInterface, runtime's eface: a <c>*abi.Type</c> first word) are
/// not admitted, and nothing in the standard library reaches this box.
/// </para>
/// </remarks>
internal sealed class InterfaceHeaderBox<TDst> : HeaderViewBox<TDst>, IInterfaceHeader, IHeaderView
{
    private static readonly FieldInfo? s_typeField;
    private static readonly FieldInfo? s_dataField;
    private static readonly MethodInfo? s_fromBox;
    private static readonly bool s_typeIsNumber; // the Type word is declared uintptr

    // The itab header: the struct the first word points at, its type word, and the one pointer per (interface type,
    // descriptor) it reads as. Bounded by the program's types.
    private static readonly Type? s_itab;
    private static readonly FieldInfo[]? s_itabFields;
    private static readonly ConcurrentDictionary<(Type face, object descriptor), object>? s_itabs;

    // The type word as a pointer to a struct of the program's own, `struct{ typ *rtype; ptr unsafe.Pointer }`: the pointer's
    // type, and the one pointer per descriptor it reads as.
    private static readonly Type? s_typePointer;
    private static readonly ConcurrentDictionary<object, object>? s_typePointers;

    /// <summary>Whether <typeparamref name="TDst"/> is shaped as an interface's header.</summary>
    internal static readonly bool Applies;

    /// <summary>Whether a variable of the interface type <paramref name="face"/> reads as this header.</summary>
    internal static bool AppliesTo(Type face) =>
        Applies && (face == typeof(object) ? s_itab is null : face.IsInterface && !s_typeIsNumber);

    [DynamicDependency("FromInterfaceWord", "go.unsafe_package.Pointer", "go.unsafe")]
    [UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "The word type is unsafe.Pointer, whose FromInterfaceWord the DynamicDependency on this constructor keeps.")]
    [UnconditionalSuppressMessage("Trimming", "IL2090",
        Justification = "The header struct is referenced by the converted code that reinterprets to it.")]
    static InterfaceHeaderBox()
    {
        Type header = typeof(TDst);

        if (!header.IsValueType || header.IsPrimitive || header.IsEnum)
            return;

        FieldInfo[] fields = GoFieldMetadata.InstanceFields(header);
        List<FieldInfo> words = [];
        List<FieldInfo> blanks = [];

        foreach (FieldInfo field in fields)
        {
            if (typeof(IUnsafePointer).IsAssignableFrom(field.FieldType) && field.FieldType.IsClass ||
                words.Count == 0 && (field.FieldType == typeof(uintptr) || PointeeOf(field.FieldType) is not null))
                words.Add(field);
            else if (field.Name.TrimStart('_').Length == 0 && typeof(IArray).IsAssignableFrom(field.FieldType))
                blanks.Add(field);
            else
                return;
        }

        if (words.Count != 2)
            return;

        Type word = words[1].FieldType;
        Type? itab = ItabOf(words[0].FieldType);
        FieldInfo[]? itabWords = itab is null ? null : GoFieldMetadata.InstanceFields(itab);

        // Without an itab a pointer is the type word itself. The standard library's own headers, whose first word is an
        // *abi.Type, are left to the code written by hand for them.
        bool typeIsNumber = words[0].FieldType == typeof(uintptr);
        Type? typePointer = itab is null && !typeIsNumber && words[0].FieldType != word ? words[0].FieldType : null;

        if (typePointer is not null && (PointeeOf(typePointer) is not { } pointee || pointee.FullName == "go.internal.abi_package+Type"))
            return;

        if (itabWords is not null && (itabWords[0].FieldType != word || itabWords[1].FieldType != word))
            return;

        // A blank array takes Go storage unless it is empty; the converter initializes it with its length.
        if (blanks.Count > 0)
        {
            object zero = Activator.CreateInstance<TDst>()!;

            foreach (FieldInfo blank in blanks)
            {
                if (blank.GetValue(zero) is IArray { Length: not 0 })
                    return;
            }
        }

        MethodInfo? fromBox = word.GetMethod("FromInterfaceWord", BindingFlags.Public | BindingFlags.Static, [typeof(object)]);

        if (fromBox is null || !word.IsAssignableFrom(fromBox.ReturnType))
            return;

        s_typeField = words[0];
        s_dataField = words[1];
        s_fromBox = fromBox;
        s_typePointer = typePointer;
        s_typePointers = typePointer is null ? null : new ConcurrentDictionary<object, object>(ReferenceEqualityComparer.Instance);
        s_typeIsNumber = typeIsNumber;
        s_itab = itab;
        s_itabFields = itabWords;
        s_itabs = itab is null ? null : new ConcurrentDictionary<(Type face, object descriptor), object>();
        Applies = true;
    }

    // The struct S of a ж<S> field that is Go's *itab as reflect2 declares it: exactly two unsafe.Pointer fields.
    private static Type? ItabOf(Type field)
    {
        if (!field.IsGenericType || field.GetGenericTypeDefinition() != typeof(ж<>) ||
            field.GetGenericArguments()[0] is not { IsValueType: true, IsPrimitive: false, IsEnum: false } itab)
        {
            return null;
        }

        FieldInfo[] words = GoFieldMetadata.InstanceFields(itab);

        return words.Length == 2 && Array.TrueForAll(words, static word => word.FieldType.IsClass && typeof(IUnsafePointer).IsAssignableFrom(word.FieldType)) ? itab : null;
    }

    /// <summary>The header of the variable <paramref name="source"/> names, whose type is the interface <paramref name="face"/> (<see cref="AppliesTo"/>).</summary>
    internal static ж<TDst> Mint(IGoReflectBox source, Type face) => new InterfaceHeaderBox<TDst>(source, face);

    /// <summary>
    /// The reverse: the interface <typeparamref name="TFace"/> that the header <paramref name="source"/> points at names, as a
    /// pointer to it (<see cref="InterfaceValueBox{TDst}"/>), or the interface variable that <paramref name="source"/> views.
    /// </summary>
    internal static ж<TFace> MintValue<TFace>(IGoReflectBox source) =>
        source is IHeaderView { Variable: ж<TFace> variable } ? variable : new InterfaceValueBox<TFace>(source, static (box, face) => Mint(box, face));

    IGoReflectBox IHeaderView.Variable => m_source;

    object IInterfaceHeader.Header
    {
        get => Value!;
        set
        {
            Value = (TDst)value;
            OnHeaderStore();
        }
    }

    /// <summary>The header whose words name <paramref name="descriptor"/> and <paramref name="data"/>, as <see cref="InterfaceHeaders.WordSourcesOf"/> gives them.</summary>
    internal static TDst HeaderOf(object? descriptor, object? data)
    {
        object boxed = default(TDst)!;
        s_typeField!.SetValue(boxed, s_fromBox!.Invoke(null, [descriptor]));
        s_dataField!.SetValue(boxed, s_fromBox.Invoke(null, [data]));
        return (TDst)boxed;
    }

    /// <summary>Whether <typeparamref name="TDst"/> is two bare <c>unsafe.Pointer</c> words: no itab in front, and no type word declared as a number or as a pointer to a type.</summary>
    internal static bool IsBare => Applies && s_itab is null && !s_typeIsNumber && s_typePointer is null;

    private readonly IGoReflectBox m_source;  // the interface variable's box, read and written through its untyped slot
    private readonly Type m_face;             // that variable's type
    private TDst m_handedOut = default!;
    private bool m_materialized;
    private bool m_held;         // the header holds words a field store left naming no value, which the interface does not show
    private bool m_typeStored;   // the words field stores have written since a pair of them last named a value
    private bool m_dataStored;
    private object? m_storedOver; // the interface's value after the last field store
    private object? m_read;       // the interface's value the header was last materialized from, or committed

    private InterfaceHeaderBox(IGoReflectBox source, Type face)
    {
        m_source = source;
        m_face = face;
        AllocationCounter.Count();
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the value is materialized on demand, as the other header boxes' is.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The header is the interface variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    // One interface variable, one header pointer: by its box, or by the variable's order token, since the number conversion
    // mints a new alias box for a field each time it reaches it.
    public override bool Equals(ж<TDst>? other) =>
        other is InterfaceHeaderBox<TDst> header && (ReferenceEquals(header.m_source, m_source) || header.PointerOrderToken == PointerOrderToken);

    public override int GetHashCode() => PointerOrderToken.GetHashCode();

    /// <summary>
    /// Commits the header's two words to the interface variable (see the remarks): nil for a nil Type; a pointer type's
    /// box from Data, wrapped for a named pointer type; otherwise a copy of the value Data's box holds. Anything else is
    /// refused by name.
    /// </summary>
    public override void OnHeaderStore()
    {
        object boxed = m_value!;

        if (Commit(TypeWordOf(s_typeField!.GetValue(boxed)), s_dataField!.GetValue(boxed)) is { } reason)
            throw Refusal(reason);

        Release();
        m_read = m_source.ReadBoxSlot();
        m_handedOut = m_value;
        Stale();
    }

    /// <summary>
    /// The commit after a store of ONE word, <c>e.rtype = r</c>: as <see cref="OnHeaderStore"/> where the two words name a
    /// value. Where they do not, the header is held until the other word is stored, and refused by name once both have been.
    /// </summary>
    internal override void OnHeaderFieldStore()
    {
        object boxed = m_value!, handedOut = m_handedOut!;
        object? typeField = s_typeField!.GetValue(boxed), dataWord = s_dataField!.GetValue(boxed);
        object? typeHandedOut = s_typeField.GetValue(handedOut);
        bool typeStored = s_typeIsNumber ? !Equals(typeField, typeHandedOut) : !ReferenceEquals(typeField, typeHandedOut);
        bool dataStored = !ReferenceEquals(dataWord, s_dataField.GetValue(handedOut));

        // A tuple assignment through two views reads both before it stores through either, so the word this view did not
        // store may be the other view's: it is read again, as the one header in Go's memory would give it.
        if (typeStored != dataStored && (HeaderPending.HoldsOther(this) || !ReferenceEquals(m_source.ReadBoxSlot(), m_read)))
        {
            m_value = m_handedOut;
            Stale();
            Refresh();
            boxed = m_value!;

            if (typeStored)
            {
                s_typeField.SetValue(boxed, typeField);
                dataWord = s_dataField.GetValue(boxed);
            }
            else
            {
                s_dataField.SetValue(boxed, dataWord);
                typeField = s_typeField.GetValue(boxed);
            }

            m_value = (TDst)boxed;
        }

        object? typeWord = TypeWordOf(typeField);
        bool again = (dataStored && m_dataStored || typeStored && m_typeStored) && m_held && !IsNilWord(typeWord) && !IsNilWord(dataWord);
        m_typeStored |= typeStored;
        m_dataStored |= dataStored;

        // A Data stored ahead of its Type sits beside a nil Type, which names the nil interface and would drop the Data.
        bool dataFirst = !m_typeStored && IsNilWord(typeWord) && !IsNilWord(dataWord);
        string? reason = dataFirst ? "its Type word is nil" : Commit(typeWord, dataWord);

        bool pair = m_typeStored && m_dataStored;

        // One word stored again beside another value's word: no value came of the first store, and a program that keeps the
        // header's pointer and stores one word for each value it makes has read the old value since. Beside a nil word there
        // was nothing to read, in Go either.
        if (reason is not null && (pair || again))
            throw Refusal(reason);

        // One word that names a value beside the other, a pointer Type beside a nil Data, commits and still counts as the
        // first of a pair, so a second word that names none is refused rather than held.
        if (pair)
            Release();

        // Where the words name no value yet they stay in the header, and the interface keeps its last value.
        m_held = reason is not null;
        m_storedOver = m_read = m_source.ReadBoxSlot();
        m_handedOut = m_value;
        Stale();

        // The next view of the interface, `(*eface)(unsafe.Pointer(&i)).data = d`, takes the held words over.
        if (m_held)
            HeaderPending.Hold(this);
        else
            HeaderPending.Release(this);
    }

    private void Release()
    {
        m_held = false;
        m_typeStored = false;
        m_dataStored = false;
        m_storedOver = null;
        HeaderPending.Release(this);
    }

    // The words another view of the same interface was given and the interface does not show (HeaderPending).
    private void TakeOver(InterfaceHeaderBox<TDst> box)
    {
        (m_value, m_handedOut, m_materialized) = (box.m_value, box.m_handedOut, box.m_materialized);
        (m_held, m_typeStored, m_dataStored, m_storedOver) = (box.m_held, box.m_typeStored, box.m_dataStored, box.m_storedOver);
        m_read = box.m_read;

        // The other view starts again from the interface, or takes the words back.
        (box.m_materialized, box.m_held, box.m_typeStored, box.m_dataStored, box.m_storedOver) = (false, false, false, false, null);
        box.Stale();
    }

    private void RefuseLostStore()
    {
        if (m_materialized && !EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut))
            throw new PanicException($"interface header written through a reinterpretation: a {typeof(TDst).Name} built over an interface had a word stored where nothing commits it, so the interface keeps its old value: through a field's address, in a for clause, beside an assignment to the interface, or in a package that is only handed the header's pointer (store to the field in a statement of its own where that pointer is made, or write the header whole there)");
    }

    // The type word of a header's first field: the field itself, or the type word of the itab it points at, null for a nil one.
    private static object? TypeWordOf(object? field)
    {
        if (s_typePointer is not null)
            return s_fromBox!.Invoke(null, [field is IGoReflectBox { IsNilPointer: false } ? DescriptorIn(field) : null]);

        // A number that names no descriptor stays a number, which Commit refuses.
        if (s_typeIsNumber)
            return InterfaceHeaders.DescriptorNamed(((uintptr)field!).Value) is { } named ? s_fromBox!.Invoke(null, [named]) : new StandardBox<uintptr>((uintptr)field);

        if (s_itab is null)
            return field;

        return field is IGoReflectBox { IsNilPointer: false } itab ? s_itabFields![1].GetValue(itab.ReadBoxSlot()) : null;
    }

    // The first field for a type word minted here: the word, or the pointer to the itab that holds it.
    private object? TypeFieldOf(object? descriptor)
    {
        if (s_typePointer is not null)
        {
            return descriptor is null ? null : s_typePointers!.GetOrAdd(descriptor, static descriptor =>
                ((GoTypeOps.IStorageViews)GoTypeOps.Of(PointeeOf(s_typePointer)!)).CarriedView(descriptor));
        }

        object? word = s_fromBox!.Invoke(null, [descriptor]);

        if (s_typeIsNumber)
            return word is ж<uintptr> { IsNull: false } number ? number.Value : default(uintptr);

        if (s_itab is null)
            return word;

        return descriptor is null ? null : s_itabs!.GetOrAdd((m_face, descriptor), static (_, typeWord) =>
        {
            object itab = GoReflect.DefaultValueOf(s_itab)!;
            s_itabFields![0].SetValue(itab, s_fromBox!.Invoke(null, [null]));
            s_itabFields[1].SetValue(itab, typeWord);
            return GoReflect.NewPointerBox(s_itab, itab);
        }, word);
    }

    // The type descriptor a type word's pointer names. A word read off reflect, `unpackEFace(reflect.TypeOf(x)).data`
    // (reflect2), carries reflect's *rtype, a reinterpret view of the descriptor: its root is the descriptor itself. A pointer
    // to a struct of the program's own that cannot alias the descriptor has its number (GoTypeOps.IStorageViews.CarriedView).
    private static object DescriptorIn(object pointer)
    {
        object root = ReinterpretAliasing.UltimateRoot(pointer);

        // A pointer to a descriptor's first field is a pointer to the descriptor: `struct{ typ *uintptr; ptr unsafe.Pointer }`.
        while (InterfaceHeaders.SystemTypeOf(root) is null && root is IFirstFieldView { FirstFieldParent: { } parent })
            root = ReinterpretAliasing.UltimateRoot(parent);

        return root is IGoReflectBox { NativeAddress: var number } && ManagedPointerTokens.IsTaggedToken(number) && ManagedPointerTokens.Resolve(number) is { } named
            ? ReinterpretAliasing.UltimateRoot(named)
            : root;
    }

    // Writes the value the two words name to the interface variable, or answers why they name none.
    private string? Commit(object? typeWord, object? dataWord)
    {
        object? descriptor = (typeWord as IUnsafePointer)?.RetainedSource is { } carriedType ? DescriptorIn(carriedType) : null;

        if (descriptor is null)
        {
            if (IsNilWord(typeWord))
            {
                m_source.WriteBoxSlot(null);
                return null;
            }

            return NoDescriptor;
        }

        if (InterfaceHeaders.SystemTypeOf(descriptor) is not { } dynamic)
            return NoDescriptor;

        // A named pointer type (`type P *T`) is a pointer too: go2cs emits it as a struct over the ж<T> box, so
        // its Data word is decided as for a *T, against the box type, and the box is then wrapped into the struct.
        bool isPointer = InterfaceHeaders.IsGoPointer(dynamic);
        Type pointerType = dynamic;
        ConstructorInfo? wrapNamedPointer = null;

        if (!isPointer && GoReflect.TryNamedPointerWrapper(dynamic, out Type? wrappedBox, out wrapNamedPointer))
        {
            isPointer = true;
            pointerType = wrappedBox;
        }

        Type? pointeeType = isPointer ? PointeeOf(pointerType) : dynamic;

        // A Data word reflect handed out (`Value.UnsafePointer()`, reflect2's PackEFace over reflect.New) carries no box,
        // only a number its token table registered: it names the box that number resolves to, exactly as reflect.NewAt
        // resolves it, so the header and reflect are one pointer family as they are in Go.
        object? carried = (dataWord as IUnsafePointer)?.RetainedSource;

        if (carried is null && !IsNilWord(dataWord) && pointeeType is not null && dataWord is ж<uintptr> number)
            carried = GoReflect.ResolveNewAtPointee(number.Value.Value, pointeeType);

        // A Data word MOVED off the box it carries, element i of a slice (reflect2's GetIndex and UnsafeIndirect), names
        // what lies there, and never the box.
        if (carried is not null && pointeeType is not null && dataWord is ж<uintptr> { IsNull: false } moved &&
            GoReflect.TryStepped(carried, moved.Value.Value, pointeeType, out object? node))
        {
            if (node is null)
                return $"its Data word points inside a Go value, at no {GoReflect.GoTypeName(pointeeType)} this runtime can reach";

            carried = node;
        }

        object? value;

        if (isPointer)
        {
            // A Go pointer's Data is the pointer: the box itself, or that type's nil pointer.
            // A nil word is nil whatever it carries: the nil word of a map or of a one-pointer struct carries that value's box.
            if (carried is null || IsNilWord(dataWord))
            {
                if (!IsNilWord(dataWord))
                    return "its Data word names no box";

                if (pointeeType is null)
                    return $"its Type names {dynamic.Name}, a pointer with no pointee type";

                // The nil of the dynamic type ITSELF, `(*E)(nil)`: the type ж<E> names is a pointer to E, so its nil is E's
                // nil box. The nil of ж<E> would be a `**E`.
                value = GoTypeOps.Of(pointeeType).NilBox();
            }
            else if (pointerType.IsInstanceOfType(carried))
            {
                value = carried;
            }
            else if (GoReflect.TryConvertPointer(carried, pointerType, out object? viewed) && pointerType.IsInstanceOfType(viewed))
            {
                // Go's Data is any pointer: a box of another pointee is the same storage seen as the Type's pointer, through
                // the reinterpret every unsafe.Pointer cast takes. reflect2 rebuilds a reflect.Type by packing a type word
                // as the Data of reflect's *rtype Type word, and reflect's *rtype IS that view of the descriptor (toRType).
                // A pointee the managed model cannot alias still refuses below.
                value = viewed;
            }
            else if (dataWord is ж<uintptr> word && pointeeType is not null &&
                     GoReflect.ResolveNewAtSource(carried, word.Value.Value, pointeeType) is { } first && pointerType.IsInstanceOfType(first))
            {
                // Go's Data names an ADDRESS, and the Type says what is there: a struct's address under a pointer to the type
                // of the node at its offset 0, its first field (through first fields and first elements), is that node.
                // reflect2's UnsafeStructField.Get packs `&o.inner` under `*int` (Go's FieldByIndex([0, 0]) answers Index
                // [0]), which Go reads as &o.inner.N. reflect.NewAt resolves the same word to the same node, its first step,
                // so the header and reflect stay one pointer family (COORD 2026-12-18, the reflect2 (i) seat).
                value = first;
            }
            else if (pointeeType is not null && (HeaderValues.BoxOf(pointeeType, carried) ?? GoReflect.MapBoxOfWordSlot(carried, pointeeType)) is { } made)
            {
                // reflect2's MakeSlice packs the address of a header struct under *[]T, and its MakeMap the address of a
                // variable that holds the map's word under *map[K]V.
                value = made;
            }
            else
            {
                return $"its Data word is a {carried.GetType().Name} where the Type names {dynamic.Name}";
            }

            // P's nil is the type's canonical nil instance, as a converted `P(nil)` is; a live box goes in as `P(box)`.
            if (wrapNamedPointer is not null)
                value = value is INilPointer { IsNilPointer: true } ? GoReflect.CanonicalNilPointer(dynamic) : wrapNamedPointer.Invoke([value]);
        }
        else if (InterfaceHeaders.IsUnsafePointer(dynamic))
        {
            // unsafe.Pointer is one pointer word, so its Data word is the value.
            if (IsNilWord(dataWord))
                System.Runtime.CompilerServices.RuntimeHelpers.RunModuleConstructor(dynamic.Module.ModuleHandle);

            value = IsNilWord(dataWord) ? TypedNilOfExtensions.UnsafePointerNil : dataWord;
        }
        else if (GoReflect.TryUnsafePointerWrapper(dynamic, out ConstructorInfo? wrapUnsafePointer))
        {
            value = wrapUnsafePointer.Invoke([IsNilWord(dataWord) ? null : dataWord]);
        }
        else if (IsNilWord(dataWord) && typeof(Delegate).IsAssignableFrom(dynamic))
        {
            // A nil func's Data word is nil and carries no box. Its type is all there is to it.
            value = GoReflect.CanonicalNilFunc(dynamic);
        }
        else if (IsNilWord(dataWord) && InterfaceHeaders.OneWordZeroOf(descriptor) is { } zero)
        {
            // So is the nil word of any other type that is one pointer word: a map, a chan, a one-pointer array or struct.
            value = zero;
        }
        else
        {
            // A word loaded from a map, chan or func variable equals the Data word, whose box holds a copy, but carries the
            // value itself, or for a func only the number (unsafe.Pointer.OfFunc).
            if (carried is IGoReflectPointer pointee)
            {
                value = pointee.ReadReflectSlot();
            }
            else
            {
                value = InterfaceHeaders.OneWordValueOf(carried, dataWord is ж<uintptr> held && !IsNilWord(dataWord) ? held.Value.Value : 0);

                if (value is null)
                    return "its Data word names no value";
            }

            // Go reads the word as the Type: one map, chan or func under another type of the same underlying type.
            // Or as the array or struct that is that one word: reflect2's UnsafeIndirect of a `struct{ P *T }` packs the P.
            if (value is not null && !dynamic.IsInstanceOfType(value))
            {
                value = InterfaceHeaders.OneWordValueAs(value, dynamic) ??
                        InterfaceHeaders.OnePointerValueOf(descriptor, dynamic, carried, dataWord is ж<uintptr> { IsNull: false } one ? one.Value.Value : 0) ??
                        value;
            }

            // Or as the type of the node at the struct's offset 0, as a pointer Type is above. json-iterator hands a struct's
            // address to the encoder of its first field, whose packEFace stores it under that field's type (client_golang's
            // queryResult, whose first field is a ValueType with its own MarshalJSON).
            if (value is not null && !dynamic.IsInstanceOfType(value) && dataWord is ж<uintptr> { IsNull: false } address &&
                GoReflect.ResolveNewAtSource(carried, address.Value.Value, dynamic) is IGoReflectPointer node0)
                value = node0.ReadReflectSlot();

            // Or as a type of the same kind, whose value is the same word: gopher-lua keeps its numbers in a []float64 and stores
            // an element's address beside the Type word of `type LNumber float64`. An array's length may differ, so it refuses.
            if (value is not null && !dynamic.IsInstanceOfType(value) && GoReflect.KindOf(dynamic) is var kind && kind != GoReflect.Array &&
                kind == GoReflect.KindOf(value.GetType()) && GoReflect.TryConvertTo(value, dynamic, out object? named))
                value = named;

            // Or as a number of another kind and the same size, whose bits are read as the Type: an int64 under a float64.
            // One of another size is refused: the variable's own words would then keep less than the header was given.
            if (value is not null && !dynamic.IsInstanceOfType(value) && IsNumber(dynamic) && IsNumber(value.GetType()) &&
                GoReflect.GoSizeOf(dynamic) == GoReflect.GoSizeOf(value.GetType()) &&
                GoReflect.TryConvertPointer(carried, GoTypeOps.Of(dynamic).NilBox().GetType(), out object? bits) && bits is IGoReflectPointer view)
                value = view.ReadReflectSlot();

            if (value is not null && !dynamic.IsInstanceOfType(value))
                return $"its Data word holds a {value.GetType().Name} where the Type names {dynamic.Name}";
        }

        // Into `any` the value goes as it is; into a non-empty interface through golib's own assertion, which wraps it as
        // emitted code's conversions do (reflect.Type holds a *rtype through its adapter).
        object? committed = value;

        if (value is not null && m_face != typeof(object) && !builtin.TryTypeAssert(value, m_face, out committed))
            return $"the value's type {dynamic.Name} does not implement {GoReflect.GoTypeName(m_face)}";

        m_source.WriteBoxSlot(committed);
        return null;
    }

    // The words are those of the interface value read last, and no other view of the variable holds words for this one.
    protected override bool IsCurrent() =>
        ReferenceEquals(m_source.ReadBoxSlot(), m_read) && !HeaderPending.HoldsOther(this) && EqualityComparer<TDst>.Default.Equals(m_value, m_handedOut);

    protected override void Build()
    {
        RefuseLostStore();

        if (HeaderPending.Take(this) is { } earlier)
        {
            TakeOver(earlier);
            RefuseLostStore();
        }

        // ReadBoxSlot reads the slot: an interface variable holding nil is a real slot, which Value refuses as a nil dereference.
        object? value = m_read = m_source.ReadBoxSlot();

        // A held header shows its own words until the variable moves under it: then the variable's words win, as a direct
        // assignment to a Go interface overwrites its header.
        if ((m_typeStored || m_dataStored) && !ReferenceEquals(value, m_storedOver))
            Release();

        if (m_held)
            return;

        object boxed = default(TDst)!;

        if (value is not null)
        {
            // The Data word is the GO value the interface holds, not a carrier around it (InterfaceHeaders.WordSourcesOf).
            (object descriptor, object? dataBox) = InterfaceHeaders.WordSourcesOf(value, typeof(TDst), m_face);

            s_typeField!.SetValue(boxed, TypeFieldOf(descriptor));
            s_dataField!.SetValue(boxed, s_fromBox!.Invoke(null, [dataBox]));
        }
        else
        {
            s_typeField!.SetValue(boxed, TypeFieldOf(null));
            s_dataField!.SetValue(boxed, s_fromBox!.Invoke(null, [null]));
        }

        m_value = (TDst)boxed;
        m_handedOut = m_value;
        m_materialized = true;
    }

    private static bool IsNumber(Type type) => GoReflect.KindOf(type) is >= GoReflect.Int and <= GoReflect.Complex128;

    private const string NoDescriptor = "its Type word is not a type descriptor this runtime minted";

    // The E of a Go pointer type: the type argument of the ж<E> it is or derives from.
    private static Type? PointeeOf(Type pointer)
    {
        for (Type? type = pointer; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    // unsafe.Pointer is a box of its number (StringHeaderBox reads it the same way): nil is a null reference or number 0.
    private static bool IsNilWord(object? word) => word is null || word is ж<uintptr> number && (number.IsNull || number.Value.Value == 0);

    private PanicException Refusal(string reason)
    {
        m_materialized = false;
        Release();
        Stale();

        return new PanicException($"interface header not committed: a {typeof(TDst).Name} stored over a {GoReflect.GoTypeName(m_face)} names no interface value, because {reason}");
    }
}

