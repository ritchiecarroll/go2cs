// ж.InterfaceWordsBox.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;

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
// WRITES. A WHOLE store, `*hx = *hy`, a generic one and a swap commit the two words to the interface, as a header struct's do
// (InterfaceHeaderShape.Commit, 2026-12-28).
//
// LIMITS. A write of ONE word (`(*[2]unsafe.Pointer)(p)[1] = q`) lands
// on the materialized copy, and the next access refuses by name (the header family's L1), as a store
// through a field's address does through InterfaceHeaderBox. So it is lost, and it is refused only if the view is read
// again: a program that writes through the view and then reads the interface directly sees the old value
// with no refusal (P3, C45 review). A longer array, `(*[4]unsafe.Pointer)(unsafe.Pointer(&i))[2]`, gets the
// two words and an index panic where Go reads the next word of memory: louder than Go, never a wrong word.
// A Data word of a non-pointer dynamic type is a fresh box per
// read, so it has no stable identity (InterfaceHeaderBox's remarks). Only an array of the unsafe.Pointer
// class is admitted. The words as NUMBERS, `(*[2]uintptr)(unsafe.Pointer(&i))[1]` (zerolog's nil test, 2026-12-24), have
// no view: an element or a whole array read for its value asks InterfaceHeaders.TryNumberSourceOf
// (unsafe.Pointer.ElementValue and LoadArray), and every other form over [2]uintptr is refused by name, a write included.
// ---------------------------------------------------------------------------------------------

// AOT SIZE (2026-12-12, P5 claude/p5-c45-aot-size; COORD 20261212T174306Z). The number conversion named
// InterfaceWordsBox<T>.Applies and .Mint for EVERY pointee T, so Native AOT built this class, its static constructor and
// its vtable for every ж<T> a program has: i9 attributed +7.95 MB of a 20-case module's map to it (3,991 vtables). Only
// ONE instantiation can ever apply, an array of unsafe.Pointer, and golib cannot name it. So the conversion asks the
// non-generic InterfaceWordsViews below, and the unsafe package's module initializer registers that one instantiation
// (InterfaceWordsRegistration, unsafe.cs) with unsafe.Pointer's own FromInterfaceWord as the word factory: no reflection
// over the word type, and no InterfaceWordsBox<T> named from generic code.

/// <summary>
/// The number conversion's one door to <see cref="InterfaceWordsBox{TDst}"/>. It is not generic, so a conversion to a
/// pointer of any other pointee builds nothing of the box.
/// </summary>
internal static class InterfaceWordsViews
{
    private static Type? s_target;
    private static Func<object, object?>? s_mint;

    /// <summary>
    /// Called once, from the unsafe package's module initializer, with the one target type the view serves
    /// (<c>array&lt;unsafe.Pointer&gt;</c>) and its mint.
    /// </summary>
    internal static void Register(Type target, Func<object, object?> mint)
    {
        s_mint = mint;
        System.Threading.Volatile.Write(ref s_target, target);
    }

    /// <summary>
    /// The words view of <paramref name="source"/> as a pointer to <paramref name="target"/>, or null where the target is
    /// not the registered array of unsafe.Pointer or the source's pointee is not an interface type.
    /// </summary>
    internal static object? TryMint(Type target, object source)
    {
        if (!target.IsGenericType || target.GetGenericTypeDefinition() != typeof(array<>))
            return null;

        Type word = target.GetGenericArguments()[0];

        if (!word.IsClass || !typeof(IUnsafePointer).IsAssignableFrom(word))
            return null;

        // The registration is the unsafe module's initializer, which a conversion reaching here need not have run yet
        // (TypedNilOf's bridge to the same module does the same).
        if (System.Threading.Volatile.Read(ref s_target) is null)
            System.Runtime.CompilerServices.RuntimeHelpers.RunModuleConstructor(word.Module.ModuleHandle);

        return target == System.Threading.Volatile.Read(ref s_target) ? s_mint!(source) : null;
    }

    /// <summary>The interface type E of a <c>ж&lt;E&gt;</c> box type, <c>any</c> included, or null for a box of anything else.</summary>
    internal static Type? InterfacePointeeOf(Type box)
    {
        for (Type? type = box; type is not null; type = type.BaseType)
        {
            if (type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>))
                return type.GetGenericArguments()[0] is var pointee && (pointee == typeof(object) || pointee.IsInterface) ? pointee : null;
        }

        return null;
    }
}

/// <summary>
/// An interface variable seen as <c>[2]unsafe.Pointer</c>, Go's (Type, Data) words, built anew when the interface changed.
/// A store of both commits them; a store of one is refused by name on the next access.
/// </summary>
internal sealed class InterfaceWordsBox<TDst> : HeaderViewBox<TDst>
{
    // unsafe.Pointer.FromInterfaceWord, registered with the one instantiation that applies.
    private static Func<object?, object>? s_wordOf;

    /// <summary>Whether <typeparamref name="TDst"/> is the registered array of the unsafe.Pointer class.</summary>
    internal static bool Applies => s_wordOf is not null;

    /// <summary>
    /// Registers this instantiation, <c>array&lt;unsafe.Pointer&gt;</c>, with <paramref name="wordOf"/> (unsafe.Pointer's
    /// FromInterfaceWord) as the factory of each word, and makes it the target <see cref="InterfaceWordsViews"/> answers.
    /// </summary>
    internal static void Register(Func<object?, object> wordOf)
    {
        s_wordOf = wordOf;
        InterfaceWordsViews.Register(typeof(TDst), static source => Mint(source));
    }

    /// <summary>
    /// The view over <paramref name="source"/> when it is a box whose pointee is <c>any</c> or an interface type;
    /// otherwise null, and the caller keeps its own answer.
    /// </summary>
    internal static ж<TDst>? Mint(object source)
    {
        if (!Applies || source is not IGoReflectBox box || InterfaceWordsViews.InterfacePointeeOf(source.GetType()) is not { } face)
            return null;

        return new InterfaceWordsBox<TDst>(box, source, face);
    }

    private readonly IGoReflectBox m_source;
    private readonly object m_sourceObject;
    private readonly Type m_face; // the interface variable's type
    private object?[]? m_handedOut;
    private object? m_read;   // the interface's value the words were built from

    private InterfaceWordsBox(IGoReflectBox source, object sourceObject, Type face)
    {
        m_source = source;
        m_sourceObject = sourceObject;
        m_face = face;
        AllocationCounter.Count();
    }

    public override bool IsNull => false;

    public override object? PinnableStorage => null;

    /// <inheritdoc/>
    // Never an address: the words are materialized on demand, as the header boxes' values are.
    public override PointerStorage StorageKind => PointerStorage.None;

    /// <summary>The words are the interface variable seen through another type, so they order and compare as its box.</summary>
    public override nuint PointerOrderToken => ManagedPointerTokens.CurrentToken(m_sourceObject);

    /// <inheritdoc/>
    public override object ReferentObject => ((INilPointer)m_source).ReferentObject;

    internal override ulong AllocationId => ManagedPointerTokens.AllocationIdOf(m_sourceObject);

    public override bool Equals(ж<TDst>? other) => other is InterfaceWordsBox<TDst> words && ReferenceEquals(words.m_sourceObject, m_sourceObject);

    public override int GetHashCode() => m_sourceObject.GetHashCode();

    /// <summary>Commits the two words a whole store left here to the interface, or refuses them by name.</summary>
    public override void OnHeaderStore()
    {
        if (((IArray)m_value!).Source is not { Length: 2 } storage)
            throw Refusal();

        object?[] words = [storage.GetValue(0), storage.GetValue(1)];

        if (InterfaceHeaderShape.Commit(m_source, m_face, words[0], words[1]) is { } reason)
        {
            m_handedOut = null;
            Stale();

            throw new PanicException($"interface words not committed: a {GoReflect.GoTypeName(typeof(TDst))} stored over a {GoReflect.GoTypeName(m_face)} names no interface value, because {reason}");
        }

        m_read = m_source.ReadBoxSlot();
        m_handedOut = words;
        Stale();
    }

    protected override bool IsCurrent() => ReferenceEquals(m_source.ReadBoxSlot(), m_read) && StillAsHandedOut();

    protected override void Build()
    {
        if (m_handedOut is not null && !StillAsHandedOut())
            throw Refusal();

        // ReadBoxSlot reads the slot: an interface variable holding nil is a real slot, which Value refuses.
        object? value = m_read = m_source.ReadBoxSlot();
        object? typeWord = null, dataWord = null;

        if (value is not null)
        {
            (object descriptor, object? data) = InterfaceHeaders.WordSourcesOf(value, typeof(TDst), value.GetType());
            typeWord = descriptor;
            dataWord = data;
        }

        object?[] words = [s_wordOf!(typeWord), s_wordOf(dataWord)];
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
        if (m_handedOut is not { } words || ((IArray)m_value!).Source is not { Length: 2 } storage)
            return false;

        return ReferenceEquals(storage.GetValue(0), words[0]) && ReferenceEquals(storage.GetValue(1), words[1]);
    }

    private PanicException Refusal()
    {
        m_handedOut = null;
        Stale();

        return new PanicException($"interface words written through a reinterpretation: a {GoReflect.GoTypeName(typeof(TDst))} read over an interface variable is a copy of its two words, so the write of one word was never committed to the interface (go2cs; store both words, `*p = [2]unsafe.Pointer{{t, d}}`)");
    }
}
