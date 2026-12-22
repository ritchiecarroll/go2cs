//******************************************************************************************************
//  GoReflect.PointerConversions.cs - Gbtc
//
//  Copyright © 2026, Grid Protection Alliance.  All Rights Reserved.
//
//  Licensed to the Grid Protection Alliance (GPA) under one or more contributor license agreements. See
//  the NOTICE file distributed with this work for additional information regarding copyright ownership.
//  The GPA licenses this file to you under the MIT License (MIT), the "License"; you may not use this
//  file except in compliance with the License. You may obtain a copy of the License at:
//
//      http://opensource.org/licenses/MIT
//
//  Unless agreed to in writing, the subject software distributed under the License is distributed on an
//  "AS-IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. Refer to the
//  License for the specific language governing permissions and limitations.
//
//  Code Modification History:
//  ----------------------------------------------------------------------------------------------------
//  09/05/2026 - Increment E3 root 5 (reflect.Value.Convert's pointer family)
//       Generated original version of source code.
//
//******************************************************************************************************
// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

namespace go;

// The pointer family of reflect.Value.Convert -- `(*[N]T)(s)` and `(*B)(p)` -- built on the SAME
// aliasing machinery the converter's own emissions use, so a Value handed out here obeys the one
// rule the family has: the result NAMES THE SOURCE'S STORAGE, never a copy of it. A copy would pass
// reflect's convertTests, which compare values, while silently dropping every write a caller makes
// through the converted pointer (image/png's TestWriteRGBA is the corpus witness the slice arm's
// original author recorded) -- so where the managed model has no aliasing representation the
// conversion is REFUSED and the caller panics with Go's "cannot be converted" text rather than
// answering wrong.
public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<(Type, Type), Func<object, object>?> s_pointerReinterpreters = new();

    private static readonly ConcurrentDictionary<(Type, Type), Func<object, object?>> s_pointerViews = new();

    /// <summary>
    /// Go's <c>(*[N]T)(s)</c>: a pointer to an array of length <paramref name="length"/> that ALIASES
    /// the slice's backing store (<see cref="array{T}.Alias"/> -- the same window the language
    /// conversion takes). A defined array pointee wraps the aliased header (its elements are shared
    /// through the backing), and a defined POINTER type is the generated class wrapping the box.
    /// The caller has already applied Go's length rule; a nil slice never reaches here (its
    /// conversion is the destination's nil).
    /// </summary>
    public static object AliasSliceAsArrayPointer(object slice, Type pointerType, nint length)
    {
        Type boxType = underlyingPointerType(pointerType);
        Type pointee = boxPointeeType(boxType) ?? throw new PanicException($"go2cs: reflect: AliasSliceAsArrayPointer: {pointerType} is not a pointer type");
        Type arrayType = wrapperUnderlyingType(pointee) ?? pointee;
        Type elem = ElementType(arrayType) ?? throw new PanicException($"go2cs: reflect: AliasSliceAsArrayPointer: {pointee} is not an array pointee");

        // A defined slice source (`type MyBytes []byte`) is its wrapper; the alias windows the
        // underlying slice<E> it wraps, so the wrapper's backing is exactly what the array shares.
        object source = TryUnwrapWrapperValue(slice, out object? unwrapped) ? unwrapped : slice;

        // The slice's own face (trim stage 3c-1: ISlice<T>'s default member, compiled for every slice type the program
        // has), for exactly the values the generic helper took: a slice of the pointee's element type.
        if (source is not IGoReflectSlice sourceSlice || ((IGoReflectSequence)source).ReflectElementType != elem)
            throw new PanicException($"go2cs: reflect: AliasSliceAsArrayPointer: unsupported slice {source.GetType()}");

        object aliased = sourceSlice.ReflectAliasAsArray(length);

        // A defined array pointee (`type MyBytesArray0 [0]byte`) takes the aliased HEADER through its
        // generated single-argument constructor: the header's backing reference is the alias.
        object pointeeValue = aliased;

        if (arrayType != pointee && !TryConvertTo(aliased, pointee, out pointeeValue!))
            throw new PanicException($"go2cs: reflect: AliasSliceAsArrayPointer: cannot wrap {arrayType} as {pointee}");

        return wrapPointerBox(NewPointerBox(pointee, pointeeValue), pointerType);
    }

    /// <summary>
    /// Go's <c>(*B)(unsafe.Pointer(p))</c> as a VIEW: the pointer reflect.NewAt and an interface header's store read a box
    /// of another pointee through, answering what go2cs's own cast ALIASES (COORD 2026-12-08, one pointer family), FIRSTFIELD's
    /// outward step included: the cast takes that step on its prefix downcast's miss (I9-CAST-OUTWARD-CONTAINER). In order:
    /// the same pointee; a first-field container of exactly the destination type, outward (a struct's first field starts the
    /// struct); the cast's aliasing arms (<see cref="PointerExtensions.Reinterpret{T,TDst}"/>: the
    /// storage alias, a chain-root re-view, a prefix projection, a first-field definition, a prefix downcast to a parent);
    /// an ARRAY pointee re-typed through its header; and each first-field container, outward, viewed the same way. A
    /// defined pointer type's wrap or unwrap of the box rides every arm. Anything else answers false and the caller refuses
    /// by name: never the address route, never a copy.
    /// </summary>
    /// <remarks>
    /// A Go CONVERSION between pointer types (reflect's Value.Convert) is not a view: it takes
    /// <see cref="TryConvertTypedPointer"/>, which this reach must not leak into.
    /// </remarks>
    public static bool TryConvertPointer(object? box, Type dstPointerType, out object? result) => tryConvertPointer(box, dstPointerType, view: true, out result);

    /// <summary>
    /// Go's <c>(*B)(p)</c> between pointer types whose pointees have ONE representation, for reflect's Value.Convert: the
    /// identity-preserving reinterpret (<see cref="PointerExtensions.Reinterpret{T,TDst}"/>, aliasing the source's slot --
    /// `*int` as `*integer`, `*MyBuffer` as `*bytes.Buffer`), a defined pointer type's wrap or unwrap of the same box, or
    /// an ARRAY pointee re-typed through its header (the elements alias; `*[0]byte` as `*MyBytesArray0`). Anything else --
    /// a pointee the managed model cannot alias (a defined pointer TYPE as the pointee, `**uintptr` as `*T`) -- answers
    /// false, and the caller refuses rather than copying.
    /// </summary>
    /// <remarks>
    /// Wider than Go on its own: any pair of one storage converts (`*int` as `*float64`). Value.Convert asks Go's convertOp
    /// first, so it reaches this door only for a pair Go converts (I9-VALUECONVERT-PTR-OVERREACH, COORD 2026-12-08).
    /// </remarks>
    public static bool TryConvertTypedPointer(object? box, Type dstPointerType, out object? result) => tryConvertPointer(box, dstPointerType, view: false, out result);

    private static bool tryConvertPointer(object? box, Type dstPointerType, bool view, out object? result)
    {
        result = null;
        Type dstBoxType = underlyingPointerType(dstPointerType);
        Type? dstPointee = boxPointeeType(dstBoxType);

        if (dstPointee is null)
            return false;

        // A defined pointer SOURCE (`MyBytesArrayPtr0`) is a generated class around the box it names.
        object? src = box;

        if (src is not null && !src.GetType().IsGenericType && TryUnwrapWrapperValue(src, out object? innerBox))
            src = innerBox;

        // Go's nil converts to the destination's nil, whatever the pointee -- the caller minted it.
        if (src is null || src is INilPointer { IsNilPointer: true })
            return false;

        Type? srcPointee = boxPointeeType(src.GetType());

        if (srcPointee is null)
            return false;

        object? converted;

        if (srcPointee == dstPointee)
        {
            converted = src;
        }
        else if (view && firstFieldContainerOf(src, dstBoxType) is { } container)
        {
            // A first field and every struct it starts share the address: a container of exactly the destination type is
            // the answer itself, ahead of any view of the field.
            converted = container;
        }
        else if (view)
        {
            if (aliasOnlyView(src, srcPointee, dstPointee) is { } aliased)
            {
                converted = aliased;
            }
            else if (tryRetypeArrayPointer(src, srcPointee, dstPointee, dstBoxType, view, out object? retyped))
            {
                converted = retyped!;
            }
            else
            {
                // The field's own storage cannot be read as the destination: the nearest container that can be is, outward.
                for (object? parent = (src as IFirstFieldView)?.FirstFieldParent; parent is not null; parent = (parent as IFirstFieldView)?.FirstFieldParent)
                {
                    if (tryConvertPointer(parent, dstPointerType, view: true, out result))
                        return true;
                }

                return false;
            }
        }
        else if (reinterpretView(src, srcPointee, dstPointee) is { } reinterpreted)
        {
            converted = reinterpreted;
        }
        else if (tryRetypeArrayPointer(src, srcPointee, dstPointee, dstBoxType, view, out object? retyped))
        {
            converted = retyped!;
        }
        else
        {
            return false;
        }

        result = wrapPointerBox(converted, dstPointerType);
        return true;
    }

    // The view door's (*TDst)(p), PointerExtensions.AliasOnlyReinterpret over the pair. Native AOT has no code for a pair no
    // compiled conversion names, and closing the method there ended the program: it takes the destination's own compiled
    // view (GoTypeOps.IStorageViews), the same arms but for a package's projection of a descriptor: the one there is
    // answers *abi.MapType, and a program cannot import internal/abi to name it.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotGuardedJustification)]
    private static object? aliasOnlyView(object src, Type srcPointee, Type dstPointee)
    {
        if (!golib.TypeExtensions.IsDynamicCodeSupported)
            return ((GoTypeOps.IStorageViews)GoTypeOps.Of(dstPointee)).View(src);

        return s_pointerViews.GetOrAdd((srcPointee, dstPointee), static key =>
        {
            MethodInfo aliasOnly = typeof(PointerExtensions).GetMethod(nameof(PointerExtensions.AliasOnlyReinterpret), BindingFlags.NonPublic | BindingFlags.Static)!
                .MakeGenericMethod(key.Item1, key.Item2);

            return b => aliasOnly.Invoke(null, [b]);
        })(src);
    }

    // The Value.Convert door's (*TDst)(p), PointerExtensions.Reinterpret over a pair whose storage aliases, or null. Native AOT
    // takes the compiled view, as above.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotGuardedJustification)]
    private static object? reinterpretView(object src, Type srcPointee, Type dstPointee)
    {
        if (!golib.TypeExtensions.IsDynamicCodeSupported)
            return GoTypeOps.Of(dstPointee) is GoTypeOps.IStorageViews views && views.Aliases(src) ? views.View(src) : null;

        return s_pointerReinterpreters.GetOrAdd((srcPointee, dstPointee), static key =>
        {
            (Type from, Type to) = key;
            bool representable = (bool)typeof(PointerExtensions.ReinterpretAliasesStorage<,>)
                .MakeGenericType(from, to).GetField("Value", BindingFlags.NonPublic | BindingFlags.Static)!.GetValue(null)!;

            if (!representable)
                return null;

            MethodInfo reinterpret = typeof(PointerExtensions).GetMethod(nameof(PointerExtensions.Reinterpret), BindingFlags.Public | BindingFlags.Static)!
                .MakeGenericMethod(from, to);

            return b => reinterpret.Invoke(null, [b])!;
        })?.Invoke(src);
    }

    // An ARRAY pointee re-typed through its header: the array arm of both pointer doors.
    private static bool tryRetypeArrayPointer(object src, Type srcPointee, Type dstPointee, Type dstBoxType, bool view, out object? retyped)
    {
        retyped = null;

        if (KindOf(srcPointee) != Array || KindOf(dstPointee) != Array)
            return false;

        // The pointer converted code makes for the same conversion (PointerExtensions.Reinterpret): it shares the elements
        // and has the source's identity. As there, the pointer converted is the one src was itself converted from, so a
        // conversion back answers that pointer.
        object root = ReinterpretAliasing.UltimateRoot(src);

        if (!ReferenceEquals(root, src) && KindOf(boxPointeeType(root.GetType()) ?? typeof(object)) == Array &&
            tryConvertPointer(root, dstBoxType, view, out retyped))
            return true;

        if (((IGoReflectBox)src).ShareArrayElements() is { } elements && GoTypeOps.Of(dstPointee) is GoTypeOps.ISharedArrayBoxes ops &&
            ops.NewSharedArrayBox(root, elements) is { } shared)
        {
            retyped = shared;
            return true;
        }

        // A box with no array value to share: its elements are read out and re-typed.
        if ((wrapperUnderlyingType(srcPointee) ?? srcPointee) != (wrapperUnderlyingType(dstPointee) ?? dstPointee))
            return false;

        object? header = ((IGoReflectBox)src).ReadBoxSlotPublished();

        if (header is null || !TryConvertTo(header, dstPointee, out object? retypedHeader) || retypedHeader is null)
            return false;

        retyped = NewPointerBox(dstPointee, retypedHeader);
        return true;
    }

    // The nearest first-field container, outward, that is a box of exactly the destination box type, or null.
    private static object? firstFieldContainerOf(object src, Type dstBoxType)
    {
        for (object? parent = (src as IFirstFieldView)?.FirstFieldParent; parent is not null; parent = (parent as IFirstFieldView)?.FirstFieldParent)
        {
            if (dstBoxType.IsInstanceOfType(parent))
                return parent;
        }

        return null;
    }

    /// <summary>
    /// A COPY of <paramref name="src"/> re-typed as <paramref name="dstType"/> when the two value types have
    /// ONE representation -- Go's value conversion between struct types identical up to their tags
    /// (`struct{ x int "a" }` to `struct{ x int "b" }`, two lifted C# structs of one shape). False for
    /// anything else; the caller refuses rather than guessing.
    /// </summary>
    /// <remarks>
    /// Trim stage 3c-2a: the copy is FIELD-WISE over the field metadata the type registry keeps, not a byte
    /// reinterpret closed over the pair with MakeGenericMethod (which Native AOT cannot). Never a raw byte copy:
    /// these structs carry managed references (a string, a slice's backing, a pointer), and a raw copy would bypass
    /// the GC's write barriers. Go's conversion IS a copy (classified 2026-10-09: a write through either value is
    /// not seen through the other, in Go and here), so a field-wise one is the same value. The shapes it admits are
    /// PointerExtensions' LayoutCompatible relation, in its own order: one side a (possibly nested) single-field
    /// wrapper over the other, or the same fields in the same order, each the same type or itself compatible. The
    /// old gate also admitted two reference-free structs of any shape by size alone, a byte pun reflect never needs:
    /// it calls this only for Go structs of identical underlying type, whose lifted fields correspond one to one.
    /// </remarks>
    public static bool TryReinterpretValue(object src, Type dstType, out object? result)
    {
        Type srcType = src.GetType();

        if (srcType == dstType)
        {
            result = src;
            return true;
        }

        return tryCopyFieldWise(src, srcType, dstType, out result);
    }

    private static bool tryCopyFieldWise(object src, Type from, Type to, out object? result)
    {
        result = null;

        if (from == to)
        {
            result = src;
            return true;
        }

        if (!from.IsValueType || !to.IsValueType || from.IsPrimitive || to.IsPrimitive || from.IsEnum || to.IsEnum)
            return false;

        // One side a single-field wrapper over the other (the generated defined-type-over-struct wrapper, the
        // embedding idiom): unwrap the source down to the destination, or wrap the source up to it.
        if (singleFieldUnwrapped(from) == to)
        {
            object inner = src;

            // A layout-twin field is read as the generic struct it stores (GoReflect.TwinFields.cs).
            for (Type type = from; type != to; type = GoFieldTypeOf(GoFieldMetadata.InstanceFields(type)[0]))
                inner = GetGoFieldValue(GoFieldMetadata.InstanceFields(type)[0], inner)!;

            result = inner;
            return true;
        }

        if (singleFieldUnwrapped(to) == from)
        {
            result = wrapFieldWise(src, from, to);
            return true;
        }

        // The same fields in the same order, all the way down.
        FieldInfo[] fromFields = GoFieldMetadata.InstanceFields(from), toFields = GoFieldMetadata.InstanceFields(to);

        if (fromFields.Length == 0 || fromFields.Length != toFields.Length)
            return false;

        object destination = uninitializedValue(to);

        for (int i = 0; i < fromFields.Length; i++)
        {
            // Fields compare and copy as their Go types: a layout twin (one side or both) as the generic struct it
            // stores, never as its cell.
            object? value = GetGoFieldValue(fromFields[i], src);
            Type fromType = GoFieldTypeOf(fromFields[i]), toType = GoFieldTypeOf(toFields[i]);

            if (fromType != toType)
            {
                // A differing field must be a compatible value type; a reference field of another type never is.
                if (value is null || !tryCopyFieldWise(value, fromType, toType, out value))
                    return false;
            }

            SetGoFieldValue(toFields[i], destination, value);
        }

        result = destination;
        return true;
    }

    // `to` holding `src` at the bottom of its single-field chain.
    private static object wrapFieldWise(object src, Type from, Type to)
    {
        if (to == from)
            return src;

        FieldInfo field = GoFieldMetadata.InstanceFields(to)[0];
        object wrapper = uninitializedValue(to);

        SetGoFieldValue(field, wrapper, wrapFieldWise(src, from, GoFieldTypeOf(field)));

        return wrapper;
    }

    // The type a chain of single-field value types bottoms out at (PointerExtensions' UnwrapSingleField).
    private static Type singleFieldUnwrapped(Type type)
    {
        // Bounded: each hop strictly descends into a field's type, and a struct cannot contain itself.
        while (type.IsValueType && !type.IsPrimitive && !type.IsEnum && GoFieldMetadata.InstanceFields(type) is [var only])
            type = GoFieldTypeOf(only);

        return type;
    }

    // A value type's zero, its fields then stored one by one (trim stage 3c-2a).
    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification =
        "No constructor runs: the zero value's fields are all stored by the field-wise copy. The types are Go structs " +
        "the program converts between, which it has constructed, and whose fields the type registry keeps.")]
    private static object uninitializedValue(Type type) => RuntimeHelpers.GetUninitializedObject(type);

    /// <summary>
    /// The same channel (same core -- the queue, its lock, its waiters) re-stamped with
    /// <paramref name="cargo"/>: <c>reflect.Value.Convert</c> between channel types hands out a value
    /// that DESCRIBES itself with the destination's direction (`chan<- int` from a `chan int`), which
    /// on this bridge is cargo on the channel VALUE (<see cref="channel{T}.WithCargo"/>). A value that
    /// is not a <c>channel&lt;T&gt;</c> is returned as it is.
    /// </summary>
    public static object WithChanCargo(object channel, ChanCargo? cargo)
    {
        // channel<T>'s own face (trim stage 3c-1), which only channel<T> implements: the values the generic helper took.
        return channel is IGoReflectChannel restampable ? restampable.ReflectWithCargo(cargo) : channel;
    }

    // The ж<X> a defined pointer type wraps (its generated single-argument constructor's parameter),
    // or the type itself for a plain ж<X>.
    private static Type underlyingPointerType(Type pointerType)
    {
        if (pointerType.IsGenericType)
            return pointerType;

        return wrapperConstructorOf(pointerType)?.GetParameters()[0].ParameterType ?? pointerType;
    }

    /// <summary>
    /// A generated named-pointer wrapper (<c>type P *T</c>, a struct over a <c>ж&lt;T&gt;</c>): the box type it wraps and
    /// its constructor over that box. A plain <c>ж&lt;T&gt;</c> and <c>unsafe.Pointer</c> are not wrappers.
    /// </summary>
    /// <remarks>
    /// Cached per type: the interface header asks this of every non-pointer class it materializes (a delegate, a
    /// channel), and the interface walk behind the answer allocates on each call.
    /// </remarks>
    internal static bool TryNamedPointerWrapper(Type type, [NotNullWhen(true)] out Type? boxType, [NotNullWhen(true)] out ConstructorInfo? constructor)
    {
        (Type BoxType, ConstructorInfo Constructor)? wrapper = s_namedPointerWrappers.GetOrAdd(type, static t => namedPointerWrapperOf(t));

        boxType = wrapper?.BoxType;
        constructor = wrapper?.Constructor;

        return wrapper is not null;
    }

    /// <summary>A generated wrapper over <c>unsafe.Pointer</c> (<c>type UP unsafe.Pointer</c>): its constructor over the pointer.</summary>
    /// <remarks>
    /// Known by its DEFINITION, the marker that names what it is defined over and the <c>m_value</c> that holds it, never by
    /// its constructor: the struct <c>type S struct{ U unsafe.Pointer }</c> has the same one-argument constructor and is not
    /// a pointer. Taken for one, its live value read as a nil Data word (A's read of ba3efb9a98).
    /// </remarks>
    internal static bool TryUnsafePointerWrapper(Type type, [NotNullWhen(true)] out ConstructorInfo? constructor)
    {
        constructor = s_unsafePointerWrappers.GetOrAdd(type, static t =>
            t.IsValueType && goTypeMarkerOf(t) is { Definition: { Length: > 0 } and not "dyn" } &&
            GoFieldNamed(t, "m_value") is { } value && InterfaceHeaders.IsUnsafePointer(value.FieldType)
                ? wrapperConstructorOf(t)
                : null);

        return constructor is not null;
    }

    private static readonly ConcurrentDictionary<Type, ConstructorInfo?> s_unsafePointerWrappers = new();

    private static readonly ConcurrentDictionary<Type, (Type BoxType, ConstructorInfo Constructor)?> s_namedPointerWrappers = new();

    private static (Type BoxType, ConstructorInfo Constructor)? namedPointerWrapperOf(Type type)
    {
        if (!IsDefinedPointerType(type))
            return null;

        ConstructorInfo? constructor = wrapperConstructorOf(type);
        Type? boxType = constructor?.GetParameters()[0].ParameterType;

        return boxType is not null && boxPointeeType(boxType) is not null ? (boxType, constructor!) : null;
    }

    /// <summary>
    /// Whether <paramref name="type"/> is a generated DEFINED POINTER type (<c>type PT *int</c>): go2cs-gen's struct
    /// over one box, the only type that implements golib's ICorePointer over ITSELF (<c>PT : ICorePointer&lt;PT, nint&gt;</c>).
    /// ж&lt;T&gt; implements it over itself too, but is a class, and a golib struct that implements IPointer&lt;T&gt; for
    /// some other reason names no such TSelf, so neither is read as a defined pointer type.
    /// </summary>
    internal static bool IsDefinedPointerType(Type type) =>
        type.IsValueType && ContainerInterfaceArguments(type, typeof(ICorePointer<,>)) is [{ } self, _] && self == type;

    // The single field a generated named-type wrapper carries (`type MyBytesArray0 [0]byte` ->
    // array<byte>), or null for a type that is not a wrapper.
    private static Type? wrapperUnderlyingType(Type t)
    {
        return t.IsGenericType ? null : wrapperConstructorOf(t)?.GetParameters()[0].ParameterType;
    }

    // The slice<X> a slice type is: itself, or what a defined one (`type Tags []string`) is over. Null for any other type,
    // and for a defined generic slice, whose wrapper names no closed underlying type.
    internal static Type? SliceTypeUnder(Type type) => s_sliceTypes.GetOrAdd(type, static type =>
    {
        for (Type? under = type; under is not null; under = KindOf(under) == Slice ? wrapperUnderlyingType(under) : null)
        {
            if (under.IsGenericType && under.GetGenericTypeDefinition() == typeof(slice<>))
                return under;
        }

        return null;
    });

    private static readonly System.Collections.Concurrent.ConcurrentDictionary<Type, Type?> s_sliceTypes = new();

    // The pointee of a box type: walk the base chain to ж<T> (StandardBox<T>, FieldRefBox<T>, ...).
    internal static Type? boxPointeeType(Type boxType)
    {
        for (Type? t = boxType; t is not null; t = t.BaseType)
        {
            if (t.IsGenericType && t.GetGenericTypeDefinition() == typeof(ж<>))
                return t.GetGenericArguments()[0];
        }

        return null;
    }

    // A defined POINTER destination is the generated class around the box.
    private static object wrapPointerBox(object box, Type pointerType)
    {
        if (pointerType.IsGenericType || pointerType.IsInstanceOfType(box))
            return box;

        return TryConvertTo(box, pointerType, out object? named) && named is not null
            ? named
            : throw new PanicException($"go2cs: reflect: cannot wrap {box.GetType()} as the defined pointer type {pointerType}");
    }
}
