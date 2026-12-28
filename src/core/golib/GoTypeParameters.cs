// GoTypeParameters.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go.golib;

// Placeholders for a generic type's own type parameters in a metadata record. A typeof argument can name a definition
// (`typeof(cache<>)`) but not a type over one of its parameters, so the record of a constraint proxy whose element is
// generic spells them by position: `GoImplement(typeof(cache<>), typeof(store<@string, go.golib.GoTypeParameter0>), Closed =
// true, ConstraintProxy = true)` says that `*cache[V]` implements `store[string, V]`. go2cs-gen replaces each
// placeholder with the element's parameter at that position. No value of these types exists.

/// <summary>Stands for a record's first element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter0;

/// <summary>Stands for a record's second element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter1;

/// <summary>Stands for a record's third element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter2;

/// <summary>Stands for a record's fourth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter3;

/// <summary>Stands for a record's fifth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter4;

/// <summary>Stands for a record's sixth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter5;

/// <summary>Stands for a record's seventh element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter6;

/// <summary>Stands for a record's eighth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter7;

/// <summary>Stands for a record's ninth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter8;

/// <summary>Stands for a record's tenth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter9;

/// <summary>Stands for a record's eleventh element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter10;

/// <summary>Stands for a record's twelfth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter11;

/// <summary>Stands for a record's thirteenth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter12;

/// <summary>Stands for a record's fourteenth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter13;

/// <summary>Stands for a record's fifteenth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter14;

/// <summary>Stands for a record's sixteenth element type parameter.</summary>
[EditorBrowsable(EditorBrowsableState.Never)] public readonly struct GoTypeParameter15;
