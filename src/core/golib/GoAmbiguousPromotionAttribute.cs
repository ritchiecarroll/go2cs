// GoAmbiguousPromotionAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go;

/// <summary>
/// Says that two embedded fields of a struct both hold a method of the named name at the struct's shallowest depth for it,
/// so Go promotes the name to the struct from neither.
/// </summary>
/// <remarks>
/// go2cs-gen writes it on the struct. The struct then has no method of the name, and the tie still hides a deeper one where
/// another struct embeds this one: with <c>type Tie struct { A; b }</c> and <c>Decode</c> on both A and b, neither
/// <c>struct { lib.Tie; W }</c> nor its pointer has the <c>Decode</c> that W has one level down. Another package's build does
/// not see a method of an unexported embed, so it reads the tie here.
/// </remarks>
/// <param name="name">The method's name.</param>
/// <param name="depth">How many embedded fields below the struct the tied methods are.</param>
[AttributeUsage(AttributeTargets.Struct, AllowMultiple = true, Inherited = false)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoAmbiguousPromotionAttribute(string name, int depth) : Attribute
{
    /// <summary>The method's name.</summary>
    public string Name { get; } = name;

    /// <summary>How many embedded fields below the struct the tied methods are.</summary>
    public int Depth { get; } = depth;
}
