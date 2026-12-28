// SharedGoType.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.ComponentModel;

namespace go.golib;

/// <summary>What the type of a <c>reflect.Type</c> says, where its C# type is that of several Go types.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class SharedGoType
{
    private readonly Type m_type, m_stored;
    private readonly string m_lengths;
    private readonly GoChanDir[]? m_chain, m_ins, m_outs;
    private readonly SharedTypeSource m_source;

    /// <param name="type">The managed type of the descriptor, with descriptor carriers in it.</param>
    /// <param name="lengths">The rest of what the descriptor says: array lengths.</param>
    /// <param name="chain">The directions of a channel type.</param>
    /// <param name="ins">The directions of a func type's parameters.</param>
    /// <param name="outs">The directions of a func type's results.</param>
    /// <param name="source">Where the type was read.</param>
    public SharedGoType(Type type, string lengths, GoChanDir[]? chain, GoChanDir[]? ins, GoChanDir[]? outs, SharedTypeSource source)
    {
        (m_type, m_stored, m_lengths, m_chain, m_ins, m_outs, m_source) = (type, GoReflect.StoredTypeOf(type), lengths, chain, ins, outs, source);
        m_family = s_families.GetOrAdd((m_stored, lengths), static _ => new Family());
        Hash = System.HashCode.Combine(m_stored, m_lengths);
    }

    /// <summary>One hash for all the types that can be equal.</summary>
    public int Hash { get; }

    /// <summary>Whether the two are one Go type for all that they say. See above: this is not transitive.</summary>
    public bool MayBe(SharedGoType other) =>
        m_source == SharedTypeSource.Exact || other.m_source == SharedTypeSource.Exact ? says(other) : m_lengths == other.m_lengths && GoReflect.TypesMeet(m_type, other.m_type) && meet(m_ins, other.m_ins) && meet(m_outs, other.m_outs) &&
        (m_source == SharedTypeSource.Container && other.m_source == SharedTypeSource.Container ? meet(m_chain, other.m_chain) : m_chain.AsSpan().SequenceEqual(other.m_chain));

    private bool says(SharedGoType other) =>
        m_type == other.m_type && m_lengths == other.m_lengths && m_chain.AsSpan().SequenceEqual(other.m_chain) && m_ins.AsSpan().SequenceEqual(other.m_ins) && m_outs.AsSpan().SequenceEqual(other.m_outs);

    // One direction meets the same one, and one that is not stated.
    private static bool meet(GoChanDir[]? some, GoChanDir[]? others)
    {
        for (int i = 0; i < Math.Min(some?.Length ?? 0, others?.Length ?? 0); i++)
        {
            if (some![i] is GoChanDir.Recv or GoChanDir.Send && others![i] is GoChanDir.Recv or GoChanDir.Send && some[i] != others[i])
                return false;
        }

        return true;
    }

    // The types of one C# type that the program made so far: the plain one first, and the others in the order in which it made them.
    private sealed class Family
    {
        internal (SharedGoType type, object key)[] Members = [];
    }

    private static readonly ConcurrentDictionary<(Type, string), Family> s_families = new();

    private readonly Family m_family;

    /// <summary>Records <paramref name="key"/>, the one interface value that a type is a map's key as.</summary>
    public void Enter(object key)
    {
        GoReflect.EnterTypePointer(key);

        lock (m_family)
        {
            // Read without the lock, so the array never changes.
            m_family.Members = m_type == m_stored && m_ins is null && m_outs is null ? [(this, key), .. m_family.Members] : [.. m_family.Members, (this, key)];
        }
    }

    /// <summary>
    /// The next key that a lookup asks for after the exact one, or null: <paramref name="position"/> starts at 0.
    /// </summary>
    internal object? NextRelative(ref int position)
    {
        (SharedGoType type, object key)[] members = m_family.Members;

        while (position < members.Length)
        {
            (SharedGoType type, object key) = members[position++];

            if (!ReferenceEquals(type, this) && MayBe(type))
                return key;
        }

        return null;
    }
}

/// <summary>Where a <c>reflect.Type</c> was read, as far as it decides what the type can lack.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public enum SharedTypeSource
{
    /// <summary>From a value or a type argument.</summary>
    Program,

    /// <summary>Out of the type of a slice, an array or a map: a channel's direction can be missing.</summary>
    Container,

    /// <summary>A descriptor that says of itself that nothing is missing.</summary>
    Exact
}

/// <summary>An interface value that holds a pointer to a type descriptor, <c>reflect.Type</c>'s adapter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public interface ISharedGoType
{
    /// <summary>What the type says, or null where its C# type is that of one Go type.</summary>
    SharedGoType? Shared { get; }

    /// <summary>The type as Go writes it, its <c>String()</c>.</summary>
    @string TypeName { get; }
}
