// GoProgramAttribute.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

/// <summary>
/// Marks the assembly that holds a converted Go program's generated entry point (go2cs-gen's MainEntryGenerator writes it
/// beside <c>Main</c>).
/// </summary>
/// <remarks>
/// golib reads it from the ENTRY assembly to know the process is a Go program, whose main goroutine is Go's main: its
/// deadlock monitor checks such a process only (golib Goroutine.Deadlock.cs), and never a C# host or a converted-test
/// host that calls converted code. An attribute rather than a mark set in <c>MainThread.Run</c>, because a package's
/// <c>init</c> runs in a module initializer, before <c>Main</c>, and Go checks a deadlock there too.
/// </remarks>
[AttributeUsage(AttributeTargets.Assembly)]
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoProgramAttribute : Attribute;
