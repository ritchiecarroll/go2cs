// GoHostFatalTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Text;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace BehavioralTests;

// GoHostFatal.cs decides which Go run a behavioral row is compared with. These tests hold both halves: the windows host
// fatal is taken to a rebuild, and nothing else is.
[TestClass]
public class GoHostFatalTests : BehavioralTestBase
{
    // What a program that dies of the fatal leaves on stderr: runtime/panic.go prints two more lines before exit 4.
    private const string FatalStdErr = GoHostFatal.Message + "\nunsafe.Slice: len out of range\npanic during panic\nstack trace unavailable\n";

    private static readonly GoHostFatal.Run s_fatal = new(4, "", FatalStdErr);
    private static readonly GoHostFatal.Run s_good = new(0, "right\n", "");

    private string m_dir = "";

    [TestInitialize]
    public void CreateDirectory() => m_dir = Directory.CreateTempSubdirectory("gohostfatal").FullName;

    [TestCleanup]
    public void DeleteDirectory() => Directory.Delete(m_dir, true);

    // Runs Reference over the given results: the program as built, then the rebuilt one. The go command is a stand-in
    // over a GOROOT whose runtime/stack.go is stackSource. Returns the run to compare, the note, and what was executed.
    private (GoHostFatal.Run Run, string? Note, List<string> Executed) Reference(GoHostFatal.Run asBuilt, GoHostFatal.Run rebuilt, bool hostIsWindows = true,
        string stackSource = "stackSystem = goos.IsWindows*4096 + goos.IsPlan9*512", int buildExit = 0)
    {
        List<string> executed = [];
        string goRoot = Path.Combine(m_dir, "goroot");
        string rebuildDir = Path.Combine(m_dir, "GoRebuilt");

        Directory.CreateDirectory(Path.Combine(goRoot, "src", "runtime"));
        File.WriteAllText(Path.Combine(goRoot, "src", "runtime", "stack.go"), stackSource);

        GoHostFatal.Run run = GoHostFatal.Reference(Path.Combine(m_dir, "Go", "p.exe"), rebuildDir, hostIsWindows,
            exe =>
            {
                bool isRebuilt = Path.GetDirectoryName(exe) == rebuildDir;
                executed.Add(isRebuilt ? "rebuilt" : "as built");
                return isRebuilt ? rebuilt : asBuilt;
            },
            arguments =>
            {
                if (arguments == "env GOROOT")
                    return new GoHostFatal.Run(0, goRoot + "\n", "");

                executed.Add("build");

                if (buildExit == 0)
                    File.WriteAllText(Path.Combine(rebuildDir, "p.exe"), "");

                return new GoHostFatal.Run(buildExit, "", buildExit == 0 ? "" : "no space\nmore");
            },
            out string? note);

        return (run, note, executed);
    }

    [TestMethod]
    public void TheFatalIsComparedWithARebuild()
    {
        (GoHostFatal.Run run, string? note, List<string> executed) = Reference(s_fatal, s_good);

        Assert.AreEqual(s_good, run);
        CollectionAssert.AreEqual(new[] { "as built", "build", "rebuilt" }, executed);
        StringAssert.Contains(note, "compared with that build");
        StringAssert.Contains(File.ReadAllText(Path.Combine(m_dir, "GoRebuilt", "stack.go.overlay")), "goos.IsWindows*32768 + goos.IsPlan9*512");
    }

    // PanicWhilePrintingPanic runs itself as a child and prints the child's exit code and first stderr line.
    [TestMethod]
    public void AChildsFatalOnStdoutIsComparedWithARebuild()
    {
        GoHostFatal.Run parent = new(0, $"bad-error: exit 2: fatal error: x\nnil-pointer-error: exit 4: {GoHostFatal.Message}\n", "");

        Assert.AreEqual(s_good, Reference(parent, s_good).Run);
    }

    [TestMethod]
    public void ARebuildThatDiesTheSameWayFails()
    {
        (GoHostFatal.Run run, string? note, List<string> executed) = Reference(s_fatal, s_fatal);

        Assert.AreEqual(s_fatal, run);
        CollectionAssert.AreEqual(new[] { "as built", "build", "rebuilt" }, executed);
        StringAssert.Contains(note, "crashed the same way");
    }

    [TestMethod]
    public void AFatalThatCannotBeRebuiltFails()
    {
        (GoHostFatal.Run run, string? note, List<string> executed) = Reference(s_fatal, s_good, buildExit: 1);

        Assert.AreEqual(s_fatal, run);
        CollectionAssert.AreEqual(new[] { "as built", "build" }, executed);
        StringAssert.Contains(note, "the rebuild exited 1: no space");

        // A runtime without the constant: nothing is built, and the note says what is missing.
        (run, note, executed) = Reference(s_fatal, s_good, stackSource: "stackSystem = 16384");

        Assert.AreEqual(s_fatal, run);
        CollectionAssert.AreEqual(new[] { "as built" }, executed);
        StringAssert.Contains(note, GoHostFatal.StackReserve);
    }

    [TestMethod]
    public void EveryOtherRunIsTheOnlyOne()
    {
        GoHostFatal.Run[] others =
        [
            s_good,
            new(4, "", ""),                                                     // exit 4 with nothing on stderr
            new(4, "", "fatal error: something else\n"),                        // exit 4 with another message
            new(4, "", "x\n" + GoHostFatal.Message + "\n"),                     // the message below the first line
            new(4, "", GoHostFatal.Message + " again\n"),                       // the message with more on its line
            new(2, "", FatalStdErr),                                            // another exit code
            new(-1, "", FatalStdErr, TimedOut: true),
            new(0, GoHostFatal.Message + "\n", "")                              // stdout without the child's exit code
        ];

        foreach (GoHostFatal.Run other in others)
        {
            (GoHostFatal.Run run, string? note, List<string> executed) = Reference(other, new GoHostFatal.Run(0, "wrong run\n", ""));

            Assert.AreEqual(other, run);
            Assert.IsNull(note);
            CollectionAssert.AreEqual(new[] { "as built" }, executed, $"exit {other.ExitCode}, stderr \"{other.StdErr}\"");
        }

        // The fatal exists on windows only.
        (GoHostFatal.Run elsewhere, _, List<string> once) = Reference(s_fatal, s_good, hostIsWindows: false);

        Assert.AreEqual(s_fatal, elsewhere);
        CollectionAssert.AreEqual(new[] { "as built" }, once);
    }

    // The same, with a real Go program and the real toolchain: the stand-in dies as the fatal does unless it was rebuilt,
    // and `go build -overlay` over the installed runtime/stack.go builds it.
    [TestMethod]
    public void TheInstalledToolchainRebuildsAStandIn()
    {
        string source = Path.Combine(m_dir, "standin");
        string built = Path.Combine(m_dir, "Go", OperatingSystem.IsWindows() ? "standin.exe" : "standin");

        Directory.CreateDirectory(source);
        File.WriteAllText(Path.Combine(source, "go.mod"), "module standin\n\ngo 1.23\n");
        File.WriteAllText(Path.Combine(source, "main.go"), $$"""
            package main

            import (
                "fmt"
                "os"
                "path/filepath"
            )

            func main() {
                if filepath.Base(filepath.Dir(os.Args[0])) == "GoRebuilt" {
                    fmt.Println("right")
                    return
                }
                fmt.Fprint(os.Stderr, "{{GoHostFatal.Message}}\npanic during panic\nstack trace unavailable\n")
                os.Exit(4)
            }
            """);

        Assert.AreEqual(0, Run("go", $"build -o \"{built}\"").ExitCode, "the stand-in does not build");

        GoHostFatal.Run run = GoHostFatal.Reference(built, Path.Combine(m_dir, "GoRebuilt"), true, exe => Run(exe, null), arguments => Run("go", arguments), out string? note);

        // The go command refuses an overlay of a file under GOMODCACHE, where GOTOOLCHAIN puts a toolchain it downloads.
        if (note?.Contains("must not be replaced", StringComparison.Ordinal) == true)
            Assert.Inconclusive($"this toolchain cannot be overlaid: {note}");

        Assert.AreEqual(0, run.ExitCode, note);
        Assert.AreEqual("right", run.StdOut.Trim());

        GoHostFatal.Run Run(string application, string? arguments)
        {
            StringBuilder output = new(), error = new();

            int exitCode = Exec(application, arguments, source,
                (_, e) => { if (e.Data is not null) output.AppendLine(e.Data); }, errorHandler:
                (_, e) => { if (e.Data is not null) error.AppendLine(e.Data); });

            return new GoHostFatal.Run(exitCode, output.ToString(), error.ToString());
        }
    }
}
