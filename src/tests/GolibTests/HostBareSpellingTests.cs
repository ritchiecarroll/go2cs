// HostBareSpellingTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.testing_runtime;

namespace GolibTests;

[TestClass]
public class HostBareSpellingTests
{
    // THE INVARIANT: Go's testing package defines only -test.* names on flag.CommandLine, so a test may define a
    // bare name such as "v" on it while it runs. klog's klogr/calldepth-test does exactly that: TestCallDepth calls
    // klog.InitFlags(nil), which copies klog's own flags (v, vmodule, logtostderr, ...) onto flag.CommandLine. The
    // host has its own bare spellings (-v, -run, -count, ...) and defined all of them at start, so the test's "v"
    // was a redefinition and the converted flag package panicked ("flag redefined: v") before any check ran.
    //
    // The host defines a bare spelling only when this process was started with it: those definitions exist so the
    // parse accepts the arguments the process was given (TestOptions has already read them), and a binary started
    // as the pipeline starts it (-test.v=test2json -test.timeout=...) is given none.
    //
    // Each test owns flag.CommandLine, as HostInProcessFlagIsolationTests does: it is process-global.
    private static ж<flag_package.FlagSet>? s_original;
    private static bool s_ran;
    private static bool s_vDefinedBeforeTheTest;
    private static string? s_defineError;

    [TestInitialize]
    public void OwnTheCommandLine()
    {
        s_original = flag_package.CommandLine;
        flag_package.CommandLine = flag_package.NewFlagSet("guard", flag_package.ContinueOnError);
        s_ran = false;
        s_vDefinedBeforeTheTest = false;
        s_defineError = null;
    }

    [TestCleanup]
    public void RestoreTheCommandLine()
    {
        if (s_original is not null)
            flag_package.CommandLine = s_original;
    }

    // A test that defines its own bare "v" on flag.CommandLine, as klog.InitFlags(nil) does.
    private static TestRegistry DefinesV()
    {
        TestRegistry registry = new("guard/barespelling", []);

        registry.Add("TestDefinesV", _ =>
        {
            s_ran = true;
            s_vDefinedBeforeTheTest = flag_package.Lookup("v") != nil;

            try
            {
                flag_package.Bool("v", false, "the package's own v");
            }
            catch (Exception ex)
            {
                s_defineError = ex.Message;
            }
        }, "guard_test.go", 1);

        return registry;
    }

    private static TestRegistry Plain()
    {
        TestRegistry registry = new("guard/barespelling", []);
        registry.Add("TestPlain", _ => s_ran = true, "guard_test.go", 1);
        return registry;
    }

    [TestMethod]
    public void ATestMayDefineABareVWhenTheHostWasStartedWithTestV()
    {
        // Failing-first record (2026-12-16): the host had defined "v" before the test ran, and the test's own
        // definition panicked with "flag redefined: v".
        TestHost.Run(DefinesV(), ["-test.v=test2json"]);

        Assert.IsTrue(s_ran, "the test did not run");
        Assert.IsFalse(s_vDefinedBeforeTheTest, "the host defined a bare v the process was not started with; Go's testing defines only -test.v");
        Assert.IsNull(s_defineError, $"the test's own v collided with the host's: {s_defineError}");
    }

    [TestMethod]
    public void ATestMayDefineABareVWithNoArguments()
    {
        TestHost.Run(DefinesV(), []);

        Assert.IsTrue(s_ran, "the test did not run");
        Assert.IsNull(s_defineError, $"the test's own v collided with the host's: {s_defineError}");
    }

    [TestMethod]
    public void AValueFlagWhoseValueIsTwoDashesDoesNotEndTheFlags()
    {
        // Go's parseOne hands a value flag the next token whatever it is, so `-skip -- -v` sets skip to "--" and
        // still reads -v. Failing-first record (2026-12-16, review of dad032a108): the bridge re-derived the
        // spellings and stopped at "--", left v undefined, and the parse rejected -v (exit 2).
        // ExitOnError, the real binary's CommandLine, so a rejected -v is the exit status Go would give.
        flag_package.CommandLine = flag_package.NewFlagSet("guard", flag_package.ExitOnError);

        int exitCode = TestHost.Run(Plain(), ["-skip", "--", "-v"]);

        Assert.AreEqual(0, exitCode, "the parse rejected a -v the host had read");
        Assert.IsTrue(s_ran, "the test did not run");
    }

    [TestMethod]
    public void AFlagsValueIsNotABareSpelling()
    {
        // `-skip -v`: -v is skip's value, so Go reads no flag v and the test may define one. Failing-first record
        // (2026-12-16, review of dad032a108): the bridge counted the value as a spelling and defined v.
        TestHost.Run(DefinesV(), ["-skip", "-v"]);

        Assert.IsTrue(s_ran, "the test did not run");
        Assert.IsNull(s_defineError, $"the test's own v collided with the host's: {s_defineError}");
    }

    [TestMethod]
    public void ABareSpellingTheProcessWasStartedWithStillParses()
    {
        // The other half: a person who starts the binary with the host's bare -v and -count still gets them
        // accepted by the parse, as before.
        int exitCode = TestHost.Run(Plain(), ["-v", "-count=1"]);

        Assert.AreEqual(0, exitCode, "the parse rejected a bare spelling the process was started with");
        Assert.IsTrue(s_ran, "the test did not run");
    }
}
