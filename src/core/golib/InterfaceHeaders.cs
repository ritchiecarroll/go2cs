// InterfaceHeaders.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// The type-descriptor provider for <see cref="InterfaceHeaderBox{TDst}"/>'s Type word. golib sits below
/// <c>internal/abi</c>, so abi registers the two directions when its package initializes, and golib starts that
/// initialization on first use.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class InterfaceHeaders
{
    private sealed record Provider_(Func<object, object?> DescriptorOf, Func<object, Type?> SystemTypeOf, Func<object, object?> OneWordZeroOf);

    private static Provider_? s_provider;

    // The Data boxes WordSourcesOf minted as a COPY of a slice an interface holds. A header view over one reads Go's words
    // (the data word names the slice the interface holds) but cannot commit a store, so SliceHeaderViews mints it read only.
    // Keyed weakly: the box dies with the last view over it.
    private static readonly ConditionalWeakTable<object, object> s_sliceDataWordCopies = new();

    // The Data boxes WordSourcesOf minted as a COPY of an array or struct that is one live pointer (`struct{ P *T }`), and the
    // pointer, map, chan or func it is, which is the word Go stores (OnePointerIn).
    private static readonly ConditionalWeakTable<object, object> s_onePointerCopies = new();
    private static volatile bool s_anyOnePointerCopy;

    /// <summary>
    /// Registers internal/abi's canonical descriptor of a value's dynamic type (its <c>abi.TypeOf</c>, the descriptor
    /// reflect hands out), the CLR type a descriptor stands for, and the zero value of a one-word type. The FIRST registration wins, so one process has one
    /// Type word per type: internal/abi is the one registrant in a converted program, and a test that registers its own
    /// provider keeps it, or finds abi's, whichever came first. Answers whether this registration took.
    /// </summary>
    public static bool Register(Func<object, object?> descriptorOf, Func<object, Type?> systemTypeOf, Func<object, object?> oneWordZeroOf) =>
        System.Threading.Interlocked.CompareExchange(ref s_provider, new Provider_(descriptorOf, systemTypeOf, oneWordZeroOf), null) is null;

    internal static object DescriptorOf(object value) =>
        Provider().DescriptorOf(value) ?? throw new PanicException($"interface header: internal/abi has no descriptor for {value.GetType().Name}");

    internal static Type? SystemTypeOf(object descriptor) => Provider().SystemTypeOf(descriptor);

    // The descriptor whose Type word has this number, or null. A program that keeps the word as a uintptr, xsync's iface,
    // hands it back so.
    internal static object? DescriptorNamed(nuint number) => ManagedPointerTokens.ResolveWhere(number, static box =>
        ReinterpretAliasing.UltimateRoot(box) is { } root && SystemTypeOf(root) is not null ? root : null);

    // The zero value of a type Go stores directly in an interface, whose Data word is nil; null for any other type. Only the
    // descriptor knows an array's length.
    internal static object? OneWordZeroOf(object descriptor) => Provider().OneWordZeroOf(descriptor);

    // The objects a non-nil interface value's two words carry, ONE definition for every header view (InterfaceHeaderBox,
    // InterfaceWordsBox): Type is the canonical descriptor; Data is the GO value the interface holds, not a carrier around
    // it (reflect.Type holds its *rtype through an adapter, and boxing the adapter gave every read a new word where Go's
    // is the *rtype itself), as the pointer itself for a Go pointer or an unsafe.Pointer and as a fresh box holding a copy otherwise. A named
    // pointer's Data is the pointer it IS, the ж<T> box its wrapper holds (nil for P's nil), never a box around the
    // wrapper: Go's unpackEFace(P(p)).data == unsafe.Pointer(p). view and over name the reading view in a refusal.
    // A Data box that is a copy of the value travels as an InterfaceWordCopy, so the word's factory can give it the number
    // Go's word has where the value itself is one word.
    internal static (object Type, object? Data) WordSourcesOf(object value, Type view, Type over) =>
        (DescriptorOf(value), DataSourceOf(value, view, over));

    private static object? DataSourceOf(object value, Type view, Type over)
    {
        object? dynamicValue = GoReflect.GoDynamicValueOf(value);

        if (dynamicValue is null || IsGoPointer(dynamicValue.GetType()) || IsUnsafePointer(dynamicValue.GetType()))
            return dynamicValue;

        // `type UP unsafe.Pointer` is one pointer word too: its Data is the pointer its wrapper holds.
        if (GoReflect.TryUnsafePointerWrapper(dynamicValue.GetType(), out _))
            return GoReflect.TryUnwrapWrapperValue(dynamicValue, out object? pointer) ? pointer : null;

        if (GoReflect.TryNamedPointerWrapper(dynamicValue.GetType(), out _, out _))
            return NamedPointerDataBox(dynamicValue, view, over);

        object copy = GoTypeOps.Of(dynamicValue.GetType()).NewBox(dynamicValue);

        // A copy of a slice the interface holds: a store through a header view of it would never reach the interface.
        if (GoReflect.SliceTypeUnder(dynamicValue.GetType()) is not null)
            s_sliceDataWordCopies.AddOrUpdate(copy, dynamicValue);

        nuint? number = ManagedPointerTokens.OneWordNumber(dynamicValue);

        if (number is null && IsOnePointerValue(dynamicValue, out object? held))
        {
            // Go stores such a value directly in an interface, so its Data word is nil when the pointer is, which is what a
            // caller tests before it reads. A live one's word is the address of the copy, which knows the pointer.
            if (held is null)
            {
                number = 0;
            }
            else
            {
                s_onePointerCopies.AddOrUpdate(copy, held);
                s_anyOnePointerCopy = true;
            }
        }

        return new InterfaceWordCopy(copy, number);
    }

    /// <summary>
    /// What word <paramref name="index"/> of the interface variable in <paramref name="box"/> names, for a caller that reads the
    /// word as a NUMBER, <c>(*[2]uintptr)(unsafe.Pointer(&amp;i))[1]</c> (zerolog's nil test): null for the nil word. False
    /// where the box holds no interface variable.
    /// </summary>
    /// <remarks>
    /// A number keeps nothing alive, so the copy a Data word names is held by the interface's value here: one value has one
    /// number for as long as the interface holds it, as in Go, and the number still names the copy when it is converted back.
    /// </remarks>
    internal static bool TryNumberSourceOf(IGoReflectBox box, long index, out object? source)
    {
        source = null;

        if (InterfaceWordsViews.InterfacePointeeOf(box.GetType()) is not { } face)
            return false;

        if (box.ReadBoxSlot() is not { } value)
            return true;

        if (index == 0)
            source = DescriptorOf(value);
        else if (s_numberedCopies.TryGetValue(value, out InterfaceWordCopy? held))
            source = held;
        else if ((source = DataSourceOf(value, typeof(uintptr), face)) is InterfaceWordCopy { Number: null } copy)
            source = s_numberedCopies.GetValue(value, _ => copy);

        return true;
    }

    private static readonly ConditionalWeakTable<object, InterfaceWordCopy> s_numberedCopies = new();

    // Whether value is an array or struct that reduces to one pointer, map, chan or func, and the live one it reduces to.
    private static bool IsOnePointerValue(object value, out object? pointer)
    {
        pointer = null;
        Type type = value.GetType();
        nint kind = GoReflect.KindOf(type);

        if (kind is not (GoReflect.Array or GoReflect.Struct))
            return false;

        nint[]? dims = kind == GoReflect.Array ? GoReflect.ArrayDimsOfValue(value) : null;

        if (!GoReflect.GoIsDirectIface(type, dims))
            return false;

        pointer = GoReflect.GoDirectIfaceWordOf(value, type, dims);
        return true;
    }

    /// <summary>
    /// The pointer, map, chan or func that an array or struct of one word holds, for <paramref name="box"/> the copy of it an
    /// interface's Data word names; null for any other box.
    /// </summary>
    /// <remarks>
    /// Go's word IS that pointer. A program that knows it keeps the word in a variable and reads a value of the type at the
    /// variable's address, as json-iterator does where reflect2's LikePtr answers true: <c>*(*unsafe.Pointer)(&amp;word)</c>
    /// is then the value's pointer, not the address of a copy (unsafe.Pointer.LoadWord).
    /// </remarks>
    internal static object? OnePointerIn(object? box) =>
        s_anyOnePointerCopy && box is not null && s_onePointerCopies.TryGetValue(box, out object? pointer) ? pointer : null;

    // The value of dynamic, an array or struct of one word, whose word is the pointer or the map, chan or func given: the
    // reverse of OnePointerIn, for a Data word that is Go's. Null where dynamic is no such type, or holds a word of another type.
    internal static object? OnePointerValueOf(object descriptor, Type dynamic, object? carried, nuint word)
    {
        if (GoReflect.KindOf(dynamic) is not (GoReflect.Array or GoReflect.Struct) || OneWordZeroOf(descriptor) is not { } zero)
            return null;

        return (carried is not null && IsGoPointer(carried.GetType()) ? carried : OneWordValueOf(carried, word)) is { } held &&
               OnePointerBox(dynamic, held, zero) is { } box
            ? ((IGoReflectBox)box).ReadBoxSlot()
            : null;
    }

    // A box over a new value of dynamic, an array or struct of one word, that holds the given pointer, map, chan or func; null
    // where its word is of another type.
    internal static object? OnePointerBox(Type dynamic, object held, object? zero = null)
    {
        Type? target = held.GetType();

        while (target is { IsAbstract: false } && IsGoPointer(target))
            target = target.BaseType;

        if (target is null)
            return null;

        object box = GoReflect.NewPointerBox(dynamic, zero ?? GoReflect.ZeroValueOf(dynamic));

        return GoReflect.ResolveInteriorAlias(box, 0, target, out _) is IUntypedSlotAccess slot && slot.TryStoreThrough(held) ? box : null;
    }

    // The map, chan or func a word IS: the value it carries, the value in the Data box it carries, or for a func the one its
    // number names. Null when word is the number of none of them, such as a word moved off one.
    internal static object? OneWordValueOf(object? carried, nuint word)
    {
        if (!GoFuncCookie.IsCookie(word) && !ManagedPointerTokens.IsIdentityToken(word))
            return null;

        object? value = carried is IGoReflectPointer box ? box.ReadReflectSlot() : carried ?? GoFuncCookie.Resolve(word);

        return ManagedPointerTokens.OneWordNumber(value) == word ? value : null;
    }

    // A pointer of this type to a new value of no bytes, or null where the type is no pointer to such a value.
    internal static object? ZeroSizePointer(Type type)
    {
        if (GoReflect.TryNamedPointerWrapper(type, out Type? held, out ConstructorInfo? wrap))
            return ZeroSizePointer(held) is { } box ? wrap.Invoke([box]) : null;

        return type.IsConstructedGenericType && type.GetGenericTypeDefinition() == typeof(ж<>) && type.GetGenericArguments()[0] is { } pointee &&
               GoZeroSizeFacts.Classify(pointee) ? GoTypeOps.Of(pointee).NewBox(null) : null;
    }

    // A map, chan or func as another type over the same underlying type, or null where Go's types differ.
    internal static object? OneWordValueAs(object value, Type type)
    {
        if (type.IsInstanceOfType(value))
            return value;

        if (value is Delegate fn)
            return typeof(Delegate).IsAssignableFrom(type) ? GoFuncCookie.ResolveAs(GoFuncCookie.Of(fn), type) : null;

        if (value is not (IMap or IChannel))
            return null;

        // Through the map or channel itself, which every type over it wraps: Go's word is that one, under two named types too.
        while (GoReflect.TryUnwrapWrapperValue(value, out object? underlying))
            value = underlying;

        // A channel word says no direction, so the value takes the one its new type names.
        if (value is IChannel channel && !type.IsInstanceOfType(value))
            value = GoReflect.WithChanCargo(value, ChanCargo.Of(GoReflect.TypeStampedChanDirChain(type), channel.Cargo?.ElemDims));

        return GoReflect.TryConvertTo(value, type, out object? converted) ? converted : null;
    }

    // Whether box is a Data box WordSourcesOf minted as a copy of a slice an interface holds.
    internal static bool IsSliceDataWordCopy(object box) => s_sliceDataWordCopies.TryGetValue(box, out _);

    // The box a named pointer value wraps, or null for that type's nil. A live value whose wrapper hands out no box is
    // refused by name: reading it as nil would answer Data 0 for a pointer that points somewhere. Every go2cs-gen
    // wrapper carries its box in m_value, so only a hand-written type can reach the refusal.
    private static object? NamedPointerDataBox(object namedPointer, Type view, Type over)
    {
        if (namedPointer is INilPointer { IsNilPointer: true })
            return null;

        if (GoReflect.TryUnwrapWrapperValue(namedPointer, out object? box))
            return box;

        throw new PanicException($"interface header not read: a {view.Name} over a {GoReflect.GoTypeName(over)} holds the named pointer type {namedPointer.GetType().Name}, whose wrapper hands out no pointer box, so its Data word cannot be the pointer it holds");
    }

    // A Go pointer type: a ж<X> box, which an unsafe.Pointer carries as itself.
    internal static bool IsGoPointer(Type type) =>
        type.IsClass && typeof(IGoReflectBox).IsAssignableFrom(type) && !typeof(IUnsafePointer).IsAssignableFrom(type);

    // unsafe.Pointer itself, which golib cannot name. Its value IS one pointer word.
    internal static bool IsUnsafePointer(Type type) => type.IsClass && typeof(IUnsafePointer).IsAssignableFrom(type);

    [DynamicDependency(DynamicallyAccessedMemberTypes.NonPublicFields | DynamicallyAccessedMemberTypes.PublicFields, "go.internal.abi_package", "go.internal.abi")]
    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = "abi_package is kept by the DynamicDependency above.")]
    [UnconditionalSuppressMessage("Trimming", "IL2057", Justification = "abi_package is kept by the DynamicDependency above.")]
    private static Provider_ Provider()
    {
        if (s_provider is null && Type.GetType("go.internal.abi_package, go.internal.abi", throwOnError: false) is { } abi)
            RuntimeHelpers.RunClassConstructor(abi.TypeHandle);

        return s_provider ?? throw new PanicException("interface header: internal/abi is not loaded, so no type descriptor names an interface's Type word");
    }
}

/// <summary>
/// A Data word whose box is a copy of the value the interface holds. <paramref name="Number"/> is Go's word for a map,
/// channel or func (0 for nil), and 0 for an array or struct that reduces to one nil pointer. It is null for any other
/// value: its word is the address of the copy, to which no program holds another pointer.
/// </summary>
internal sealed record InterfaceWordCopy(object Box, nuint? Number);

/// <summary>
/// The converter's stores through a header reinterpretation: a WHOLE store, <c>*(*H)(unsafe.Pointer(&amp;x)) = h</c> with
/// x an interface, a slice or a string, which is the store, then <see cref="ж{T}.OnHeaderStore"/>, so a header box commits
/// it (a no-op on every other box); and the commit after a store to one FIELD of an interface's header.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class HeaderStore
{
    /// <summary>Stores <paramref name="value"/> through <paramref name="box"/> and lets a header box commit it.</summary>
    public static void Store<T>(ж<T> box, T value)
    {
        box.Value = value;
        box.OnHeaderStore();
    }

    /// <summary>
    /// <see cref="Store{T}"/> for a pointee that may hold nil, <c>*p = v</c> with p a <c>**T</c> or a <c>*[]T</c>.
    /// </summary>
    public static void StoreSlot<T>(ж<T> box, T value)
    {
        if (box is IReinterpretView { ReinterpretRoot: PointerWordView view })
            view.BeforeStore();

        box.ValueSlot = value;
        box.OnHeaderStore();
    }

    /// <summary>
    /// atomic.SwapPointer through a <c>**T</c> that views a variable of another pointer type (PointerWordViews.cs): the
    /// variable's own slot is exchanged. False for every other <paramref name="box"/>, whose slot is its own.
    /// </summary>
    public static bool TryExchange<T>(ж<ж<T>> box, ж<T>? value, out ж<T>? previous)
    {
        previous = null;

        if (box is not IReinterpretView { ReinterpretRoot: PointerWordView view })
            return false;

        previous = (ж<T>?)view.Exchange(value);
        return true;
    }

    /// <summary>atomic.CompareAndSwapPointer through such a view; null for every other <paramref name="box"/>.</summary>
    public static bool? TryCompareAndSwap<T>(ж<ж<T>> box, ж<T>? old, ж<T>? value) =>
        box is IReinterpretView { ReinterpretRoot: PointerWordView view } ? view.CompareAndSwap(old, value) : null;

    /// <summary>
    /// <c>*p = append(*p, values...)</c> with p a <c>*[]T</c>. Where p views a []*A as a slice of words (PointerWordViews.cs),
    /// the values go to the variable's own slice, so that a loop of appends costs what Go's does.
    /// </summary>
    public static void AppendSlot<T>(ж<slice<T>> box, params ReadOnlySpan<T> values)
    {
        if (box is IReinterpretView { ReinterpretRoot: PointerWordView view })
        {
            view.Append(MemoryMarshal.CreateReadOnlySpan(ref Unsafe.As<T, object?>(ref MemoryMarshal.GetReference(values)), values.Length));
            return;
        }

        slice<T> slice = box.ValueSlot;

        foreach (T value in values)
            slice = builtin.append(slice, value);

        StoreSlot(box, slice);
    }

    /// <summary>
    /// <c>*box = *source</c>: <see cref="Store{T}"/> of the header <paramref name="source"/> points at. A header whose Data
    /// is a NUMBER names memory only through the box it was minted from, which the token registry holds weakly, so the
    /// source must live until the commit has resolved the number.
    /// </summary>
    public static void Copy<T>(ж<T> box, ж<T> source)
    {
        Store(box, source.Value);
        GC.KeepAlive(source);
    }

    /// <summary>
    /// Lets a header box commit the field store the converter emitted just before, <c>e.rtype = r</c>. A slice's or
    /// string's header needs no such call: go2cs-gen's field setter commits it.
    /// </summary>
    public static void Commit<T>(ж<T> box) => box.OnHeaderFieldStore();

    /// <summary>
    /// The target of <c>*(*any)(unsafe.Pointer(&amp;h)) = v</c>, h an interface header the program built: a value stored in its
    /// <see cref="InterfaceSlot{T}.Value"/> goes through <paramref name="box"/> and is written to the header as its two words.
    /// </summary>
    public static InterfaceSlot<T> Into<T>(ж<T> box) => new(box);
}

/// <summary>An assignment's target through a header reinterpretation (<see cref="HeaderStore.Into{T}"/>).</summary>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class InterfaceSlot<T>
{
    private readonly ж<T> m_box;

    internal InterfaceSlot(ж<T> box) => m_box = box;

    /// <summary>The assigned value.</summary>
    public T Value
    {
        set => HeaderStore.StoreSlot(m_box, value);
    }
}
