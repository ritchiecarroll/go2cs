// LinuxSignalThreadTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using runtime = go.runtime_package;

namespace GolibTests;

/// <summary>
/// .NET's handler writes each signal into a pipe that one thread of .NET's empties, and waits while the pipe is full. When
/// that thread was the one the next signal interrupted, it waited for room that only it makes, and a program under a flood of
/// signals stopped for ever (issue 241). The runtime's start has the thread created with the signals blocked. A flood of
/// SIGTERM that shows the hang takes half a minute when all is right, so this reads the thread's mask instead.
/// </summary>
[TestClass]
public class LinuxSignalThreadTests
{
    [TestMethod]
    public void NoSignalInterruptsTheThreadThatEmptiesDotNetsSignalPipe()
    {
        if (!OperatingSystem.IsLinux())
            Assert.Inconclusive("reads /proc");

        RuntimeHelpers.RunModuleConstructor(typeof(runtime).Module.ModuleHandle);

        string? thread = Directory.GetDirectories("/proc/self/task")
            .FirstOrDefault(task => File.ReadAllText(Path.Combine(task, "comm")).Trim() == ".NET SigHandler");
        Assert.IsNotNull(thread, "no thread of the name \".NET SigHandler\": the runtime's start registers every signal, so .NET has one");

        string line = File.ReadLines(Path.Combine(thread, "status")).First(text => text.StartsWith("SigBlk:", StringComparison.Ordinal));
        ulong blocked = ulong.Parse(line["SigBlk:".Length..].Trim(), NumberStyles.HexNumber, CultureInfo.InvariantCulture);
        bool Blocks(int signal) => (blocked >> (signal - 1) & 1) != 0;

        foreach (int signal in new[] { 1, 2, 3, 10, 12, 15, 17, 28, 35, 64 })
            Assert.IsTrue(Blocks(signal), $"signal {signal} can interrupt the thread (SigBlk {blocked:x16})");

        foreach (int signal in new[] { 4, 5, 7, 8, 11, 34 })
            Assert.IsFalse(Blocks(signal), $"signal {signal} is a fault's or the CLR's own and has to reach the thread (SigBlk {blocked:x16})");
    }
}
