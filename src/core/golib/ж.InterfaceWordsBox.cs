// ж.InterfaceWordsBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Reflection;
using System.Diagnostics.CodeAnalysis;

namespace go.golib;

// ---------------------------------------------------------------------------------------------
// AN INTERFACE VARIABLE READ AS [2]unsafe.Pointer — C45-INTERIOR-REACH, wall W6, owner yes 2026-12-10
// (train 34: "Yes on go-toml and other fixes in train 34").
//
// THE SITE. go-toml/v2's internal/danger.MakeTypeID keys its decoder caches with the Data word of a
// reflect.Type variable: `TypeID((*[2]unsafe.Pointer)(unsafe.Pointer(&t))[1])` (segmentio/encoding's
// idiom). The converter emits `@unsafe.Pointer.To<array<@unsafe.Pointer>>(FromPinnedBox(Ꮡt)).Value[1]`.
// An interface here is one object reference, so `&t` is an ORDER TOKEN (the box holds a reference) and
// the conversion fell to the arm-2a carrier, whose first dereference refuses ("*array`1 over 0x8000…").
// go-toml's Unmarshal into a struct reaches it on every call (unmarshaler.go, the field-path cache).
//
// THE VIEW. Where the number is an interface box's own token at offset 0 and the target is an array of
// unsafe.Pointer, the conversion answers this box: Go's two words, MATERIALIZED from the live interface
// on every read by the rule InterfaceHeaderBox uses for the struct form `(*eface)(unsafe.Pointer(&i))`
// (InterfaceHeaders.WordSourcesOf, one definition): word 0 the canonical type descriptor, word 1 the
// Data word, which for a Go pointer is the pointer itself. reflect.Type holds the canonical *rtype, so
// one type has one word 1 and MakeTypeID is a stable map key, as in Go. The array always has length 2:
// an interface is two words, and the converted type carries no length to read.
//
// LIMITS. READ ONLY. A write through the view (`(*[2]unsafe.Pointer)(p)[1] = q`, or a whole store) lands
// on the materialized copy, and the next access refuses by name (the header family's L1), as a field
// store through InterfaceHeaderBox does. So a write is lost, and it is refused only if the view is read
// again: a program that writes through the view and then reads the interface directly sees the old value
// with no refusal (P3, C45 review). A longer array, `(*[4]unsafe.Pointer)(unsafe.Pointer(&i))[2]`, gets the
// two words and an index panic where Go reads the next word of memory: louder than Go, never a wrong word.
// A Data word of a non-pointer dynamic type is a fresh box per
// read, so it has no stable identity (InterfaceHeaderBox's remarks). Only an array of the unsafe.Pointer
// class is admitted: [2]uintptr would need the words' numbers, which a reference-bearing Data has not.
// ---------------------------------------------------------------------------------------------

/// <summary>
/// An interface variable seen as <c>[2]unsafe.Pointer</c>, Go's (Type, Data) words, materialized on every read.
/// Read only: a write through it is refused by name on the next access.
/// </summary>
internal sealed class InterfaceWordsBox<TDst> : ж<TDst>
{
    private static readonly MethodInfo? s_fromBox;

    /// <summary>Whether <typeparamref name="TDst"/> is an array of the unsafe.Pointer class.</summary>
    internal static readonly bool Applies;

    [DynamicDependency("FromBoxObject", "go.unsafe_package.Pointer", "go.unsafe")]
    [UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "The word type is unsafe.Pointer, whose FromBoxObject the DynamicDependency on this constructor keeps.")]
    static InterfaceWordsBox()
    {
        Type target = typeof(TDst);

        if (!target.IsGenericType || target.GetGenericTypeDefinition() != typeof(array<>))
            return;

        Type word = target.GetGenericArguments()[0];

        if (!word.IsClass || !typeof(IUnsafePointer).IsAssignableFrom(word))
            return;

        MethodInfo? fromBox = word.GetMethod("FromBoxObject", BindingFlags.Public | BindingFlags.Static, [typeof(object)]);

        if (fromBox is null || !word.IsAssignableFrom(fromBox.ReturnType))
            return;

        s_fromBox = fromBox;
        Applies = true;
    }

    /// <summary>
    /// The view over <paramref name="source"/> when it is a box whose pointee is <c>any</c> or an interface type;
    /// otherwise null, and the caller keeps its own answer.
    /// </summary>
    internal static ж<TDst>? Mint(object source)
    {
        if (!Applies || source is not IGoReflectBox box || PointeeOf(source.GetType()) is not { } pointee ||
            pointee != typeof(object) && !pointee.IsInterface)
        {
            return null;
        }

        return new InterfaceWordsBox<TDst>(box, source);
    }

    private readonly IGoReflectBox m_source;
    private readonly object m_sourceObject;
    private TDst m_value = default!;
    private object?[]? m_handedOut;

    private InterfaceWordsBox(IGoReflectBox source, object sourceObject)
    {
        m_source = source;
        m_sourceObject = sourceObject;
        AllocationCounter.Count();
    }

    public override ref TDst Value
    {
        get
        {
            Materialize();
            return ref m_value;
        }
    }

    public override ref TDst ValueSlot => ref Value;

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the words are materialized on demand, as the header boxes' values are.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The words are the interface variable seen through another type, so they order and compare as its box.</summary>
    public override nuint PointerOrderToken => ManagedPointerTokens.CurrentToken(m_sourceObject);

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(m_sourceObject);

    public override bool Equals(ж<TDst>? other) => other is InterfaceWordsBox<TDst> words && ReferenceEquals(words.m_sourceObject, m_sourceObject);

    public override int GetHashCode() => m_sourceObject.GetHashCode();

    /// <summary>A whole store through the view cannot reach the interface: refused by name.</summary>
    public override void OnHeaderStore() => throw Refusal();

    private void Materialize()
    {
        if (m_handedOut is not null && !StillAsHandedOut())
            throw Refusal();

        // ReadBoxSlot reads the slot: an interface variable holding nil is a real slot, which Value refuses.
        object? value = m_source.ReadBoxSlot();
        object? typeWord = null, dataWord = null;

        if (value is not null)
        {
            (object descriptor, object? data) = InterfaceHeaders.WordSourcesOf(value, typeof(TDst), value.GetType());
            typeWord = descriptor;
            dataWord = data;
        }

        object?[] words = [s_fromBox!.Invoke(null, [typeWord]), s_fromBox.Invoke(null, [dataWord])];
        object array = GoReflect.MakeSizedArray(typeof(TDst), [2], 0);
        Array storage = ((IArray)array).Source!;

        storage.SetValue(words[0], 0);
        storage.SetValue(words[1], 1);

        m_value = (TDst)array;
        m_handedOut = words;
    }

    // The words the last read handed out, still in place: a write through the view replaces one of them, or the array.
    private bool StillAsHandedOut()
    {
        if (((IArray)m_value!).Source is not { Length: 2 } storage)
            return false;

        return ReferenceEquals(storage.GetValue(0), m_handedOut![0]) && ReferenceEquals(storage.GetValue(1), m_handedOut[1]);
    }

    // The E of a ж<E> box type.
    private static Type? PointeeOf(Type box)
    {
        for (Type? type = box; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0];
        }

        return null;
    }

    private PanicException Refusal()
    {
        m_handedOut = null;

        return new PanicException($"interface words written through a reinterpretation: a {GoReflect.GoTypeName(typeof(TDst))} read over an interface variable is a copy of its two words, so the write was never committed to the interface (go2cs; the view is read only)");
    }
}
