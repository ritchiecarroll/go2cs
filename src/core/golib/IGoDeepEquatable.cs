// IGoDeepEquatable.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.ComponentModel;

namespace go;

/// <summary>
/// The answer of <c>reflect.DeepEqual</c> for a hand-written struct whose state is not in its Go fields.
/// </summary>
/// <remarks>
/// <c>reflect.DeepEqual</c> compares two structs field by field. A hand-written type that keeps its value in a managed
/// object, such as <c>sync.Map</c> or <c>reflect.Value</c>, has no Go field that differs, so two unlike values were
/// equal. Such a type implements this interface EXPLICITLY and answers as Go's walk over Go's own fields does.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public interface IGoDeepEquatable
{
    /// <summary>
    /// Whether Go's walk over the fields of this value and of <paramref name="other"/>, a value of the same type,
    /// finds them deeply equal.
    /// </summary>
    bool GoDeepEquals(object other);
}
