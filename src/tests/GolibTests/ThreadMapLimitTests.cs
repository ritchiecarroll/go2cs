// ThreadMapLimitTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

// A goroutine has its own thread, a thread takes memory mappings, and Linux caps a process's mappings at
// vm.max_map_count: about 16,000 goroutines at the default (go2cs issue 165). At the cap the .NET runtime aborted
// with its own text ("Failed to create RW mapping for RX memory", "Out of memory"). golib now ends the program
// first, with Go's report for a thread it cannot create.
//
// The report ends the process, so it is asked in a CHILD (see BackstopCrashOutputTests): the child lowers the cap
// to what it already maps plus a little, then starts goroutines that stay blocked. The real cap was tried by hand:
// 256 goroutines starting 40,000 others between them ended with the report in 10 runs of 10.
[TestClass]
public class ThreadMapLimitTests
{
    private const string SpareVariable = "GO2CS_TEST_MAP_LIMIT_SPARE";
    private const string StdErrFileVariable = "GO2CS_TEST_MAP_LIMIT_STDERR_FILE";
    private const int Goroutines = 500;
    private const string AllStarted = "all goroutines started";

    // The CHILD. Run on its own, it does nothing.
    [TestMethod]
    public void ChildStartsBlockedGoroutinesUnderALoweredCap()
    {
        if (!int.TryParse(Environment.GetEnvironmentVariable(SpareVariable), out int spare))
            return;

        string path = Environment.GetEnvironmentVariable(StdErrFileVariable)!;
        Console.SetError(new StreamWriter(path) { AutoFlush = true });

        Assert.AreNotEqual(-1, ThreadMapLimit.SetLimitForTest(spare), "/proc/self/maps could not be read");

        ManualResetEventSlim release = new(false);
        CountdownEvent running = new(Goroutines);

        for (int i = 0; i < Goroutines; i++)
        {
            builtin.goǃ(() =>
            {
                running.Signal();
                release.Wait();
            });
        }

        Assert.IsTrue(running.Wait(TimeSpan.FromSeconds(60)), "the goroutines did not all start");
        Console.Error.Write(AllStarted);
        release.Set();
    }

    // 1,000 mappings to spare are about 220 threads' worth: the program ends before the 500th goroutine, and not
    // long before the cap.
    [TestMethod]
    public void ACapReachedEndsTheProgramWithGosReport()
    {
        string report = RunChild(1000);
        string[] lines = report.Split('\n');

        Assert.IsTrue(lines[0].StartsWith("runtime: failed to create new OS thread (have ", StringComparison.Ordinal), report);
        Assert.IsTrue(lines[1].Contains("vm.max_map_count") && lines[1].Contains("GO2CS_MN=1"), report);
        Assert.AreEqual("fatal error: newosproc", lines[2], report);

        int have = int.Parse(lines[0].Split(' ')[^2]);
        Assert.IsTrue(have is > 100 and < Goroutines, $"ended with {have} goroutine threads:\n{report}");
    }

    // The control: with room for every goroutine nothing is said and they all start.
    [TestMethod]
    public void ACapNotReachedSaysNothing() =>
        Assert.AreEqual(AllStarted, RunChild(100_000));

    private static string RunChild(int spare)
    {
        if (!OperatingSystem.IsLinux())
            Assert.Inconclusive("the cap on memory mappings is Linux's; golib checks nothing elsewhere");

        string stderrPath = Path.Combine(Path.GetTempPath(), $"go2cs-map-limit-{Guid.NewGuid():N}.stderr");
        string filter = $"FullyQualifiedName={typeof(ThreadMapLimitTests).FullName}.{nameof(ChildStartsBlockedGoroutinesUnderALoweredCap)}";

        ProcessStartInfo start = new("dotnet", ["test", typeof(ThreadMapLimitTests).Assembly.Location, "--filter", filter])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment[SpareVariable] = spare.ToString();
        start.Environment[StdErrFileVariable] = stderrPath;

        try
        {
            using Process process = Process.Start(start)!;
            Task<string> stdout = process.StandardOutput.ReadToEndAsync();
            Task<string> stderr = process.StandardError.ReadToEndAsync();

            if (!process.WaitForExit(180_000))
            {
                process.Kill(entireProcessTree: true);
                Assert.Fail("the child did not finish in 180 s");
            }

            string reported = File.Exists(stderrPath) ? File.ReadAllText(stderrPath) : "";
            Assert.AreNotEqual("", reported, $"the child said nothing:\n{stdout.Result}{stderr.Result}");

            return reported;
        }
        finally
        {
            File.Delete(stderrPath);
        }
    }
}
