// ж.HeaderBoxes.Shared.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;

namespace go.golib;

/// <summary>
/// The methods of <see cref="InterfaceHeaderBox{TDst}"/> that never use TDst, here so that each is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class InterfaceHeaderBox
{
    // What the pointer in a header's typed Data field was made from (InterfaceHeaders.WordSourcesOf). It lives as long as the pointer.
    internal static readonly System.Runtime.CompilerServices.ConditionalWeakTable<object, object> s_typedDataWords = new();

    // The struct S of a ж<S> field that is Go's *itab as reflect2 declares it: exactly two unsafe.Pointer fields.
    internal static Type? ItabOf(Type field)
    {
        if (!field.IsGenericType || field.GetGenericTypeDefinition() != typeof(ж<>) ||
            field.GetGenericArguments()[0] is not { IsValueType: true, IsPrimitive: false, IsEnum: false } itab)
        {
            return null;
        }

        FieldInfo[] words = GoFieldMetadata.InstanceFields(itab);

        return words.Length == 2 && Array.TrueForAll(words, static word => word.FieldType.IsClass && typeof(IUnsafePointer).IsAssignableFrom(word.FieldType)) ? itab : null;
    }

    // The type descriptor a type word's pointer names. A word read off reflect, `unpackEFace(reflect.TypeOf(x)).data`
    // (reflect2), carries reflect's *rtype, a reinterpret view of the descriptor: its root is the descriptor itself. A pointer
    // to a struct of the program's own that cannot alias the descriptor has its number (GoTypeOps.IStorageViews.CarriedView).
    internal static object DescriptorIn(object pointer)
    {
        object root = ReinterpretAliasing.UltimateRoot(pointer);

        // A pointer to a descriptor's first field is a pointer to the descriptor: `struct{ typ *uintptr; ptr unsafe.Pointer }`.
        while (InterfaceHeaders.SystemTypeOf(root) is null && root is IFirstFieldView { FirstFieldParent: { } parent })
            root = ReinterpretAliasing.UltimateRoot(parent);

        return root is IGoReflectBox { NativeAddress: var number } && ManagedPointerTokens.IsTaggedToken(number) && ManagedPointerTokens.Resolve(number) is { } named
            ? ReinterpretAliasing.UltimateRoot(named)
            : root;
    }

    internal static bool IsNumber(Type type) => GoReflect.KindOf(type) is >= GoReflect.Int and <= GoReflect.Complex128;

    // The E of a Go pointer type: the type argument of the ж<E> it is or derives from.
    internal static Type? PointeeOf(Type pointer)
    {
        for (Type? type = pointer; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    // unsafe.Pointer is a box of its number (StringHeaderBox reads it the same way): nil is a null reference or number 0.
    internal static bool IsNilWord(object? word) => word is null || word is ж<uintptr> number && (number.IsNull || number.Value.Value == 0);
}

/// <summary>
/// The Data field of a slice's or a string's header that is a pointer: an <c>unsafe.Pointer</c>, or a pointer to an element,
/// <c>struct{ Data *byte; Len, Cap int }</c>.
/// </summary>
internal static class HeaderPointer
{
    /// <summary>
    /// What makes a header's Data of type <paramref name="field"/> from the box of the first element, or from null for a nil
    /// pointer; or null where the type is no pointer.
    /// </summary>
    // unsafe.Pointer is the one IUnsafePointer (no generated type implements it), in an assembly golib cannot reference, so
    // its factory for a box known only as an object, FromBoxObject, is found by name; SliceHeaderReinterpretTests pins it. The
    // dependency keeps that method in a trimmed publish (trim stage 1, docs/PLAN-golib-full-trim.md). The trimmer reads its
    // type name as a documentation ID, so the nested type is unsafe_package.Pointer, not unsafe_package+Pointer.
    [System.Diagnostics.CodeAnalysis.DynamicDependency("FromBoxObject", "go.unsafe_package.Pointer", "go.unsafe")]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070",
        Justification = "field is unsafe.Pointer, whose FromBoxObject the DynamicDependency on this method keeps.")]
    internal static Func<object?, object?>? FactoryOf(Type field)
    {
        if (field.IsGenericType && field.GetGenericTypeDefinition() == typeof(ж<>))
        {
            // Over a slice of another element type the pointer is what `(*T)(unsafe.Pointer(&b[0]))` answers.
            Type pointee = field.GetGenericArguments()[0];
            return element => element is null || field.IsInstanceOfType(element) ? element : ((GoTypeOps.IStorageViews)GoTypeOps.Of(pointee)).CarriedView(element);
        }

        if (!field.IsClass || !typeof(IUnsafePointer).IsAssignableFrom(field))
            return null;

        MethodInfo? fromBox = field.GetMethod("FromBoxObject", BindingFlags.Public | BindingFlags.Static, [typeof(object)]);
        return fromBox is null || !field.IsAssignableFrom(fromBox.ReturnType) ? null : element => fromBox.Invoke(null, [element]);
    }

    /// <summary>The number a header's Data pointer stands for, and the box behind it.</summary>
    internal static nuint WordOf(object? data, out object? carried)
    {
        if (data is IUnsafePointer pointer)
        {
            carried = pointer.RetainedSource;
            return data is ж<uintptr> { IsNull: false } word ? word.Value.Value : 0;
        }

        carried = data is INilPointer { IsNilPointer: false } ? data : null;
        return carried is null ? 0 : ((INilPointer)carried).StableAddress();
    }
}

/// <summary>
/// The part of <see cref="StringHeaderBox{TDst}"/> that never uses TDst, here so that it is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class StringHeaderBox
{
    // The same window over the same backing: Go's two words, compared as words rather than as bytes.
    internal static bool SameWindow(@string left, @string right)
    {
        return left.SameWindowAs(right);
    }
}

/// <summary>
/// The part of <see cref="HeaderSliceBox{T, TDst}"/> that never uses its types, here so that it is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class HeaderSliceBox
{
    // A slice's words: its window, and the address where the memory is not an array's.
    internal static (object? backing, nint low, nint len, nint cap, nuint address) SliceWords(object slice)
    {
        (object? backing, nint low, nint len, nint cap) = ((IGoReflectSlice)slice).ReflectDescribe();
        return (backing, low, len, cap, ((ISliceBacking)slice).NativeBase);
    }

    internal static (bool nil, bool native, nuint address) WordsOf(object pointer)
    {
        IGoReflectBox box = (IGoReflectBox)pointer;
        return (box.IsNilPointer, box.NativeAddress != 0, box.NativeAddress);
    }

    internal static Func<nuint, nint, nint, object?, object> RebaseOf(IGoReflectSlice zero) =>
        (address, len, cap, root) => zero.ReflectOverNativeMemory(address, len, cap, root);
}
