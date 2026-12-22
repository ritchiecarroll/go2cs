//******************************************************************************************************
//  ChanCargo.cs - Gbtc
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
//******************************************************************************************************

namespace go;

/// <summary>
/// The unified channel-VALUE cargo (descriptor cargo, increment D): the per-level direction CHAIN and
/// the element ARRAY DIMS of the Go channel type a value was born with — the two facts the managed
/// <c>channel&lt;T&gt;</c> cannot hold, since <c>chan&lt;- [3]int</c>, <c>chan (&lt;-chan int)</c> and
/// <c>chan int</c> all emit over one generic instantiation.
/// </summary>
/// <remarks>
/// ONE reference where a one-byte <see cref="GoChanDir"/> used to sit, so both cargos ride a single
/// field change and the struct's padding is what pays for it — measured, not argued, by the
/// GolibTests cost row. Immutable, and <c>null</c> is the unstamped channel: every pre-D constructor
/// maps <see cref="GoChanDir.Unstamped"/> and <see cref="GoChanDir.Both"/> to it, which keeps the
/// bidirectional channel's canonical spelling exactly what it was.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class ChanCargo
{
    /// <summary>The direction chain, outermost first; never empty on a live instance.</summary>
    public readonly GoChanDir[]? DirChain;

    /// <summary>The element's array dims, outermost first, when the element is a fixed-size array.</summary>
    public readonly nint[]? ElemDims;

    /// <summary>
    /// The key's array dims of the first map the element chain reaches (<c>chan map[[7]int]bool</c>), outermost first:
    /// the slot a map-typed descriptor's Key() reads, handed down through the channel's element.
    /// </summary>
    public readonly nint[]? KeyDims;

    private ChanCargo(GoChanDir[]? dirChain, nint[]? elemDims, nint[]? keyDims = null)
    {
        DirChain = dirChain;
        ElemDims = elemDims;
        KeyDims = keyDims;
    }

    // The two scalar directions every pre-D stamp site produces, interned so a directional nil
    // channel allocates nothing per instance.
    private static readonly ChanCargo s_send = new([GoChanDir.Send], null);
    private static readonly ChanCargo s_recv = new([GoChanDir.Recv], null);

    /// <summary>The cargo for a scalar direction, or <c>null</c> for the unstamped/bidirectional case.</summary>
    public static ChanCargo? Of(GoChanDir direction) => direction switch
    {
        GoChanDir.Send => s_send,
        GoChanDir.Recv => s_recv,
        _ => null
    };

    /// <summary>The cargo for a full chain and dims, or <c>null</c> when both are absent.</summary>
    public static ChanCargo? Of(GoChanDir[]? dirChain, nint[]? elemDims) => Of(dirChain, elemDims, null);

    /// <summary>The cargo for a full chain, element dims and element-chain map-key dims, or <c>null</c> when all are absent.</summary>
    public static ChanCargo? Of(GoChanDir[]? dirChain, nint[]? elemDims, nint[]? keyDims)
    {
        if (dirChain is { Length: 0 })
            dirChain = null;

        if (keyDims is { Length: 0 })
            keyDims = null;

        return dirChain is null && elemDims is null && keyDims is null ? null : new ChanCargo(dirChain, elemDims, keyDims);
    }

    /// <summary>
    /// <paramref name="cargo"/> with its outermost direction replaced: the element's own directions, the element dims and
    /// the key dims stay, since a narrowing changes the channel's direction and not its element type.
    /// </summary>
    internal static ChanCargo? WithHead(ChanCargo? cargo, GoChanDir direction)
    {
        if (cargo is null || cargo is { DirChain.Length: <= 1, ElemDims: null, KeyDims: null })
            return Of(direction);

        GoChanDir[] chain = cargo.DirChain is { Length: > 0 } ? (GoChanDir[])cargo.DirChain.Clone() : new GoChanDir[1];
        chain[0] = direction;

        return Of(chain, cargo.ElemDims, cargo.KeyDims);
    }

    /// <summary>This channel's OWN direction: the chain's head, or unstamped.</summary>
    public GoChanDir Head => DirChain is { Length: > 0 } ? DirChain[0] : GoChanDir.Unstamped;

    /// <summary>
    /// The Go direction at <paramref name="index"/> of a direction chain, outermost first. An unstamped or absent entry is
    /// the bidirectional channel, which is what an unstamped value is by construction.
    /// </summary>
    public static GoChanDir DirectionAt(GoChanDir[]? chain, int index) =>
        chain is not null && index < chain.Length && chain[index] != GoChanDir.Unstamped ? chain[index] : GoChanDir.Both;

    /// <summary>
    /// Whether a value carrying <paramref name="cargo"/> has the Go channel direction <paramref name="want"/>, read off its
    /// head alone: the target's element is not a channel, so the value's chain is no longer than one. The bidirectional
    /// test on an unstamped value is a single null check, the path every <c>ctx.Done().(chan struct{})</c> takes.
    /// </summary>
    public static bool HasHead(ChanCargo? cargo, GoChanDir want)
    {
        if (cargo is null)
            return want is GoChanDir.Both or GoChanDir.Unstamped;

        return DirectionAt(cargo.DirChain, 0) == (want == GoChanDir.Unstamped ? GoChanDir.Both : want);
    }

    /// <summary>
    /// Whether two direction chains name the same Go channel type's directions, outermost first: <c>chan (&lt;-chan int)</c>
    /// and <c>chan chan int</c> share one managed type and differ only here. Unstamped and absent entries are bidirectional.
    /// </summary>
    public static bool SameDirections(GoChanDir[]? left, GoChanDir[]? right) =>
        ReferenceEquals(left, right) || SameDirections(left, right.AsSpan());

    /// <summary><see cref="SameDirections(GoChanDir[], GoChanDir[])"/> against a chain on the caller's stack.</summary>
    internal static bool SameDirections(GoChanDir[]? left, ReadOnlySpan<GoChanDir> right)
    {
        int length = Math.Max(left?.Length ?? 0, right.Length);

        for (int i = 0; i < length; i++)
        {
            GoChanDir want = i < right.Length && right[i] != GoChanDir.Unstamped ? right[i] : GoChanDir.Both;

            if (DirectionAt(left, i) != want)
                return false;
        }

        return true;
    }
}
