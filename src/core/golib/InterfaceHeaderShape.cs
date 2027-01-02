// InterfaceHeaderShape.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using static go.golib.InterfaceHeaderBox;

namespace go.golib;

/// <summary>Whether <typeparamref name="H"/> is shaped as an interface's header, and how: read once.</summary>
/// <remarks>
/// A cast asks it of every type a program casts from or to, so it holds this one field. What a header does is in
/// <see cref="InterfaceHeaderShape"/>, which is compiled once, and a cast names <see cref="InterfaceHeaderBox{TDst}"/> only
/// where its source is an interface.
/// </remarks>
[UnconditionalSuppressMessage("Trimming", "IL2091", Justification = GoTypeRegistry.RegisteredTypeJustification)]
internal static class HeaderShape<H>
{
    internal static readonly InterfaceHeaderShape? Of = typeof(H).IsValueType ? InterfaceHeaderShape.Read(typeof(H), static () => Activator.CreateInstance<H>()!) : null;
}

/// <summary>
/// A struct of the program's own that has the shape of an interface's header, and the reading and the writing of an interface
/// through its two words. <see cref="InterfaceHeaderBox{TDst}"/> says which structs these are, and what the words mean.
/// </summary>
internal sealed class InterfaceHeaderShape
{
    private readonly Type m_header;
    private readonly FieldInfo m_typeField;
    private readonly FieldInfo m_dataField;
    private readonly Func<object?, object?> m_toWord;       // an unsafe.Pointer of an interface's word
    private readonly Func<object?, object?>? m_toDataField; // the Data field of a word's box, where the field is a pointer to a type
    private readonly bool m_typeIsNumber; // the Type word is declared uintptr

    // The itab header: the struct the first word points at, its type word, and the one pointer per (interface type,
    // descriptor) it reads as. Bounded by the program's types.
    private readonly Type? m_itab;
    private readonly FieldInfo[]? m_itabFields;
    private readonly ConcurrentDictionary<(Type face, object descriptor), object>? m_itabs;

    // The type word as a pointer to a struct of the program's own, `struct{ typ *rtype; ptr unsafe.Pointer }`: the pointer's
    // type, and the one pointer per descriptor it reads as.
    private readonly Type? m_typePointer;
    private readonly ConcurrentDictionary<object, object>? m_typePointers;

    private InterfaceHeaderShape(Type header, FieldInfo typeField, FieldInfo dataField, Func<object?, object?> toWord, Func<object?, object?>? toDataField, Type? typePointer, Type? itab, FieldInfo[]? itabFields)
    {
        m_header = header;
        m_typeField = typeField;
        m_dataField = dataField;
        m_toWord = toWord;
        m_toDataField = toDataField;
        m_typePointer = typePointer;
        m_typePointers = typePointer is null ? null : new ConcurrentDictionary<object, object>(ReferenceEqualityComparer.Instance);
        m_typeIsNumber = typeField.FieldType == typeof(uintptr);
        m_itab = itab;
        m_itabFields = itabFields;
        m_itabs = itab is null ? null : new ConcurrentDictionary<(Type face, object descriptor), object>();
    }

    /// <summary>The shape of the struct <paramref name="header"/>, or null where it is not an interface's header.</summary>
    /// <param name="header">The type a pointer is cast from or to.</param>
    /// <param name="zeroOf">Its zero value as the converter makes it, asked only of a struct with blank fields.</param>
    internal static InterfaceHeaderShape? Read(Type header, Func<object> zeroOf)
    {
        if (!header.IsValueType || header.IsPrimitive || header.IsEnum)
            return null;

        FieldInfo[] fields = GoFieldMetadata.InstanceFields(header);
        List<FieldInfo> words = [];
        List<FieldInfo> blanks = [];

        foreach (FieldInfo field in fields)
        {
            if (typeof(IUnsafePointer).IsAssignableFrom(field.FieldType) && field.FieldType.IsClass ||
                words.Count == 0 && field.FieldType == typeof(uintptr) || words.Count < 2 && PointeeOf(field.FieldType) is not null)
                words.Add(field);
            else if (field.Name.TrimStart('_').Length == 0 && typeof(IArray).IsAssignableFrom(field.FieldType))
                blanks.Add(field);
            else
                return null;
        }

        if (words.Count != 2)
            return null;

        Type word = words[1].FieldType;
        Type? itab = ItabOf(words[0].FieldType);
        FieldInfo[]? itabWords = itab is null ? null : GoFieldMetadata.InstanceFields(itab);

        // Without an itab a pointer is the type word itself. The standard library's own headers, whose first word is an
        // *abi.Type, are left to the code written by hand for them.
        bool typedData = !typeof(IUnsafePointer).IsAssignableFrom(word);
        Type? typePointer = itab is null && words[0].FieldType != typeof(uintptr) && !typeof(IUnsafePointer).IsAssignableFrom(words[0].FieldType) ? words[0].FieldType : null;

        if (typePointer is not null && (PointeeOf(typePointer) is not { } pointee || pointee.FullName == "go.internal.abi_package+Type"))
            return null;

        if (itabWords is not null && !typedData && (itabWords[0].FieldType != word || itabWords[1].FieldType != word))
            return null;

        // A blank array takes Go storage unless it is empty; the converter initializes it with its length.
        if (blanks.Count > 0)
        {
            object zero = zeroOf();

            foreach (FieldInfo blank in blanks)
            {
                if (blank.GetValue(zero) is IArray { Length: not 0 })
                    return null;
            }
        }

        // `struct{ typ *maptype; val *hmap }`, dolthub/maphash's: the word is the same, held as a pointer to a type.
        Func<object?, object?>? toDataField = typedData ? HeaderPointer.FactoryOf(word) : null;
        Func<object?, object?>? toWord = !typedData ? WordFactoryOf(word) : toDataField is null ? null : PointerWords.Of;

        return toWord is null ? null : new InterfaceHeaderShape(header, words[0], words[1], toWord, toDataField, typePointer, itab, itabWords);
    }

    /// <summary>Whether a variable of the interface type <paramref name="face"/> reads as this header.</summary>
    internal bool AppliesTo(Type face) => face == typeof(object) ? m_itab is null : face.IsInterface && !m_typeIsNumber;

    /// <summary>Whether the header is two bare <c>unsafe.Pointer</c> words: no itab in front, and no type word declared as a number or as a pointer to a type.</summary>
    internal bool IsBare => m_itab is null && !m_typeIsNumber && m_typePointer is null && m_toDataField is null;

    /// <summary>Whether the Type word is declared as a number.</summary>
    internal bool TypeIsNumber => m_typeIsNumber;

    internal object? TypeField(object header) => m_typeField.GetValue(header);

    internal object? DataField(object header) => m_dataField.GetValue(header);

    /// <summary>The Data word of what <see cref="DataField"/> answers: the field itself, or the word that the pointer in it was made from.</summary>
    internal object? DataWordOf(object? field) => InterfaceHeaderBox.DataWordOf(field, m_toWord, m_toDataField);

    internal void SetTypeField(object header, object? word) => m_typeField.SetValue(header, word);

    internal void SetDataField(object header, object? word) => m_dataField.SetValue(header, word);

    /// <summary>
    /// Writes to <paramref name="header"/>, a boxed header of two bare words, the words that name <paramref name="descriptor"/>
    /// and <paramref name="data"/>, as <see cref="InterfaceHeaders.WordSourcesOf"/> gives them.
    /// </summary>
    internal object Name(object header, object? descriptor, object? data)
    {
        m_typeField.SetValue(header, m_toWord(descriptor));
        m_dataField.SetValue(header, m_toWord(data));
        return header;
    }

    /// <summary>Writes to <paramref name="header"/>, a boxed header, the two words of a variable of type <paramref name="face"/> that holds <paramref name="value"/>.</summary>
    internal object Fill(object header, object? value, Type face)
    {
        if (value is not null)
        {
            // The Data word is the GO value the interface holds, not a carrier around it (InterfaceHeaders.WordSourcesOf).
            (object descriptor, object? dataBox) = InterfaceHeaders.WordSourcesOf(value, m_header, face);

            m_typeField.SetValue(header, TypeFieldOf(face, descriptor));
            m_dataField.SetValue(header, DataFieldOf(dataBox, m_toWord, m_toDataField));
        }
        else
        {
            m_typeField.SetValue(header, TypeFieldOf(face, null));
            m_dataField.SetValue(header, DataFieldOf(null, m_toWord, m_toDataField));
        }

        return header;
    }

    /// <summary>Stores the interface that the boxed <paramref name="header"/> names to <paramref name="variable"/>, of type <paramref name="face"/>, or refuses by name.</summary>
    internal void Store(IGoReflectBox variable, Type face, object header)
    {
        if (Commit(variable, face, TypeWordOf(TypeField(header)), DataWordOf(DataField(header))) is { } reason)
            throw Refusal(face, reason);
    }

    internal PanicException Refusal(Type face, string reason) =>
        new($"interface header not committed: a {m_header.Name} stored over a {GoReflect.GoTypeName(face)} names no interface value, because {reason}");

    private const string NoDescriptor = "its Type word is not a type descriptor this runtime minted";

    // The type word of a header's first field: the field itself, or the type word of the itab it points at, null for a nil one.
    internal object? TypeWordOf(object? field)
    {
        if (m_typePointer is not null)
            return m_toWord(field is IGoReflectBox { IsNilPointer: false } ? DescriptorIn(field) : null);

        // A number that names no descriptor stays a number, which Commit refuses.
        if (m_typeIsNumber)
            return InterfaceHeaders.DescriptorNamed(((uintptr)field!).Value) is { } named ? m_toWord(named) : new StandardBox<uintptr>((uintptr)field);

        if (m_itab is null)
            return field;

        return field is IGoReflectBox { IsNilPointer: false } itab ? m_itabFields![1].GetValue(itab.ReadBoxSlot()) : null;
    }

    // The first field for a type word minted here: the word, or the pointer to the itab that holds it.
    private object? TypeFieldOf(Type face, object? descriptor)
    {
        if (m_typePointer is not null)
        {
            return descriptor is null ? null : m_typePointers!.GetOrAdd(descriptor, descriptor =>
                ((GoTypeOps.IStorageViews)GoTypeOps.Of(PointeeOf(m_typePointer)!)).CarriedView(descriptor));
        }

        object? word = m_toWord(descriptor);

        if (m_typeIsNumber)
            return word is ж<uintptr> { IsNull: false } number ? number.Value : default(uintptr);

        if (m_itab is null)
            return word;

        return descriptor is null ? null : m_itabs!.GetOrAdd((face, descriptor), (_, typeWord) =>
        {
            object itab = GoReflect.DefaultValueOf(m_itab)!;
            m_itabFields![0].SetValue(itab, m_toWord(null));
            m_itabFields[1].SetValue(itab, typeWord);
            return GoReflect.NewPointerBox(m_itab, itab);
        }, word);
    }

    // Writes the value the two words name to the interface variable, or answers why they name none.
    internal static string? Commit(IGoReflectBox source, Type face, object? typeWord, object? dataWord)
    {
        object? descriptor = (typeWord as IUnsafePointer)?.RetainedSource is { } carriedType ? DescriptorIn(carriedType) : null;

        if (descriptor is null)
        {
            if (IsNilWord(typeWord))
            {
                source.WriteBoxSlot(null);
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

        if (value is not null && face != typeof(object) && !builtin.TryTypeAssert(value, face, out committed))
            return $"the value's type {dynamic.Name} does not implement {GoReflect.GoTypeName(face)}";

        source.WriteBoxSlot(committed);
        return null;
    }
}
