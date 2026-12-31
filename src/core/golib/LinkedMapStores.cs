// LinkedMapStores.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Threading;

namespace go.golib;

/// <summary>A map's store as the store of another map type sees it: a key and a value are given by their bytes.</summary>
internal interface ILinkedMapStore
{
    LinkedMapStores? Links { get; set; }

    /// <summary>Stores every entry in <paramref name="other"/>.</summary>
    void CopyTo(ILinkedMapStore other);

    void Store(ref byte key, ref byte value);

    void Delete(ref byte key);

    void Empty();
}

/// <summary>
/// The stores of one Go map that a program reads as two map types: <c>*(*map[core.Name]Q)(unsafe.Pointer(&amp;m))</c>
/// for a <c>map[v1.Name]Q</c>.
/// </summary>
/// <remarks>
/// <para>
/// Go has one table there, since the two types have one layout. A <see cref="System.Collections.Generic.Dictionary{TKey, TValue}"/> has its key and
/// value types in every array it makes, so one cannot serve both. Each type gets a store of its own, made from the first when
/// it is first asked for, and every change to one is made in the others (<c>map.storeLinked</c> and its neighbours).
/// </para>
/// <para>
/// The slot that holds the map is not converted. It is aliased, as every other reinterpreted storage is
/// (<c>ReinterpretAliasing</c>), so a <c>map&lt;K2, V2&gt;</c> may hold the store of a <c>map&lt;K1, V1&gt;</c>, and asks here for its
/// own. That is what makes a struct with a map in it, a slice of such structs and a store through the pointer work.
/// </para>
/// </remarks>
internal sealed class LinkedMapStores
{
    /// <summary>
    /// Whether any map may be read as another type so far. Set when a pair of types is first found to share storage, before a
    /// pointer of the second one exists. Every operation of a map asks it, and most programs never set it.
    /// </summary>
    internal static bool InUse;

    private readonly Lock m_lock = new();
    private ILinkedMapStore[] m_stores;

    private LinkedMapStores(ILinkedMapStore first) => m_stores = [first];

    /// <summary>The store of the type <paramref name="type"/> for the map that <paramref name="store"/> belongs to.</summary>
    /// <remarks>
    /// Reading a map takes no lock in Go, and two goroutines may read it as the second type at once, so the first use is made
    /// under one. A write beside it is a data race in Go as well.
    /// </remarks>
    internal static ILinkedMapStore Of(ILinkedMapStore store, Type type, Func<ILinkedMapStore> make)
    {
        LinkedMapStores? links = store.Links;

        if (links is null)
        {
            lock (store)
                links = store.Links ??= new LinkedMapStores(store);
        }

        return links.Find(type) ?? links.Add(store, type, make);
    }

    private ILinkedMapStore? Find(Type type)
    {
        foreach (ILinkedMapStore store in Volatile.Read(ref m_stores))
        {
            if (store.GetType() == type)
                return store;
        }

        return null;
    }

    private ILinkedMapStore Add(ILinkedMapStore from, Type type, Func<ILinkedMapStore> make)
    {
        lock (m_lock)
        {
            if (Find(type) is { } found)
                return found;

            ILinkedMapStore added = make();
            from.CopyTo(added);
            added.Links = this;
            Volatile.Write(ref m_stores, [.. m_stores, added]);
            return added;
        }
    }

    internal void Store(ILinkedMapStore changed, ref byte key, ref byte value)
    {
        foreach (ILinkedMapStore store in m_stores)
        {
            if (!ReferenceEquals(store, changed))
                store.Store(ref key, ref value);
        }
    }

    internal void Delete(ILinkedMapStore changed, ref byte key)
    {
        foreach (ILinkedMapStore store in m_stores)
        {
            if (!ReferenceEquals(store, changed))
                store.Delete(ref key);
        }
    }

    internal void Empty(ILinkedMapStore changed)
    {
        foreach (ILinkedMapStore store in m_stores)
        {
            if (!ReferenceEquals(store, changed))
                store.Empty();
        }
    }
}
