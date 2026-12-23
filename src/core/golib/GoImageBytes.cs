// GoImageBytes.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable CheckNamespace
// ReSharper disable InconsistentNaming

using System;
using System.ComponentModel;
using System.Reflection;
using static go.GoReflect;

namespace go.golib
{
    /// <summary>
    /// The Go-layout bytes of a REFERENCE-BEARING struct, kept as a slice: Go's
    /// <c>b := (*[unsafe.Sizeof(s)]byte)(unsafe.Pointer(&amp;s))[:]</c> where nothing names <c>s</c> after it.
    /// </summary>
    /// <remarks>
    /// <para>
    /// golang.org/x/net attaches a socket filter this way: <c>unix.SockFprog</c> holds a length and a pointer, and the
    /// program hands its bytes to <c>setsockopt</c>. A struct that holds a Go pointer has no address in go2cs, so its bytes
    /// cannot be aliased. <see cref="GoImage{S}"/> serves <c>copy</c>, which is one statement. Here the slice outlives the
    /// statement, and it is a separate object, which only a later use of the struct could tell; the converter emits this
    /// member only where there is none (goImageCopyView.go).
    /// </para>
    /// <para>
    /// A pointer in the struct is written as the address of what it points to, pinned as any pointer converted to a
    /// <c>uintptr</c> is, and the slice keeps the struct, so the pin lives as long as the bytes. A pointer whose pointee has
    /// no address, a non-nil <c>unsafe.Pointer</c>, and a string, slice, map, channel, func or interface have no image, and
    /// are refused by name.
    /// </para>
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static class GoImageBytes
    {
        /// <summary>The bytes of <paramref name="box"/>'s struct at Go's own offsets, padding zero.</summary>
        public static slice<byte> Of<S>(ж<S>? box)
        {
            if (box is null || box.IsNilPointer)
                throw RuntimeErrorPanic.NilPointerDereference();

            slice<byte> image = NativeStructMarshal.ImageBytes(box.ValueSlot!, typeof(S));
            NativeSliceAnchors<byte>.Keep(in image, box);

            return image;
        }
    }
}

namespace go
{
    public static unsafe partial class NativeStructMarshal
    {
        internal static slice<byte> ImageBytes(object value, Type type)
        {
            if (KindOf(type) != GoReflect.Struct || DeepRefusal(type) is not null)
                throw noImage(type, DeepRefusal(type) ?? type.Name, "is held as a managed reference");

            slice<byte> image = builtin.make<slice<byte>>(GoSizeOf(type));

            fixed (byte* at = image.ToSpan())
                writeImage(value, type, at, type, type.Name);

            return image;
        }

        private static Exception noImage(Type type, string field, string why) =>
            builtin.panic($"go2cs: the bytes of a {type.Name} cannot be read as a slice: its field {field} {why}, and memory holds no image of one");

        // The value at `at`, at Go's own offsets. `name` is the field it is read from, for a refusal.
        private static void writeImage(object? value, Type type, byte* at, Type root, string name)
        {
            switch (KindOf(type))
            {
                case GoReflect.Struct:
                    GoFieldInfo[] fields = GoFields(type);
                    nint[] offsets = GoFieldOffsets(type)!;

                    for (int i = 0; i < fields.Length; i++)
                        writeImage(readField(fields[i], value!), fields[i].Type, at + offsets[i], root, fields[i].Name);

                    break;
                case GoReflect.Array when InlineArrayLength(type) == 0:
                    Type element = ElementType(type)!;
                    nint stride = GoSizeOf(element);
                    IArray array = (IArray)value!;

                    for (nint i = 0; i < array.Length; i++)
                        writeImage(array[i], element, at + i * stride, root, name);

                    break;
                case GoReflect.UnsafePointer:
                    if (!IsNilGoValue(value))
                        throw noImage(root, name, "is an unsafe.Pointer that is not nil");

                    break;
                case GoReflect.Pointer:
                    if (value is not IGoReflectBox { IsNilPointer: false } pointer)
                        break;

                    nuint address = pointer.NativeArgumentAddress();

                    if (ManagedPointerTokens.IsTaggedToken(address))
                        throw noImage(root, name, "points to a value that holds a managed reference");

                    *(nuint*)at = address;
                    break;
                default:
                    Leaf.Of(type)!.Write(value!, at);
                    break;
            }
        }
    }
}
