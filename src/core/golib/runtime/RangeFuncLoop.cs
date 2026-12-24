// RangeFuncLoop.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;

namespace go.golib;

/// <summary>
/// One range-over-func loop that is converted as a <c>foreach</c>, and why it ends: what lets the iterator tell a panic
/// in the loop's body from a <c>break</c>.
/// </summary>
/// <remarks>
/// <para>
/// A C# <c>foreach</c> disposes its enumerator in the same way whether its body leaves the loop or throws, and a
/// disposal is not told which. Go is: a panic in the body goes through the iterator's call of <c>yield</c>, and a
/// <c>break</c> makes that call answer false. The converter puts the loop in a <c>try</c> whose exception filter names
/// this object:
/// </para>
/// <code>
/// var loopᴛ1 = new golib.RangeFuncLoop();
/// try { foreach (var v in range(seq, loopᴛ1)) {
///     body
/// } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
/// </code>
/// <para>
/// .NET runs the filter before any <c>finally</c> on the way, and the disposal is one, so the enumerator reads here
/// what it is disposed for. The <c>catch</c> raises the same exception again. It is there for a panic that nothing
/// recovers: .NET then runs no <c>finally</c> at all, and Go runs the iterator's deferred functions before it reports.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class RangeFuncLoop
{
    /// <summary>
    /// The exception that is leaving the loop, or <see langword="null"/>.
    /// </summary>
    internal Exception? BodyFailure { get; private set; }

    /// <summary>
    /// The emitted exception filter: keeps the exception that is leaving the loop.
    /// </summary>
    /// <param name="ex">Exception that reached the end of the loop.</param>
    /// <returns><c>true</c>, but for a fatal error, which runs no deferred function in Go.</returns>
    public bool Unwinds(Exception ex)
    {
        BodyFailure = ex;
        return ex is not GoFatalException;
    }
}
