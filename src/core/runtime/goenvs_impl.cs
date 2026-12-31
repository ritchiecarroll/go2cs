// goenvs_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - ᴛInitEnvs: INSPIRED BY src/runtime/runtime1.go, Go 1.26.11, func goenvs_unix. The same envs, taken from the
//   process environment in a module initializer.
// - ᴛInitEnvs: INSPIRED BY src/runtime/os_windows.go, Go 1.26.11, func goenvs. The windows half of the same.
// - GoStartEnvironment, GoParseDebugVarsAtStart, GoSetDefaultGoroot, GoSetDefaultModuleCache: original go2cs code.
//   Start-up seams.

// The runtime's environment snapshot, taken the way a managed program can take it.
//
// Go fills `runtime.envs` in goenvs() during schedinit, before any Go code runs: on Windows that is
// os_windows.go walking the block GetEnvironmentStringsW returns, on Unix runtime1.go reading the
// envp the kernel placed above argv. Neither path survives conversion — schedinit is Go's scheduler
// bootstrap and go2cs never runs it (every converted runtime init carries the comment "not run;
// .NET is the runtime"), and the converted goenvs() reads that raw environment block through
// pointer arithmetic over an address the CLR does not hand out.
//
// So `envs` stayed nil, and gogetenv — whose first act is to reject a nil environ() with
// throw("getenv before env init") — killed every caller. That is not a niche path: runtime.GOROOT()
// IS gogetenv("GOROOT"), which is what testenv.GOROOT calls, which is what any Go test needing the
// toolchain calls. The throw then re-faulted inside its own traceback on the unimplemented
// getcallerpc, so the failure presented as a crash rather than as a missing value.
//
// A module initializer is the faithful stand-in for schedinit's slot: it runs when the runtime
// assembly is first touched, before any converted Go code in it, exactly once. The SNAPSHOT
// semantics are Go's own, not a simplification — GOROOT's own doc says "the GOROOT environment
// variable, if set at process start", and Go's setenv_c only mirrors into the C environment when
// cgo is loaded — so a later os.Setenv does not, and should not, appear here.
//
// Unlike this package's other module initializer (panicvalues_impl.cs, which hands golib a lambda
// precisely to AVOID touching a static during module init), writing `envs` necessarily forces
// runtime_package's type initializer here. There is no way around it — environ() reads the field
// directly, so the value has to be in the field before any converted code runs — and it is safe in
// practice: the field has no initializer of its own to overwrite it, and forcing this cctor at
// module load only makes a lazy initialization eager, not different.
//
// This file has no `<name>.go` counterpart, so a -stdlib reconvert never emits over it; the module
// marker states the ownership explicitly and matches the other hand-owned runtime files.

using System;
using System.Collections;
using System.Runtime.CompilerServices;

[module: go.GoManualConversion]

namespace go;

partial class runtime_package
{
    [ModuleInitializer]
    internal static void ᴛInitEnvs()
    {
        // First, ahead of every step below that can fail on the wrong platform: name a build of the
        // standard library made for another one (hostofrecord_impl.cs). Its own module initializer
        // would not be ordered against this one. Nor are the runtime's OTHER module initializers
        // ordered against ᴛInitEnvs: each must stay guarded by the running host or platform-neutral
        // (managed calls, hook assignments), or it can reach the wrong platform before this warning.
        // Nothing holds that mechanically. The call sits outside the try blocks below: the warning
        // writes to stderr, which can throw on a closed stream, and only in the mismatch case.
        ᴛVerifyHostOfRecord();

        IDictionary variables = Environment.GetEnvironmentVariables();
        slice<@string> snapshot = new slice<@string>(variables.Count);
        nint i = 0;

        // Go keeps each entry in its "key=value" wire form rather than as a pair: gogetenv matches a
        // key by finding '=' at exactly len(key) and slicing past it, and syscall.Environ hands the
        // same strings straight back to callers.
        foreach (DictionaryEntry variable in variables)
        {
            snapshot[i++] = $"{variable.Key}={variable.Value}";
        }

        envs = snapshot;
        defaultGOROOT = GoLinkTimeRoot(GoDefaultGorootAttribute.EntryValue, Environment.GetEnvironmentVariable(GoDefaultGorootVariable));
        s_linkTimeModuleCache = Environment.GetEnvironmentVariable(GoDefaultModuleCacheVariable) ?? "";

        // cmd/link's -X=runtime.buildVersion=...: the release whose library this is. The assembly's version states it, which
        // the SDK stamps from GoStdLibVersion in src/version.props; its fourth part, go2cs's own build number, is not Go's.
        buildVersion = $"go{typeof(runtime_package).Assembly.GetName().Version!.ToString(3)}";

        // cmd/go's -X=runtime.godebugDefault=...: the program's default GODEBUG, from its module's go line,
        // its go.mod godebug block and its //go:debug directives, which the converter stamps on the entry
        // assembly (GoDefaultGodebugAttribute). Before parsedebugvars, which parses it UNDER the environment.
        godebugDefault = GoDefaultGodebugAttribute.EntryValue;

        // schedinit's NEXT step in Go is parsedebugvars, and it belongs here for the same reason envs
        // does: it reads the environment (gogetenv, so envs must be set first) and must precede any
        // Go code. Without it every dbgvar default stayed zero, and a GODEBUG or GOTRACEBACK present
        // at PROCESS START was never parsed -- only a later os.Setenv reached the runtime (through
        // syscall_runtimeSetenv's reparse). It also retires mprof_impl.cs's profstackdepth patch,
        // which applied one default by hand and would now override a GODEBUG=profstackdepth=0.
        //
        // This runs inside a module initializer, where a raw exception becomes a
        // TypeInitializationException that takes down the runtime assembly and everything that
        // depends on it. parsedebugvars' own failures are Go fatals already (cgocheck > 1 throws);
        // anything ELSE is converted into one here, reason and all, which is the exit Go would take.
        //
        // Go 1.26 splits parsedebugvars in two: parseRuntimeDebugVars(godebug) parses, and
        // finishDebugVarsSetup stores godebugEnv and applies GOTRACEBACK. schedinit runs the parse
        // early where the platform has the environment early, and otherwise after goenvs, which is
        // the path taken here (envs is set above). The comments in this file that say parsedebugvars
        // name the pair.
        try
        {
            parseRuntimeDebugVars(gogetenv(godebugˢ));
            finishDebugVarsSetup();
        }
        catch (Exception ex)
        {
            @throw($"parseRuntimeDebugVars at startup: {ex.GetType().FullName}: {ex.Message}");
        }

        // schedinit's order continues: parsedebugvars above, then gcinit, whose pacer reads GOGC and GOMEMLIMIT through
        // gogetenv. It runs in this initializer because C# does not order one module initializer
        // against another (managed_impl.cs, gcinitController).
        gcinitController();

        // schedinit's GOMAXPROCS steps come after gcinit (managed_impl.cs, startGOMAXPROCS): they read the
        // environment and debug.containermaxprocs, so parsedebugvars must precede them. A failure is a Go
        // fatal, as above.
        try
        {
            startGOMAXPROCS();
        }
        catch (Exception ex)
        {
            @throw($"GOMAXPROCS at startup: {ex.GetType().FullName}: {ex.Message}");
        }
    }

    /// <summary>
    /// The environment variable that carries this program's link-time GOROOT, which cmd/link bakes
    /// into Go's binary as runtime.defaultGOROOT.
    /// </summary>
    /// <remarks>
    /// There is no linker here, so the -tests pipeline hands the host the GOROOT it converted from
    /// through this variable, and the module initializer above copies it into defaultGOROOT once, as
    /// the link would have. A program converted with -trimpath=false carries its own instead
    /// (<see cref="GoDefaultGorootAttribute"/>), which comes first. It is deliberately NOT the GOROOT variable: Go's own tests run children
    /// with <c>GOROOT=</c> (runtime/debug's TestStack) and expect runtime.GOROOT() to fall back to the
    /// link-time root, and an ambient GOROOT can name an unrelated Go install. With neither (a program converted
    /// by default, like a Go binary built with -trimpath), defaultGOROOT stays empty.
    /// </remarks>
    public const string GoDefaultGorootVariable = "GO2CS_DEFAULT_GOROOT";

    /// <summary>
    /// The environment variable naming the module cache a recorded module source roots against: the cache
    /// `go test` built from, the absolute prefix an untrimmed Go build bakes into a module frame's file.
    /// </summary>
    /// <remarks>
    /// The converter records a module-cache source in its -trimpath form, <c>&lt;module&gt;@&lt;version&gt;/&lt;file&gt;</c>,
    /// so a packed assembly never names the cache of the machine that built it. The -tests pipeline hands
    /// the host its cache through this variable, and the module initializer above copies it once, as it
    /// does the link-time GOROOT. Unset, a module frame answers the recorded -trimpath form.
    /// </remarks>
    public const string GoDefaultModuleCacheVariable = "GO2CS_DEFAULT_GOMODCACHE";

    // TEST SEAMS (pinner_impl.cs's pattern: GolibTests is outside the InternalsVisibleTo grant). They re-run
    // the start sequence over a given environment, as a process started with it would: envs, then
    // parsedebugvars. The call is RAW, not through the fatal wrapper above, so a failure reaches the arm as
    // the exception it is instead of ending the test host. The caller restores by passing back what
    // GoStartEnvironment returned.
    public static string[] GoStartEnvironment()
    {
        string[] environment = new string[(int)envs.Length];

        for (int i = 0; i < environment.Length; i++)
            environment[i] = envs[i].ToString();

        return environment;
    }

    public static void GoParseDebugVarsAtStart(string[] environment)
    {
        slice<@string> snapshot = new slice<@string>(environment.Length);

        for (int i = 0; i < environment.Length; i++)
            snapshot[i] = environment[i];

        envs = snapshot;
        parseRuntimeDebugVars(gogetenv(godebugˢ));
        finishDebugVarsSetup();
    }

    public static int GoDebugProfStackDepth => debug.profstackdepth;

    public static int GoDebugCgoCheck => debug.cgocheck;

    // The link-time root of a program: the one its own assembly records, or else the one the -tests pipeline
    // handed it. The recorded one comes first because a program started by a test host inherits the host's
    // variable, and Go's linker gave the program its own value.
    public static string GoLinkTimeRoot(string recorded, string? handed) => recorded != "" ? recorded : handed ?? "";

    // Sets the link-time root the module initializer copied from GoDefaultGorootVariable, and returns the
    // previous value for the caller to restore: a process started with the variable set, without starting
    // one.
    public static string GoSetDefaultGoroot(string root)
    {
        string previous = defaultGOROOT.ToString();
        defaultGOROOT = root;
        return previous;
    }

    // Sets the link-time module cache the module initializer copied from GoDefaultModuleCacheVariable, and
    // returns the previous value for the caller to restore.
    public static string GoSetDefaultModuleCache(string cache)
    {
        string previous = s_linkTimeModuleCache;
        s_linkTimeModuleCache = cache;
        return previous;
    }
}
