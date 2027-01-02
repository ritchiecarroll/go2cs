// ж.HeaderValueBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// A slice or a string read OUT OF a header the program built, <c>*(*string)(unsafe.Pointer(&amp;h))</c> with
/// <c>h := reflect.StringHeader{Data: d, Len: n}</c>: the reverse of <see cref="SliceHeaderBox{TDst}"/> and
/// <see cref="StringHeaderBox{TDst}"/>. The conversion without a copy between <c>string</c> and <c>[]byte</c> that much Go
/// code carries is this shape, and so is gin's <c>*(*[]byte)(unsafe.Pointer(&amp;struct{ string; Cap int }{s, len(s)}))</c>.
/// </summary>
/// <remarks>
/// <para>
/// A golib slice or string is not Go's words, so the address route read a header's words as golib's own struct. Over a
/// header whose Data is a number that was silent, and put a number where .NET expects a reference; over the others it
/// was refused by name. Here the words are read as Go reads them, and the slice or string they name is built the way a header
/// store commits one (<see cref="SliceHeaderBox{TDst}.OnHeaderStore"/>): a run of a Go array is shared, native memory is
/// viewed in place by a slice and copied by a string, and a header that names nothing panics by name.
/// </para>
/// <para>
/// SHAPES. The first field is a <c>uintptr</c>, an <c>unsafe.Pointer</c> or a <c>*T</c>, then an int for the length, then,
/// for a slice, one for the capacity; or, for a slice only, the first field is a string and the second the capacity. An array
/// of <c>uintptr</c>, <c>[3]uintptr{data, len, cap}</c>, is the same words. A string header has no capacity, so a slice read
/// out of one is refused: Go reads whatever follows it. Memory of any other type is refused by <see cref="NativeBox{T}"/>.
/// </para>
/// </remarks>
internal static class HeaderValues
{
    private enum DataWord
    {
        Words,
        Number,
        Pointer,
        Box,
        String
    }

    private sealed record Shape(Type Struct, FieldInfo[] Fields, DataWord Data, bool HasCapacity);

    /// <summary>A header's words, as read: its Data, or the backing and offset of its string, then Len and Cap, and for an array how many it has.</summary>
    internal readonly record struct Words(object? Data, nuint Number, nint Len, nint Cap, nint Count = 3);

    private static readonly ConcurrentDictionary<Type, Shape?> s_shapes = new();
    // A slice or a string, defined types included: what a header can be read as.
    internal static bool IsTarget(Type type) =>
        type.IsValueType && !type.IsPrimitive && !type.IsEnum && (type == typeof(@string) || GoReflect.SliceTypeUnder(type) is not null || GoReflect.KindOf(type) == GoReflect.String);

    private static Shape? ShapeOf(Type header) => s_shapes.GetOrAdd(header, static header =>
    {
        if (header == typeof(array<uintptr>))
            return new Shape(header, [], DataWord.Words, HasCapacity: true);

        if (!header.IsValueType || header.IsPrimitive || header.IsEnum || header.IsGenericType && header.Namespace == "go")
            return null;

        // `type H reflect.SliceHeader` is a struct around the other, and `type H [3]uintptr` one around the array.
        if (GoReflect.DefaultValueOf(header) is { } zero && GoReflect.TryUnwrapWrapperValue(zero, out object? under))
            return ShapeOf(under.GetType());

        if (typeof(IArray).IsAssignableFrom(header))
            return null;

        FieldInfo[] fields = GoFieldMetadata.InstanceFields(header);

        if (fields.Length is not (2 or 3) || Array.Exists(fields[1..], static field => !IsWord(field.FieldType)))
            return null;

        Type first = fields[0].FieldType;

        if (first == typeof(@string))
            return fields.Length == 2 ? new Shape(header, fields, DataWord.String, HasCapacity: true) : null;

        DataWord data;

        if (first == typeof(uintptr))
            data = DataWord.Number;
        else if (first.IsClass && typeof(IUnsafePointer).IsAssignableFrom(first))
            data = DataWord.Pointer;
        else if (first.IsGenericType && first.GetGenericTypeDefinition() == typeof(ж<>))
            data = DataWord.Box;
        else
            return null;

        return new Shape(header, fields, data, HasCapacity: fields.Length == 3);
    });

    private static bool IsWord(Type type) =>
        type == typeof(nint) || type == typeof(nuint) || type == typeof(uintptr) || type == typeof(long) || type == typeof(ulong);

    /// <summary>Whether a <paramref name="header"/> read as a <paramref name="target"/> is a header read as its slice or string.</summary>
    internal static bool Reads(Type header, Type target) => IsTarget(target) && ShapeFor(header, target) is not null;

    /// <summary>
    /// A pointer to the <paramref name="target"/> the header <paramref name="source"/> points at names, or null where it points
    /// at no such header: what an interface whose words are <c>*[]T</c> and <c>&amp;h</c> holds. It does not follow the header,
    /// as <see cref="HeaderValueBox{TDst}"/> does: the type is known only at run time here.
    /// </summary>
    internal static object? BoxOf(Type target, object source)
    {
        if (!IsTarget(target) || source is not IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } box)
            return null;

        if (source is IHeaderView { Variable: var variable } && SliceHeaderViews.PointeeOf(variable.GetType()) == target)
            return variable;

        if (SliceHeaderViews.PointeeOf(source.GetType()) is not { } header || !Reads(header, target))
            return null;

        object? kept = null;
        (source as IHeaderDataCarrier)?.HeaderDataWord(out kept);

        return GoReflect.NewPointerBox(target, Build(header, WordsOf(box.ReadBoxSlot()!), target, ref kept));
    }

    // A string and one int is a header only of a slice. Read as a string, `*(*string)(unsafe.Pointer(&v))` with v an ordinary
    // `struct{ S string; K int }`, the pointer is to the struct's first field, and a store through it reaches v.
    private static Shape? ShapeFor(Type header, Type target) =>
        ShapeOf(header) is { } shape && (shape.Data is not DataWord.String || GoReflect.SliceTypeUnder(target) is not null) ? shape : null;

    internal static Words WordsOf(object header)
    {
        Shape shape = ShapeOf(header.GetType())!;

        while (header.GetType() != shape.Struct && GoReflect.TryUnwrapWrapperValue(header, out object? under))
            header = under;

        if (header is array<uintptr> words)
        {
            slice<uintptr> all = words[..];
            return new Words(null, all.Length > 0 ? all[0].Value : 0, all.Length > 1 ? unchecked((nint)all[1].Value) : -1, all.Length > 2 ? unchecked((nint)all[2].Value) : -1, all.Length);
        }

        object? data = shape.Fields[0].GetValue(header);
        nint len = word(shape.Fields[1]);

        switch (shape.Data)
        {
            case DataWord.String:
                @string text = (@string)data!;
                slice<byte> window = text.UnsafeBackingWindow();
                return new Words(window.m_array, (nuint)window.Low, text.Length, len);

            case DataWord.Number:
                return new Words(null, ((uintptr)data!).Value, len, shape.HasCapacity ? word(shape.Fields[2]) : -1);

            default:
                return new Words(data, 0, len, shape.HasCapacity ? word(shape.Fields[2]) : -1);
        }

        nint word(FieldInfo field) => field.GetValue(header) switch
        {
            nint signed => signed,
            nuint unsigned => unchecked((nint)unsigned),
            uintptr number => unchecked((nint)number.Value),
            long signed => (nint)signed,
            ulong unsigned => unchecked((nint)unsigned),
            _ => -1
        };
    }

    /// <summary>
    /// The <paramref name="target"/> the words of a <paramref name="header"/> name. <paramref name="kept"/> is the box known to
    /// stand behind the Data word, if any, and is left holding the one that answered it: its pin keeps a number valid.
    /// </summary>
    internal static object Build(Type header, Words words, Type target, ref object? kept)
    {
        (_, _, DataWord dataWord, bool hasCapacity) = ShapeOf(header)!;
        Type? sliceType = GoReflect.SliceTypeUnder(target);
        nint len = words.Len;
        nuint number = words.Number;

        if (words.Count < (sliceType is null ? 2 : 3))
            throw refusal($"it has {words.Count} words");

        switch (dataWord)
        {
            // As unsafe.StringData: a literal's bytes are answered as a private copy, so a write through the slice cannot reach it.
            case DataWord.String:
                byte[] bytes = (byte[])words.Data!;
                slice<byte> window = new(bytes, (nint)number, (nint)number + len);
                kept = len == 0 ? null : ReadOnlyStringBacking.TryDataBox(window) ?? builtin.Ꮡ(window, 0);
                number = kept is null ? 0u : 1u;
                break;

            case DataWord.Pointer:
                number = words.Data is ж<uintptr> { IsNull: false } pointer ? pointer.Value.Value : 0;
                kept = (words.Data as IUnsafePointer)?.RetainedSource;
                break;

            case DataWord.Box:
                kept = words.Data is IGoReflectBox { IsNilPointer: false } box ? box : null;
                number = kept is null ? 0u : 1u;
                break;
        }

        HeaderData.Kind kind;
        Array? backing;
        nint index;
        nuint address = 0;

        // `h.Data + n`: the number lies some elements from the box known to stand behind it.
        if (dataWord is DataWord.Number or DataWord.Words && kept is IElementRun && ((INilPointer)kept).StableAddress() is var held && held != number &&
            (HeaderData.TryInterior(kept, held, number, out backing, out index, out bool misaligned) || misaligned))
        {
            kind = misaligned ? HeaderData.Kind.Other : HeaderData.Kind.Run;
        }
        else
        {
            kind = HeaderData.ResolveNumber(number, kept, out backing, out index, out address, out kept);
        }

        HeaderNumberHold.Release(kept);

        if (len < 0)
            throw refusal($"its length is {len}");

        return defined(sliceType is null ? readString(ref kept) : readSlice(ref kept));

        object readString(ref object? kept)
        {
            switch (kind)
            {
                case HeaderData.Kind.Nil or HeaderData.Kind.ZeroBase when len == 0:
                    return default(@string);

                case HeaderData.Kind.Run when backing is byte[] bytes:
                    if (len > bytes.Length - index)
                        throw refusal($"its length, {len}, passes the end of the array its Data points into");

                    return @string.AliasOf(new slice<byte>(bytes, index, index + len));

                case HeaderData.Kind.Native:
                    unsafe
                    {
                        return new @string(new ReadOnlySpan<byte>((void*)address, checked((int)len)));
                    }

                default:
                    throw refusal(unreadable());
            }
        }

        object readSlice(ref object? kept)
        {
            IGoReflectSlice nil = (IGoReflectSlice)GoReflect.DefaultValueOf(sliceType)!;
            nint cap = words.Cap;

            if (!hasCapacity)
                throw refusal("a string header has no capacity, and Go reads the word after it");

            if (cap < len)
                throw refusal($"its capacity, {cap}, is less than its length, {len}");

            // A length that fits under a capacity that does not: the slice gets the capacity that is there, so cap() says that
            // number and not the header's. Go checks neither, and reading the elements is right there (gjson.GetBytes writes the
            // length of one string as the capacity of another); what lies past the memory is nobody's to use.
            switch (kind)
            {
                case HeaderData.Kind.Nil when len == 0:
                    return nil;

                case HeaderData.Kind.ZeroBase when len == 0:
                    return nil.ReflectRebase(((IElementRun)nil.ReflectElementZero()).RunBacking!, 0, 0, 0)!;

                case HeaderData.Kind.Native:
                    return nil.ReflectOverNativeMemory(address, len, cap, NativeDerivation.Kept(kept));

                case HeaderData.Kind.Run when nil.ReflectRebase(backing!, 0, 0, 0) is not null:
                    if (len > backing!.Length - index)
                        throw refusal($"its length, {len}, passes the end of the array its Data points into");

                    return nil.ReflectRebase(backing, index, index + len, index + nint.Min(cap, backing.Length - index))!;

                // Another element type, `h.Len *= 4` over an []int32 read as a []byte, or a number between two elements: the
                // array's memory, viewed in place and held still by the element box the slice keeps. An array of references has
                // no such memory.
                case HeaderData.Kind.Run or HeaderData.Kind.Other when kept is IElementRun { RunBacking: { } run } element && ((INilPointer)kept).StableAddress() is var start && !ManagedPointerTokens.IsTaggedToken(start):
                    long stride = RuntimeHelpers.SizeOf(run.GetType().GetElementType()!.TypeHandle);
                    nuint at = dataWord is DataWord.Number or DataWord.Words || kept is PinnedRuns.HeldRun ? number : start;

                    long there = ((long)start + (run.Length - element.RunIndex) * stride - (long)at) / RuntimeHelpers.SizeOf(sliceType.GetGenericArguments()[0].TypeHandle);

                    if (len > there)
                        throw refusal($"its length, {len}, passes the end of the array its Data points into");

                    return nil.ReflectOverNativeMemory(at, len, (nint)long.Min(cap, there), kept);

                default:
                    throw refusal(unreadable());
            }
        }

        object defined(object value)
        {
            if (value.GetType() == target)
                return value;

            return GoReflect.TryConvertTo(value, target, out object? converted) && converted is not null ? converted : throw refusal("the value cannot be converted to that type");
        }

        string unreadable() => kind switch
        {
            HeaderData.Kind.Nil => "its Data is nil",
            HeaderData.Kind.ZeroBase => "its Data points at no elements",
            HeaderData.Kind.Lost => HeaderData.LostReason,
            HeaderData.Kind.Run => $"its Data points into an array of {GoReflect.GoTypeName(backing!.GetType().GetElementType()!)}",
            _ => "its Data points neither into a Go array nor at native memory"
        };

        PanicException refusal(string reason) =>
            new((@string)$"go2cs: a {GoReflect.GoTypeName(header)} read as a {GoReflect.GoTypeName(target)} names no value that can be built: {reason}");
    }
}

/// <summary>A header box over a slice or a string variable: the variable's box.</summary>
internal interface IHeaderView
{
    /// <summary>The variable's box.</summary>
    IGoReflectBox Variable { get; }

    /// <summary>The pointer to the variable's own word where the header's field <paramref name="field"/> is one, or null.</summary>
    object? WordAt(Delegate field) => null;
}

/// <summary>A header box over a slice, a string or an interface variable, for a pointer to one of the header's fields.</summary>
internal interface IHeaderCommit
{
    /// <summary>Commits the header after a store to one of its fields (<see cref="ж{T}.OnHeaderFieldStore"/>).</summary>
    void CommitField();
}

/// <summary>
/// <c>(*string)(unsafe.Pointer(&amp;h))</c>, the pointer <see cref="HeaderValues"/> answers for a header variable, whether it is
/// converted at once or carried as an <c>unsafe.Pointer</c> first: it follows the header, so a word stored in it later is seen
/// in the next read. A slice or string stored through this pointer stays with the pointer, and the header does not show it.
/// </summary>
internal sealed class HeaderValueBox<TDst> : HeaderViewBox<TDst>, IGoReflectBox, IPointerNumberForwarder, IReinterpretView
{
    /// <summary>Whether <typeparamref name="TDst"/> is a slice or a string.</summary>
    internal static readonly bool IsTarget = HeaderValues.IsTarget(typeof(TDst));

    /// <summary>
    /// The pointer that <paramref name="source"/>, a pointer to a <paramref name="header"/>, is: the variable a header view
    /// views, or one that follows the header struct. Null where the pair is not a header read as its slice or string.
    /// </summary>
    internal static ж<TDst>? TryMint(object? source, Type? header)
    {
        if (source is IHeaderView { Variable: ж<TDst> variable })
            return variable;

        return header is not null && source is IGoReflectBox { IsNilPointer: false, NativeAddress: 0 } box && HeaderValues.Reads(header, typeof(TDst))
            ? new HeaderValueBox<TDst>(box, header)
            : null;
    }

    private readonly IGoReflectBox m_source;
    private readonly Type m_header;
    private HeaderValues.Words m_words;   // the words m_value was built from
    private object? m_kept;               // the box behind their Data
    private bool m_built;

    private HeaderValueBox(IGoReflectBox source, Type header)
    {
        (m_source, m_header) = (source, header);
        AllocationCounter.Count();
    }

    private HeaderValues.Words WordsNow => HeaderValues.WordsOf(m_source.ReadBoxSlot()!);

    protected override bool IsCurrent() => WordsNow == m_words;

    protected override void Build()
    {
        HeaderValues.Words words = WordsNow;

        // The same number names what it named before; a new one is asked for, of the header it was read from first.
        object? kept = m_built && words.Number == m_words.Number ? m_kept : null;

        if (kept is null)
            (m_source as IHeaderDataCarrier)?.HeaderDataWord(out kept);

        m_value = (TDst)HeaderValues.Build(m_header, words, typeof(TDst), ref kept);
        (m_words, m_kept, m_built) = (words, kept, true);
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the value is built on demand, as the other header boxes' are.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The header variable seen through another type, so it orders and compares as that variable's box.</summary>
    public override nuint PointerOrderToken => ((INilPointer)m_source).PointerOrderToken;

    internal override ulong AllocationId => ((IAllocationIdentity)m_source).AllocationId;

    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    private protected override object? ViewSource => m_source;

    private protected override object CopyOver(object? source, nuint address) => new HeaderValueBox<TDst>((IGoReflectBox)source!, m_header);

    // `unsafe.Pointer(p)` is the header's address, and reads nothing out of the header.
    nuint IGoReflectBox.TransientSlotAddress() => m_source.TransientSlotAddress();

    nuint IGoReflectBox.NativeArgumentAddress() => m_source.NativeArgumentAddress();

    // Converted back to a pointer to the header, it is the header's own.
    object? IReinterpretView.ReinterpretRoot => m_source;

    nuint IPointerNumberForwarder.ForwardedNumber() => ((INilPointer)m_source).StableAddress();

    private protected override bool NumberIsItsPlace => m_source is IFieldHolder { NumberIsItsPlace: true };

    private protected override nuint registerPlace() => ((INilPointer)m_source).Number();

    public override bool Equals(ж<TDst>? other) => other is HeaderValueBox<TDst> view && view.m_source.Equals(m_source);

    public override int GetHashCode() => m_source.GetHashCode();
}
