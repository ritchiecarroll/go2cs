// GoFatalException.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

/// <summary>
/// Go's fatal error in a Debug golib, thrown where it is found so a debugger stops there
/// (<see cref="FatalReport.Deadlock"/>). It is no Go panic: no <c>recover()</c> sees it, and golib's
/// backstop writes Go's report for it and exits with status 2.
/// </summary>
/// <param name="text">The text after <c>fatal error: </c>.</param>
internal sealed class GoFatalException(string text) : InvalidOperationException($"fatal error: {text}")
{
    /// <summary>Gets the text after <c>fatal error: </c>.</summary>
    public string Text { get; } = text;
}
