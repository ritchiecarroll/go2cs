// GoTypeOps.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Numerics;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

/// <summary>
/// The object-form operations reflect needs for a Go type it knows only at run time and holds no value of: a new heap
/// box (<c>reflect.New</c>) and the canonical typed nil pointer (<c>reflect.Zero</c> of a pointer type, with or without
/// an array's dims).
/// </summary>
/// <remarks>
/// <para>
/// Trim stage 3c-2b (docs/PLAN-golib-full-trim.md, section 9): the bridge closed a generic helper over the type with
/// MakeGenericMethod, which Native AOT cannot do for a VALUE-type instantiation it never compiled. <see cref="GoTypeOps{T}"/>
/// is compiled for every value type whose ops some compiled code names: go2cs-gen names every converted struct's (and every
/// struct-kind named type's) on its generated part (<see cref="IGoTypeOpsSource"/>), and the builtins are named here.
/// <see cref="GoTypeOps.Of"/> finds them.
/// </para>
/// <para>
/// golib's containers (array, slice, map, chan) carry NO face. A face on a generic container names the container's
/// operations, those make its box live, and the box builds a container of the container, whose face names the next level:
/// under Native AOT's default partial trim ILC expanded without bound and died (System.OverflowException in its type-system
/// hashtable, after about 100 minutes; measured 2026-10-09, rows D and E of the stage-3 table, and gone in row G, which
/// removed only the container faces). A container's operations are named by the escape registry instead (trim stage
/// 3c-2b(iii)), or come from the fallback.
/// </para>
/// <para>
/// MEASURED SHAPE (2026-10-09, package consumer, Native AOT full trim, win-x64): the first prototype also named a
/// pointer's ops (<c>GoTypeOps&lt;ж&lt;S&gt;&gt;</c>) and a field-alias box per type, and grew the executable +87.8% over trim
/// stage 3c-2a; this shape grows it +1.9%. A pointer's ops are a REFERENCE-type instantiation, which the fallback loads
/// under Native AOT (measured: <c>reflect.New</c> of <c>**T</c> and of an interface equal Go's output), so naming them per
/// type bought nothing; and a field-alias box cannot be reached under Native AOT until family E (the DynamicMethod field
/// accessors) is answered, so <c>GoReflect.FieldAliasBox</c> keeps its own dynamic site until then. Naming every
/// struct's ops then grew an fmt/reflect program +41% (each one makes the whole <c>ж&lt;S&gt;</c> machinery live); naming them
/// only for a struct whose pointer the compilation spells halved that, and dropping the container faces halved it again
/// (row G: worst program +10.8% over master under a full trim). Size is reported, never a gate: the owner's ruling
/// (2026-10-10) puts Go behavioural parity first.
/// </para>
/// <para>
/// The pointer-spelled rule was a showstopper and is gone (2026-12-09): encoding/json and gob build every map value and key
/// with reflect.New, and a struct that is only a map value is never pointed to, so a Native AOT decoder exited 2 at the
/// fallback (behavioral AotDecodeStructValues). Every converted struct and struct-kind named type now carries the face, and
/// golib's containers none. Row G's +10.8% describes the retired shape; this shape's full-trim cost is unmeasured, and the
/// 2026-10-09 data predict about double row G's.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoTypeOps
{
    /// <summary>The type these are the operations of.</summary>
    Type Type { get; }

    /// <summary>A fresh heap box holding <paramref name="value"/>, or the type's zero value when it is null.</summary>
    object NewBox(object? value);

    /// <summary>The canonical typed nil pointer to this type (<c>ж&lt;T&gt;.NilBox</c>).</summary>
    object NilBox();

    /// <summary>The canonical typed nil pointer to this ARRAY type carrying its dims (<c>ж&lt;T&gt;.NilBoxOfDims</c>).</summary>
    object NilBoxOfDims(long[] dims);

    /// <summary>
    /// A pointer to a value of this type at native <paramref name="address"/> (a <see cref="NativeBox{T}"/>): what the
    /// syscall marshal hands back for a pointer word the callee wrote, without closing a generic method at run time.
    /// </summary>
    object NewNativeBox(nuint address);
}

/// <summary>The operations of <typeparamref name="T"/>: each names its own instantiation, so a compiled reference compiles them.</summary>
/// <typeparam name="T">The Go type.</typeparam>
/// <remarks>
/// No member builds anything that carries <see cref="IGoTypeOpsSource"/> over <typeparamref name="T"/> (a box,
/// <see cref="ж{T}"/>, carries none), so naming <c>GoTypeOps&lt;T&gt;</c> never makes ILC expand a further level: the
/// self-nesting a face over a generic container would cause (trim stage 3c, section 9's hazard rule).
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoTypeOps<T> : IGoTypeOps, GoTypeOps.IDimsBox, GoTypeOps.INativeView, GoTypeOps.ISharedArrayBoxes, GoTypeOps.IStorageViews
{
    /// <summary>The one instance.</summary>
    public static readonly GoTypeOps<T> Instance = new();

    private GoTypeOps() { }

    /// <inheritdoc/>
    public Type Type => typeof(T);

    /// <inheritdoc/>
    public object NewBox(object? value) => value is null ? new StandardBox<T>(default(T)!) : new StandardBox<T>((T)value);

    // A slotted box keeps its shape and carries no stamp, as builtin's dimsBoxOf rules for the zero-value site.
    object GoTypeOps.IDimsBox.NewBoxOfDims(object? value, long[] dims, long[]? keyDims) =>
        BoxShape<T>.Slotted ? NewBox(value) : new ArrayDimsBox<T>(value is null ? default(T)! : (T)value, dims, keyDims);

    bool GoTypeOps.IDimsBox.ZeroIsBuilt => builtin.ZeroIsConstructed<T>();

    // Only an array has such a box: asked first, so that no other type's is compiled.
    object? GoTypeOps.ISharedArrayBoxes.NewSharedArrayBox(object root, in SharedElements elements) => ж<T>.IsArrayPointee ? SharedArrayBox<T>.TryOver(root, elements) : null;

    object? GoTypeOps.ISharedArrayBoxes.NewInlineRowsBox(object fieldBox, object rows) => ж<T>.IsArrayPointee ? SharedArrayBox<T>.OfInlineRows(fieldBox, (T)rows) : null;

    bool GoTypeOps.IStorageViews.Aliases(object box) => box is IReinterpretSource source && AliasesStorage(source);

    object? GoTypeOps.IStorageViews.View(object box)
    {
        if (box is IGoReflectBox { NativeAddress: not 0 and var address })
            return box is IReinterpretSource native && AliasesStorage(native) ? NativeView(box, address) : null;

        object root = ReinterpretAliasing.UltimateRoot(box);

        if (root is ж<T> same)
            return same;

        if (root is IReinterpretSource rootSource && AliasesStorage(rootSource))
            return new FieldRefBox<T>(root, ж<T>.RootReinterpretRef);

        if (!ReferenceEquals(root, box) && box is IReinterpretSource source && AliasesStorage(source))
            return new FieldRefBox<T>(box, ж<T>.RootReinterpretRef);

        return PointerExtensions.FirstFieldDefinitionOf<T>(box) ??
               go.golib.DescriptorViews.ViewOf(root, ж<T>.NilBox);
    }

    object GoTypeOps.IStorageViews.CarriedView(object box) =>
        ((GoTypeOps.IStorageViews)this).View(box) ?? ж<T>.FromNumber(new uintptr(((INilPointer)box).StableAddress()), box);

    object GoTypeOps.IStorageViews.OfNumber(nuint number, object? carried, bool bare) => ж<T>.FromNumber(new uintptr(number), carried, bare);

    // PointerExtensions.Reinterpret's native arm: the address is the pointer, and an order token names the box it was made for.
    private static ж<T> NativeView(object box, nuint address) =>
        ManagedPointerTokens.IsTaggedToken(address)
            ? ж<T>.FromNumber(new uintptr(address), NativeDerivation.Kept(box))
            : new NativeBox<T>(address, retainedSource: NativeDerivation.Kept(box));

    private static bool AliasesStorage(IReinterpretSource source) =>
        ReinterpretAliasing.HoldsForRoot(source, typeof(T), Unsafe.SizeOf<T>(), RuntimeHelpers.IsReferenceOrContainsReferences<T>());

    /// <inheritdoc/>
    public object NilBox() => ж<T>.NilBox;

    /// <inheritdoc/>
    public object NilBoxOfDims(long[] dims) => ж<T>.NilBoxOfDims(dims);

    /// <inheritdoc/>
    public object NewNativeBox(nuint address) => new NativeBox<T>(address);

    // A type that holds a reference has no native form, so no address names one.
    object? GoTypeOps.INativeView.NativeViewOf(nuint address, object source) =>
        System.Runtime.CompilerServices.RuntimeHelpers.IsReferenceOrContainsReferences<T>() ? null : new NativeBox<T>(address, retainedSource: NativeDerivation.Kept(source));
}

/// <summary>
/// Names a Go VALUE type's operations: implemented by go2cs-gen on the generated part of every converted struct and every
/// struct-kind named type (trim stage 3c-2b; on every one since 2026-12-09, when the face had been limited to a type whose
/// pointer the compilation spells).
/// </summary>
/// <remarks>
/// Only a value type carries it: its zero value is how golib reaches the member, and a reference type's operations are an
/// instantiation the fallback loads under Native AOT. <see cref="ж{T}"/> in particular does not: a box's own source would
/// name <c>GoTypeOps&lt;ж&lt;ж&lt;T&gt;&gt;&gt;</c>, and that level's the next, without bound. Nor do golib's generic
/// containers, for the same reason one level up (see <see cref="IGoTypeOps"/>); GolibTests pins both.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoTypeOpsSource
{
    /// <summary>This type's operations.</summary>
    IGoTypeOps TypeOps { get; }
}

/// <summary>
/// A converted struct's field-box table: implemented by go2cs-gen on the struct's generated part (trim stage 3d, family E)
/// so reflect's addressable <c>Value.Field(i)</c> builds a field's alias box through compiled code -- the view converted
/// code builds for <c>&amp;s.f</c>, <c>box.of(S.Ꮡf)</c> -- where it used to emit a DynamicMethod Native AOT cannot run.
/// </summary>
/// <remarks>Reached like <see cref="IGoTypeOpsSource"/>, through the struct's zero value; read by GoReflect.FieldAliasBox.</remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoFieldBoxSource
{
    /// <summary>
    /// The alias box (<c>ж&lt;F&gt;</c>) of the Go field <paramref name="field"/> of the struct <paramref name="parentBox"/>
    /// (a <c>ж&lt;S&gt;</c>) points to, or <c>null</c> when the struct has no such field. A blank field is named by its
    /// C# field name, since its Go name <c>_</c> repeats.
    /// </summary>
    object? FieldBox(string field, object parentBox);
}

/// <summary>
/// A converted GENERIC type's Go methods, closed over its own type arguments: implemented by go2cs-gen on the generated
/// part of every generic type with Go methods, so golib's method-set candidate source hands reflect and the interface
/// shells a method compiled code instantiated, where it would otherwise need <c>MethodInfo.MakeGenericMethod</c>, which
/// Native AOT answers only for an instantiation it happened to compile.
/// </summary>
/// <remarks>
/// A Go method of <c>Pair[K, V]</c> is emitted as the generic extension method <c>String&lt;K, V&gt;(this Pair&lt;K, V&gt;)</c>.
/// Each arm returns the <see cref="Delegate.Method"/> of a delegate the generated part creates over the type's own type
/// parameters, so each instantiation the program constructs compiles its own closed methods. Reached like
/// <see cref="IGoFieldBoxSource"/>, through the type's zero value; read by <c>TypeExtensions.GetGoMethodSetCandidates</c>.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoMethodSource
{
    /// <summary>
    /// The method named <paramref name="name"/> (its metadata name, as reflection reads it), closed over this type's type
    /// arguments, or <c>null</c> when the type has no such method. <paramref name="pointerReceiver"/> asks for a
    /// pointer-receiver method, in its bindable <c>ж&lt;T&gt;</c> form; otherwise the value-receiver method (or its
    /// copy-bound <c>this ref T</c> form).
    /// </summary>
    MethodInfo? GoMethod(string name, bool pointerReceiver);
}

/// <summary>
/// A converted value type's exported Go methods as COMPILED delegates: implemented by go2cs-gen (MethodSet.cs) on the
/// generated part of every value type with exported Go methods, so reflect's <c>Type.Method(i).Func</c> and
/// <c>Value.Method(i)</c> hand out delegates compiled code created, where reflect would otherwise instantiate a
/// <c>Func</c>/<c>Action</c> over the receiver's type at run time, which Native AOT cannot do for a value-type receiver.
/// </summary>
/// <remarks>
/// Reached ONLY from reflect's method paths, through the type's zero value (the unbound func) or the receiver (a method
/// value), never through a table registration fills: a program that reaches no reflect method access calls no
/// implementation of this slot, so Native AOT compiles none of its arms (G's ruling, 2026-10-19). Read by
/// <c>GoReflect.GeneratedMethod</c>.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoMethodSet
{
    /// <summary>
    /// The method <paramref name="method"/> (its emitted name, as golib's method table holds it) of this type, reached
    /// through <c>*T</c> when <paramref name="pointer"/> is set: the UNBOUND func (receiver first, a <c>ж&lt;T&gt;</c>
    /// box for <c>*T</c>) when <paramref name="bound"/> is clear, otherwise the METHOD VALUE with
    /// <paramref name="receiver"/> (a value of this type, or its box for <c>*T</c>, possibly a nil one) bound into it.
    /// <c>null</c> when the type has no generated arm for it.
    /// </summary>
    Delegate? ᴛMethod(string method, bool pointer, bool bound, object? receiver);
}

/// <summary>Finds the <see cref="IGoTypeOps"/> of a type known only at run time (trim stage 3c-2b).</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoTypeOps
{
    /// <summary>
    /// reflect.New's box for a pointee whose own value cannot say the lengths of the arrays its type reaches (a nil slice,
    /// map, pointer or channel): an <see cref="ArrayDimsBox{T}"/> carrying them, read by abi.TypeOf of
    /// <c>Value.Interface()</c>. Internal, so the public <see cref="IGoTypeOps"/> keeps its members.
    /// </summary>
    internal interface IDimsBox
    {
        /// <summary>A fresh heap box holding <paramref name="value"/> that carries <paramref name="dims"/> and <paramref name="keyDims"/>.</summary>
        object NewBoxOfDims(object? value, long[] dims, long[]? keyDims);

        /// <summary>
        /// Whether the type's Go zero must be built (<see cref="builtin.ZeroIsConstructed{T}"/>). A struct may carry the
        /// construction hook and not need it: <c>Box[int]</c> carries it because <c>Box[T]</c> does.
        /// </summary>
        bool ZeroIsBuilt { get; }
    }

    /// <summary>
    /// A pointer to a value of the type at an address inside Go storage that <c>source</c> holds still, which the pointer
    /// keeps (GoReflect.TryStepped); null for a type that holds a reference. Internal for <see cref="IDimsBox"/>'s reason.
    /// </summary>
    internal interface INativeView
    {
        object? NativeViewOf(nuint address, object source);
    }

    /// <summary>
    /// reflect's conversion of a pointer to an array to a pointer to another array type of the same elements. Internal, as
    /// <see cref="IDimsBox"/> is.
    /// </summary>
    internal interface ISharedArrayBoxes
    {
        /// <summary>
        /// <paramref name="root"/>, the converted pointer, as a pointer to this type over <paramref name="elements"/>; null
        /// when this type is not an array of those elements.
        /// </summary>
        object? NewSharedArrayBox(object root, in SharedElements elements);

        /// <summary><see cref="SharedArrayBox{T}.OfInlineRows"/>.</summary>
        object? NewInlineRowsBox(object fieldBox, object rows);
    }

    /// <summary>
    /// Go's <c>(*T)(unsafe.Pointer(p))</c> for a T and a <c>p</c> known only at run time: the arms
    /// <see cref="PointerExtensions.Reinterpret{T,TDst}"/> takes for a pair whose storage aliases, as code compiled for T
    /// alone. Closing that method over the pair at run time ends a Native AOT program, and so does a generated field
    /// accessor. Internal, as <see cref="IDimsBox"/> is.
    /// </summary>
    internal interface IStorageViews
    {
        /// <summary>Whether the pointee of <paramref name="box"/> and this type have one representation, so that a view aliases it.</summary>
        bool Aliases(object box);

        /// <summary>
        /// <paramref name="box"/>, a pointer that is not nil, as a pointer to this type over the same storage: the pointer a
        /// chain of conversions started from where that is one to this type, a view with that pointer's identity, a native
        /// pointer at the same address, or the first field a definition names. <c>null</c> where the storage does not alias.
        /// </summary>
        object? View(object box);

        /// <summary>
        /// <see cref="View"/>, or where the storage does not alias a pointer to this type that has <paramref name="box"/>'s
        /// number and keeps it, as <c>(*T)(p)</c> answers for an <c>unsafe.Pointer</c> that carries the box: a program may
        /// compare it and pass it on, and a read through it panics by name.
        /// </summary>
        object CarriedView(object box);

        /// <summary><c>(*T)(unsafe.Pointer(number))</c>; <paramref name="bare"/> says that the number is the program's own.</summary>
        object OfNumber(nuint number, object? carried, bool bare);
    }

    /// <summary><c>(*T)(p)</c> for an <c>unsafe.Pointer</c> of the number <paramref name="word"/> that carries <paramref name="carried"/>.</summary>
    internal static object AtWord(Type type, nuint word, object? carried)
    {
        IStorageViews views = (IStorageViews)Of(type);

        return carried is IGoReflectBox { NativeAddress: 0, IsNilPointer: false, NamesZeroBase: false } &&
               (!ManagedPointerTokens.IsTaggedToken(word) || ManagedPointerTokens.CurrentToken(carried) == word || ManagedPointerTokens.IsHeldWord(carried, word))
            ? views.CarriedView(carried)
            : views.OfNumber(word, carried, bare: false);
    }

    private static readonly ConcurrentDictionary<Type, IGoTypeOps> s_ops = new();

    static GoTypeOps()
    {
        // The builtins have no generated part to name their ops; these name them, and a pointer to each (a pointer to a
        // builtin is common enough under reflect.New to be worth the table's few entries).
        register<bool>();
        register<sbyte>();
        register<short>();
        register<int>();
        register<long>();
        register<byte>();
        register<ushort>();
        register<uint>();
        register<ulong>();
        register<nint>();
        register<nuint>();
        register<uintptr>();
        register<float>();
        register<double>();
        register<complex64>();
        register<Complex>();
        register<@string>();
        register<object>();
        register<error>();

        // struct{} is golib's own type: no package's generated part names it, and a program that only asks reflect.New of it
        // had no code for it under Native AOT (row InterfaceWordNumbers).
        register<EmptyStruct>();
    }

    private static void register<T>()
    {
        s_ops[typeof(T)] = GoTypeOps<T>.Instance;
        s_ops[typeof(ж<T>)] = GoTypeOps<ж<T>>.Instance;
    }

    /// <summary>The operations of <paramref name="type"/>.</summary>
    /// <remarks>
    /// In order: a builtin's (and a pointer to one); a value type's own source, reached through a zero value of it (its
    /// members read nothing of the value); and otherwise the fallback, which closes the operations over the type at run
    /// time: a pointer, an interface, a func type -- reference types, whose instantiation Native AOT loads (measured). That
    /// is the one dynamic-code site left on these paths, the boundary trim stage 3d annotates. A type found in none of
    /// these first runs the escape registries loaded assemblies deferred (<see cref="GoDeferredRegistrations.EscapeRegistry"/>),
    /// so the fallback never caches over a registered container.
    /// </remarks>
    public static IGoTypeOps Of(Type type) =>
        s_ops.TryGetValue(type, out IGoTypeOps? ops) || GoDeferredRegistrations.EscapeRegistry.RunFor(type) && s_ops.TryGetValue(type, out ops)
            ? ops
            : s_ops.GetOrAdd(type, static t => FromSource(t) ?? dynamicOps(t));

    /// <summary>
    /// Registers operations a converted package's generated escape registry names: a closed container (array, slice,
    /// map, chan) the package converts to an interface, or reaches through such a value's fields (trim stage 3c-2b(iii),
    /// go2cs-gen's EscapeRegistryGenerator). Only an interface value reaches reflect, and the registering package's module
    /// initializer queues its registry before any of its code runs (<see cref="GoDeferredRegistrations.EscapeRegistry"/>), so
    /// <see cref="Of"/> finds the operations on its first miss for the value's type.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static void Register(IGoTypeOps ops) => s_ops.TryAdd(ops.Type, ops);

    // The operations compiled code names for this type, or null when only the fallback can answer (GolibTests pins which
    // types answer here: under the JIT the fallback answers the same instance, so the route is invisible without this).
    internal static IGoTypeOps? FromSource(Type type) =>
        isSourceCandidate(type) && uninitialized(type) is IGoTypeOpsSource source && source.TypeOps.Type == type ? source.TypeOps : null;

    private static bool isSourceCandidate(Type type) => type.IsValueType && !type.IsPrimitive && !type.IsEnum && !type.ContainsGenericParameters;

    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification =
        "No constructor runs: the zero value only carries its type's IGoTypeOpsSource member, which reads nothing of it. " +
        "The types are the program's generated Go types, which Native AOT has constructed " +
        "(measured on the package consumer and the 3c-2a reflect probe).")]
    private static object uninitialized(Type type) => RuntimeHelpers.GetUninitializedObject(type);

    // The same zero value, for the field-box table's lookup (GoReflect.FieldAliasBox, IGoFieldBoxSource): only its source
    // member is read, never a field. A primitive or enum has no table; the caller asks for value types only.
    internal static object? Uninitialized(Type type) => isSourceCandidate(type) ? uninitialized(type) : null;

    // The one dynamic-code site on these paths (trim stage 3d's boundary): a type no compiled code names the operations of.
    [UnconditionalSuppressMessage("Trimming", "IL2055", Justification = "GoTypeOps<T> has no member requirements on T.")]
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = "GoTypeOps<T>'s private constructor is kept by its Instance field.")]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotTypeOpsFallbackJustification)]
    private static IGoTypeOps dynamicOps(Type type) =>
        (IGoTypeOps)typeof(GoTypeOps<>).MakeGenericType(type).GetField(nameof(GoTypeOps<int>.Instance))!.GetValue(null)!;
}
