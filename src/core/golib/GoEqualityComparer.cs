// GoEqualityComparer.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace

using System;
using System.Collections;
using System.Collections.Concurrent;
using System.Collections.Generic;
using go.golib;

namespace go;

/// <summary>
/// Projects Go value equality — <see cref="builtin.AreEqual(object?, object?)"/> — as an
/// <see cref="IEqualityComparer{T}"/>, for the containers that compare keys themselves.
/// </summary>
/// <typeparam name="T">Key type; an interface type or <see cref="object"/> (see <see cref="GoEqualityComparer.ForKeys{T}"/>).</typeparam>
/// <remarks>
/// <para>
/// Go compares interface values by (dynamic type, dynamic value), and that ONE relation serves both
/// <c>==</c> and map-key lookup — a Go map keyed by an interface finds an entry under exactly the
/// values <c>==</c> calls equal. In the conversion those two had diverged: emitted <c>==</c> routes
/// through <see cref="builtin.AreEqual(object?, object?)"/>, which unwraps the generated adapters, while
/// <c>map&lt;TKey, TValue&gt;</c>'s backing <see cref="Dictionary{TKey, TValue}"/> used the DEFAULT
/// comparer and compared the wrappers.
/// </para>
/// <para>
/// That gap is observable because an interface value's wrapper is not stable: the same Go dynamic value
/// is presented through whichever adapter the static interface it is currently held in calls for, so
/// asserting an <c>Object</c> to a narrower <c>dependency</c> yields a DIFFERENT wrapper object over the
/// same receiver box. Under the default comparer the asserted value could no longer find its own entry
/// in the map it came out of. That is the shape <c>go/types</c>' <c>initorder.dependencyGraph</c> is
/// built on — <c>M[dependency]</c> assembled from the keys of <c>objMap[Object]</c>, then <c>objMap</c>
/// indexed with the asserted value — where the missed lookup returned a nil <c>*declInfo</c> and the next
/// field access nil-panicked the whole type checker. Guarded by the <c>InterfaceAssertionMapKey</c>
/// behavioral test.
/// </para>
/// <para>
/// Deliberately delegating to <see cref="builtin.AreEqual(object?, object?)"/> rather than restating the
/// relation: that method is golib's single definition of Go equality, and it already carries the three
/// adapter tiers, the dynamic-type check and the IEEE-754 float rule. A second copy here is exactly the
/// drift this fix exists to remove.
/// </para>
/// </remarks>
internal sealed class GoEqualityComparer<T> : IEqualityComparer<T>
{
    /// <summary>Gets the singleton comparer for <typeparamref name="T"/>.</summary>
    public static readonly GoEqualityComparer<T> Default = new();

    private GoEqualityComparer()
    {
    }

    /// <inheritdoc />
    public bool Equals(T? x, T? y)
    {
        object? left = x;
        object? right = y;

        // The three key types most programs use, compared with their own ==. None is ever an adapter, and a lookup
        // usually boxes its key again, so comparing the values is what helps, not the box: in a map with int, string
        // and small struct keys a lookup took 110 ns through RootsEqual alone and takes 20 (2026-12-22, Release).
        if (left is nint number && right is nint otherNumber)
            return number == otherNumber;

        if (left is @string text && right is @string otherText)
            return text == otherText;

        if (left is double real && right is double otherReal)
            return real == otherReal;

        return GoEqualityComparer.RootsEqual(left, right);
    }

    /// <inheritdoc />
    /// <remarks>
    /// Hashes the UNWRAPPED root, which is what keeps the hash consistent with <see cref="Equals"/>:
    /// equal keys unwrap to values of one dynamic type that the type's own <c>==</c>/<c>Equals</c>
    /// calls equal, so they hash alike. It is also the rule the compile-time adapters
    /// <c>ImplementGenerator</c> emits already use (<c>m_box.GetHashCode()</c>) — the runtime shells
    /// simply never had it.
    /// </remarks>
    public int GetHashCode(T obj) => GoEqualityComparer.InterfacePartHash(obj);
}

/// <summary>
/// Non-generic helpers for <see cref="GoEqualityComparer{T}"/>.
/// </summary>
internal static partial class GoEqualityComparer
{
    /// <summary>
    /// Go's <c>==</c> on two interface values, <see cref="builtin.AreEqual(object?, object?)"/> of their roots.
    /// </summary>
    // Kept out of the comparer's Equals, so its direct compares stay small enough to inline.
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    internal static bool RootsEqual(object? x, object? y)
    {
        // One pointer against itself needs no unwrapping. The compare of the two references is first: it costs nothing.
        if (ReferenceEquals(x, y) && x is INilPointer)
            return true;

        // Two values of one defined string, bool or numeric type: neither is an adapter, and the type's == is the answer.
        if (x is not null && y is not null && x.GetType() == y.GetType() && x is IGoBasicValue and IGoEquatable basic)
            return basic.GoEquals(y);

        object? left = RootOf(x);
        object? right = RootOf(y);

        // Unwrapping is idempotent, so handing AreEqual the roots asks it exactly the question it
        // would have asked itself, but for two reflect.Types, which are one key here only if they are one pointer
        // (GoReflect.SharedTypes.cs): the map asks for an equal one by itself. The identity leg short-circuits the lookup for the dominant case, a
        // pointer key probed against itself. Pointers only: any other value may hold a NaN, and one boxed
        // NaN is not equal to itself in Go (`k := any(math.NaN()); m[k] = 1` is never found by m[k]). Asking
        // the type whether it can hold one costs what the leg saves (measured 2026-12-22: 3 to 5 ns of 15 to 25).
        return left is INilPointer && ReferenceEquals(left, right) ||
            (left is not null && GoReflect.IsTypePointer(left) ? left.Equals(right) : builtin.AreEqual(left, right));
    }

    /// <summary>
    /// Go's hash of an interface value: its unwrapped dynamic value's, refusing a dynamic type Go cannot hash. The
    /// hash of a map key's interface part, wherever the part sits: the key itself (an interface-keyed map), an element
    /// of an array key (ArrayElementEquality.Hash), or a field of a struct key (go.golib.HashCode.Combine). Only the
    /// dynamic TYPE is checked here: a struct or array value hashes its own interface parts the same way, so the check
    /// reaches every level through the hash itself, with no box beyond the interface value's own and no reflection.
    /// </summary>
    /// <param name="value">The interface value, adapters and all.</param>
    internal static int InterfacePartHash(object? value)
    {
        // The dynamic types an interface part overwhelmingly holds are never an adapter and always hashable.
        switch (value)
        {
            case null:
                return 0;
            case nint number:
                return number.GetHashCode();
            case @string text:
                return text.GetHashCode();
            case int number:
                return number.GetHashCode();
            case long number:
                return number.GetHashCode();
            case bool flag:
                return flag.GetHashCode();
            case double number:
                return go.golib.HashCode.Of(number);
            case float number:
                return go.golib.HashCode.Of(number);
            case System.Numerics.Complex number:
                return go.golib.HashCode.Of(number);
            case complex64 number:
                return go.golib.HashCode.Of(number);
        }

        // What to do with any other value is a matter of its type, so one lookup answers it. Asked one by one, each of these
        // interfaces that the type does not have costs a walk of all it has, and a pointer, the usual key, has none of them.
        while (value is not null)
        {
            switch (s_hashKinds.GetOrAdd(value.GetType(), static t => hashKindOf(t)))
            {
                case HashKind.Own:
                    // The pointer to a type by itself, as reflect.ValueOf(t) holds it. Its class is known when the first type is, so no kind says it.
                    return GoReflect.IsTypePointer(value) && GoReflect.SharedTypeOf(value) is { } pointed ? pointed.Hash : value.GetHashCode();
                case HashKind.Defined:
                    return ((IGoBasicValue)value).KeyHash();
                case HashKind.Type:
                    // The types that == can call equal have one hash, whatever each says beyond the others (GoReflect.SharedTypes.cs).
                    if (((go.golib.ISharedGoType)value).Shared is { } shared)
                        return shared.Hash;

                    return hashOfRoot(RootOf(value));
                case HashKind.InterfaceAdapter:
                    value = ((IInterfaceAdapter)value).Value;
                    continue;
                case HashKind.PointerAdapter:
                    value = ((IжAdapter)value).Box;
                    continue;
                default:
                    return hashOfRoot(RootOf(value));
            }
        }

        return 0;
    }

    /// <summary>How <see cref="InterfacePartHash"/> gets the hash of a value, by the value's type.</summary>
    private enum HashKind : byte
    {
        /// <summary>By its value too: an adapter over a value, a carrier of a type, or a type that Go cannot hash.</summary>
        Ask,

        /// <summary>The type's own hash.</summary>
        Own,

        /// <summary>A defined string, bool or numeric type.</summary>
        Defined,

        /// <summary>A <c>reflect.Type</c>.</summary>
        Type,

        InterfaceAdapter,

        PointerAdapter
    }

    private static readonly ConcurrentDictionary<Type, HashKind> s_hashKinds = new();

    private static HashKind hashKindOf(Type type)
    {
        if (typeof(IInterfaceAdapter).IsAssignableFrom(type))
            return HashKind.InterfaceAdapter;

        if (typeof(go.golib.ISharedGoType).IsAssignableFrom(type))
            return HashKind.Type;

        if (typeof(IжAdapter).IsAssignableFrom(type))
            return HashKind.PointerAdapter;

        if (typeof(IValueAdapter).IsAssignableFrom(type) || type == typeof(NilFuncValue) || type == typeof(go.golib.NamedTypeValue))
            return HashKind.Ask;

        if (!typeof(IConvertible).IsAssignableFrom(type) && s_unhashableTypes.GetOrAdd(type, static t => isUnhashable(t, 0)))
            return HashKind.Ask;

        return typeof(IGoBasicValue).IsAssignableFrom(type) ? HashKind.Defined : HashKind.Own;
    }

    // The hash of an unwrapped value of a kind that hashKindOf leaves open.
    private static int hashOfRoot(object? root)
    {
        // RootOf's own null guard (its doc comment: "keeps an adapter over a nil named-func
        // delegate in its wrapper view") means a nil-wrapped map key reaches here as the SHELL,
        // still not the null. Left unguarded, the shell's generated GetHashCode override calls
        // m_value.GetHashCode() on a null m_value and crashes — Go's real answer for hashing an
        // unhashable dynamic value is a panic too, but a SPECIFIC one ("hash of unhashable type
        // X", verified against go1.23.12: storing a nil-wrapped named-func-type value as a map
        // key panics exactly this way). Rhymes with the registererr chip's Defect B
        // (reflectPointerToken): the same null-Value shell reaching a path built only for the
        // non-null shape.
        if (root is IValueAdapter { Value: null } && GoReflect.ValueAdapterWrappedType(root.GetType()) is { } wrapped)
            throw go.golib.RuntimeErrorPanic.ErrorString($"hash of unhashable type {builtin.GetGoTypeName(wrapped)}");

        // A nil func in an interface is golib's carrier of its type (NilFuncValue), a class of golib's own that .NET would hash.
        if (root is NilFuncValue nilFunc)
            throw go.golib.RuntimeErrorPanic.ErrorString($"hash of unhashable type {GoReflect.GoTypeName(nilFunc.Type)}");

        if (root is go.golib.NamedTypeValue named)
            root = !s_unhashableTypes.GetOrAdd(named.Value.GetType(), static t => isUnhashable(t, 0)) ? named.Value :
                throw go.golib.RuntimeErrorPanic.ErrorString($"hash of unhashable type {GoReflect.GoTypeName(named.Type)}");

        // Go hashes an interface key's DYNAMIC value, and a slice, map or func there is unhashable:
        // every map operation panics rather than answering (runtime.TestEmptyMapWithInterfaceKey).
        // The BCL would hash the slice/map struct's fields, or the delegate, and carry on. The type
        // alone decides here; a struct or array root checks its own interface parts as it hashes.
        if (root is not (null or IConvertible or @string) && s_unhashableTypes.GetOrAdd(root.GetType(), static t => isUnhashable(t, 0)))
            throw go.golib.RuntimeErrorPanic.ErrorString($"hash of unhashable type {GoReflect.GoTypeName(root.GetType())}");

        // A defined string or bool that an adapter held has the hash it has without one.
        return root is IGoBasicValue basic ? basic.KeyHash() : root?.GetHashCode() ?? 0;
    }
}

internal static partial class GoEqualityComparer
{
    /// <summary>
    /// Gets the Go equality comparer to back a map keyed by <typeparamref name="T"/>, or <c>null</c> to
    /// keep <see cref="Dictionary{TKey, TValue}"/>'s default.
    /// </summary>
    /// <typeparam name="T">Map key type.</typeparam>
    /// <remarks>
    /// Scoped to the key types that can actually CARRY an adapter — an interface, or <c>any</c>. A
    /// concrete key (<c>@string</c>, an integer, a converted struct) is never wrapped, so it would
    /// answer identically while giving up <see cref="EqualityComparer{T}"/>'s devirtualized fast path;
    /// the test is a JIT-time constant per instantiation, so the choice costs nothing at run time.
    /// </remarks>
    public static IEqualityComparer<T>? ForKeys<T>()
    {
        if (typeof(T).IsInterface || typeof(T) == typeof(object))
            return GoEqualityComparer<T>.Default;

        // A FLOAT-kinded key needs Go's IEEE rule, which Dictionary's default comparer deliberately
        // does NOT use: BCL `Double.Equals` reports NaN equal to NaN so that a NaN stored in a
        // collection can be found again, while Go's map applies `==` unchanged — so a NaN key is
        // never equal to anything, INCLUDING an existing NaN key. `m[NaN] = 1` twice therefore
        // stores TWO entries in Go and one here, and in Go neither can ever be read back or deleted.
        // fmt's own TestSprintf reads that difference out: `%v` of `map[float64]int{NaN: 1, NaN: 1}`
        // printed `map[NaN:1]` against Go's `map[NaN:1 NaN:1]`.
        //
        // The comparers below are per-representation and non-boxing, so an ordinary float-keyed map
        // keeps a direct call where routing it through the interface arm above would box every
        // probe. `==` is the whole implementation, because C#'s float `==` IS the IEEE relation Go's
        // map applies; the hash stays the type's own, and a NaN that hashes consistently while
        // comparing unequal builds exactly the same-bucket/never-equal chain Go's map builds for it.
        //
        // Scoped to the raw representations, with the residual stated rather than covered
        // speculatively (the r39d rule): a NAMED float type's wrapper, and a struct or array that
        // CONTAINS a float, still compare through their generated equality, which inherits the BCL
        // rule. No measured consumer reaches those, and covering them would mean routing every
        // struct-keyed map through the reflective relation.
        if (typeof(T) == typeof(double))
            return (IEqualityComparer<T>)(object)s_float64Keys;

        if (typeof(T) == typeof(float))
            return (IEqualityComparer<T>)(object)s_float32Keys;

        if (typeof(T) == typeof(System.Numerics.Complex))
            return (IEqualityComparer<T>)(object)s_complex128Keys;

        if (typeof(T) == typeof(complex64))
            return (IEqualityComparer<T>)(object)s_complex64Keys;

        // A defined string, bool or channel, which has no equality of its own (DefinedEquality).
        return DefinedEquality.Applies<T>() ? new DefinedKeyComparer<T>() : null;
    }

    private static readonly Float64KeyComparer s_float64Keys = new();
    private static readonly Float32KeyComparer s_float32Keys = new();
    private static readonly Complex128KeyComparer s_complex128Keys = new();
    private static readonly Complex64KeyComparer s_complex64Keys = new();

    // A NaN key equals no key, itself included, so every store of one adds an entry. Go gives each a random hash
    // (runtime.f64hash). With one hash for all of them they would share a bucket, and storing n of them would take
    // time in n squared.
    internal static int NaNHash() => Random.Shared.Next();

    /// <summary>Whether a value of type <typeparamref name="T"/> can be a NaN: a JIT-time constant.</summary>
    internal static bool HoldsNaN<T>() =>
        typeof(T) == typeof(double) || typeof(T) == typeof(float) || typeof(T) == typeof(System.Numerics.Complex) || typeof(T) == typeof(complex64);

    /// <summary>Whether <paramref name="value"/>, of a type <see cref="HoldsNaN{T}"/> names, is a NaN; a complex is one where a part is.</summary>
    internal static bool IsNaN<T>(T value)
    {
        if (typeof(T) == typeof(double))
            return double.IsNaN((double)(object)value!);

        if (typeof(T) == typeof(float))
            return float.IsNaN((float)(object)value!);

        if (typeof(T) == typeof(System.Numerics.Complex))
            return IsNaN((System.Numerics.Complex)(object)value!);

        return IsNaN((complex64)(object)value!);
    }

    private static bool IsNaN(System.Numerics.Complex value) => double.IsNaN(value.Real) || double.IsNaN(value.Imaginary);

    private static bool IsNaN(complex64 value) => float.IsNaN(value.Real) || float.IsNaN(value.Imaginary);

    private sealed class Float64KeyComparer : IEqualityComparer<double>
    {
        public bool Equals(double x, double y) => x == y;

        public int GetHashCode(double value) => double.IsNaN(value) ? NaNHash() : value.GetHashCode();
    }

    private sealed class Float32KeyComparer : IEqualityComparer<float>
    {
        public bool Equals(float x, float y) => x == y;

        public int GetHashCode(float value) => float.IsNaN(value) ? NaNHash() : value.GetHashCode();
    }

    private sealed class Complex128KeyComparer : IEqualityComparer<System.Numerics.Complex>
    {
        public bool Equals(System.Numerics.Complex x, System.Numerics.Complex y) => x == y;

        public int GetHashCode(System.Numerics.Complex value) => IsNaN(value) ? NaNHash() : value.GetHashCode();
    }

    private sealed class Complex64KeyComparer : IEqualityComparer<complex64>
    {
        public bool Equals(complex64 x, complex64 y) => x == y;

        public int GetHashCode(complex64 value) => IsNaN(value) ? NaNHash() : value.GetHashCode();
    }

    /// <summary>
    /// Unwraps the generated adapter tiers to the Go dynamic value beneath them.
    /// </summary>
    /// <param name="value">Value to unwrap.</param>
    /// <remarks>
    /// Mirrors the unwrap sequence at the head of <see cref="builtin.AreEqual(object?, object?)"/> —
    /// interface adapters to exhaustion, then the pointer tier, then the value tier — including its
    /// null guard on <see cref="IValueAdapter.Value"/>, which keeps an adapter over a nil named-func
    /// delegate in its wrapper view exactly as Go keeps such an interface non-nil.
    /// </remarks>
    public static object? RootOf(object? value)
    {
        value = OriginOf(value);

        if (value is IжAdapter pointerAdapter)
            value = pointerAdapter.Box;

        if (value is IValueAdapter { Value: not null } valueAdapter)
            value = valueAdapter.Value;

        return value;
    }

    /// <summary>The interface value that <paramref name="value"/> was made from, where that was another interface value.</summary>
    internal static object? OriginOf(object? value)
    {
        while (value is IInterfaceAdapter interfaceAdapter)
            value = interfaceAdapter.Value;

        return value;
    }

    private static readonly ConcurrentDictionary<Type, bool> s_unhashableTypes = new();
    private static readonly ConcurrentDictionary<Type, bool> s_signedZeroTypes = new();

    /// <summary>
    /// Panics with Go's text when an interface key's dynamic value cannot be hashed, on the paths where
    /// Go refuses the key WITHOUT hashing it: a lookup or delete on an EMPTY or NIL map, which is where a
    /// Dictionary never hashes at all and so needs the explicit call (mapKeyError on the Used() == 0 path).
    /// </summary>
    /// <param name="key">The key, adapters and all.</param>
    /// <remarks>
    /// Go 1.26 raises <c>maps.unhashableTypeError</c> here (<c>hash of unhashable type: T</c>, no
    /// <c>runtime error: </c> prefix; see <see cref="go.golib.RuntimeErrorPanic.UnhashableKey"/>), where Go 1.24
    /// raised the prefixed <c>errorString</c>. The hash path keeps <c>errorString</c> in both releases
    /// and is <see cref="InterfacePartHash"/>. Here no hash runs, so the key's VALUE is walked through every
    /// interface part (unhashableValueOf), which costs a box and a reflective read of each such part, paid only on
    /// an empty or nil map.
    /// </remarks>
    public static void CheckHashable(object? key)
    {
        if (UnhashableTypeOf(RootOf(key)) is { } unhashable)
            throw go.golib.RuntimeErrorPanic.UnhashableKey(unhashable);
    }

    private static readonly ConcurrentDictionary<Type, bool> s_interfacePartTypes = new();

    /// <summary>
    /// Whether a value of <paramref name="type"/> can hold an interface value: the type is an interface, or an array or
    /// struct with an interface part. Only such a value can be unhashable or uncomparable by its DYNAMIC contents when its
    /// type is not; Go hashes and compares those contents.
    /// </summary>
    /// <param name="type">A Go type.</param>
    internal static bool HasInterfaceParts(Type type) =>
        s_interfacePartTypes.GetOrAdd(type, static t => interfacePartWithin(t, 0));

    private static bool interfacePartWithin(Type type, int depth)
    {
        if (depth > 64)
            return false;

        if (type.IsInterface || type == typeof(object))
            return true;

        switch (GoReflect.KindOf(type))
        {
            case GoReflect.Array:
                return GoReflect.ElementType(type) is { } element && interfacePartWithin(element, depth + 1);
            case GoReflect.Struct:
                foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(type))
                {
                    if (interfacePartWithin(field.Type, depth + 1))
                        return true;
                }

                return false;
            default:
                return false;
        }
    }

    private static Type? UnhashableTypeOf(object? root) => unhashableValueOf(root, 0);

    // The unhashable type in a key's VALUE: first its type (isUnhashable, cached), then, where the type has an
    // interface part, the dynamic value held there, as Go's hash follows it: `[1]any{f}` with f a func reports
    // `func()`, and a struct whose `any` field holds a slice reports `[]int`. The type reported is the whole dynamic
    // type, as in Go: a struct `T` with a slice field is `main.T`, not `[]int`.
    private static Type? unhashableValueOf(object? root, int depth)
    {
        // The dominant dynamic types are hashable and answer without the per-type cache.
        if (root is null or IConvertible or @string)
            return null;

        // A nil func, as the carrier of its type or in the adapter of an interface it implements (InterfacePartHash).
        if (root is NilFuncValue nilFunc)
            return nilFunc.Type;

        if (root is go.golib.NamedTypeValue named)
            return unhashableValueOf(named.Value, depth) is null ? null : named.Type;

        if (root is IValueAdapter { Value: null } && GoReflect.ValueAdapterWrappedType(root.GetType()) is { } wrapped)
            return wrapped;

        Type type = root.GetType();

        if (s_unhashableTypes.GetOrAdd(type, static t => isUnhashable(t, 0)))
            return type;

        if (depth > 64 || !HasInterfaceParts(type))
            return null;

        switch (GoReflect.KindOf(type))
        {
            case GoReflect.Array when root is IEnumerable elements:
                foreach (object? element in elements)
                {
                    if (unhashableValueOf(RootOf(element), depth + 1) is { } inElement)
                        return inElement;
                }

                return null;
            case GoReflect.Struct:
                foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(type))
                {
                    if (HasInterfaceParts(field.Type) && unhashableValueOf(RootOf(field.Read(root)), depth + 1) is { } inField)
                        return inField;
                }

                return null;
            default:
                return null;
        }
    }

    // Whether a type has no hash in Go (its abi.Type.Equal is nil): a slice, map or func, and a struct or array with a
    // part that is one. An interface-typed FIELD is not followed here (its dynamic value is not in the type):
    // unhashableValueOf follows it by value.
    private static bool isUnhashable(Type type, int depth)
    {
        if (depth > 64)
            return false;

        switch (GoReflect.KindOf(type))
        {
            case GoReflect.Slice:
            case GoReflect.Map:
            case GoReflect.Func:
                return true;
            case GoReflect.Array:
                return GoReflect.ElementType(type) is { } element && isUnhashable(element, depth + 1);
            case GoReflect.Struct:
                foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(type))
                {
                    if (isUnhashable(field.Type, depth + 1))
                        return true;
                }

                return false;
            default:
                return false;
        }
    }

    /// <summary>
    /// Reports whether a key of <paramref name="keyType"/> can hold a SIGNED ZERO -- the one case
    /// where two keys Go's <c>==</c> calls equal are still distinguishable, so an overwrite must
    /// replace the stored key (Go's NeedKeyUpdate; strings are also in Go's set, but no Go program
    /// can observe which of two equal strings a map kept).
    /// </summary>
    /// <param name="keyType">A map key type.</param>
    public static bool MayHoldSignedZero(Type keyType) =>
        s_signedZeroTypes.GetOrAdd(keyType, static t => signedZeroWithin(t, 0));

    private static bool signedZeroWithin(Type type, int depth)
    {
        if (depth > 64)
            return false;

        switch (GoReflect.KindOf(type))
        {
            case GoReflect.Float32:
            case GoReflect.Float64:
            case GoReflect.Complex64:
            case GoReflect.Complex128:
            case GoReflect.Interface:
                return true;
            case GoReflect.Array:
                return GoReflect.ElementType(type) is { } element && signedZeroWithin(element, depth + 1);
            case GoReflect.Struct:
                foreach (GoReflect.GoFieldInfo field in GoReflect.GoFields(type))
                {
                    if (signedZeroWithin(field.Type, depth + 1))
                        return true;
                }

                return false;
            default:
                return false;
        }
    }

    /// <summary>
    /// Reports whether a key VALUE may carry a zero whose sign an overwrite has to preserve. Exact for
    /// a raw float or complex; conservative (true) for a struct, an array or a named float, which
    /// only costs such a key an extra remove-and-add on overwrite.
    /// </summary>
    /// <param name="key">The key, adapters and all.</param>
    public static bool KeyMayCarryZero(object? key)
    {
        // The raw dynamic values an interface key overwhelmingly holds, before any adapter unwrap.
        switch (key)
        {
            case null:
                return false;
            case double value:
                return value == 0;
            case @string:
                return false;
        }

        object? root = RootOf(key);

        return root switch
        {
            null => false,
            double value => value == 0,
            float value => value == 0,
            System.Numerics.Complex value => value.Real == 0 || value.Imaginary == 0,
            complex64 value => value.Real == 0 || value.Imaginary == 0,
            IConvertible or @string => false,
            _ => MayHoldSignedZero(root.GetType())
        };
    }
}

public static partial class GoReflect
{
    /// <summary>
    /// Panics with Go's "hash of unhashable type" text when a map key's dynamic value cannot be
    /// hashed -- for reflect's nil-map arms, which answer without reaching the map at all.
    /// </summary>
    /// <param name="key">The marshalled key.</param>
    public static void CheckMapKeyHashable(object? key) => GoEqualityComparer.CheckHashable(key);
}
