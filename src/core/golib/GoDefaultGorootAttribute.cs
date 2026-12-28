// GoDefaultGorootAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;

namespace go;

/// <summary>
/// The Go installation a program was converted with: the converter's reproduction of the
/// <c>-X=runtime.defaultGOROOT=...</c> that <c>cmd/go</c> hands the linker for a build without
/// <c>-trimpath</c>, and that <c>runtime.GOROOT()</c> answers when the environment sets no <c>GOROOT</c>.
/// </summary>
/// <remarks>
/// Applied to the ENTRY assembly, and only when the program was converted with <c>-trimpath=false</c>: by
/// default a conversion records no directory of the machine it ran on, as <c>go build -trimpath</c> does. An
/// attribute rather than an environment variable because, like Go's link-time value, it belongs to the
/// binary and not to the processes the binary starts.
/// </remarks>
[AttributeUsage(AttributeTargets.Assembly)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoDefaultGorootAttribute(string value) : Attribute
{
    /// <summary>The installation's directory, spelled as <c>go env GOROOT</c> prints it.</summary>
    public string Value { get; } = value;

    /// <summary>
    /// The entry assembly's recorded root, or "" when it declares none (or there is no entry assembly).
    /// </summary>
    public static string EntryValue => Assembly.GetEntryAssembly()?.GetCustomAttribute<GoDefaultGorootAttribute>()?.Value ?? "";
}
