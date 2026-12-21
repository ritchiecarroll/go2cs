// GoHostFatal.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// How a harness runs a behavioral row's Go program, the reference the C# program is compared with. LINKED by path into
// BehavioralRunner and the MSTest BehavioralTests, as BestEffortConversion.cs is, so the two compare with the same run.
//
// THE PROBLEM, golang/go#81238. When a goroutine takes a hardware fault (a nil dereference), Windows writes the CPU's
// context on that goroutine's stack. Go reserves 4096 bytes below each goroutine stack for it (runtime/stack.go,
// stackSystem). On CPUs with a larger context (Intel 8573C and 6973P-C on the hosted runners) the write can pass the
// stack's lower end, and go1.26.12 stops the program when it does: exit code 4, and Message on stderr. The Go program
// dies, the C# one is right, and the row fails.
//
// RUNNING IT AGAIN DOES NOT HELP. The stack depth at the fault is the program's own, so on such a host the same
// programs die every time (26 of 26 hosted jobs, 2026-12-18 to 2026-12-21, 161 deaths). So the program is BUILT again
// with a larger reserve, by `go build -overlay` over that one constant, and the C# program is compared with that build.
// The reference program then runs on a Go runtime with a larger stack reserve, and nothing else changed.
//
// WHAT DOES NOT CHANGE. Only that exit code with that first stderr line, on Windows, is taken this way: every other Go
// failure is compared as it was, and the C# program always runs once. When the rebuild fails or the rebuilt program
// dies the same way, the row fails as it did before. The harness reports every row taken this way, so a bad host stays
// visible. The Go release that carries the fix (golang/go#82977 for 1.26) retires this file.

using System;
using System.IO;
using System.Text.Json;

internal static class GoHostFatal
{
    internal const string Issue = "golang/go#81238";

    // Exit code 4 is runtime/panic.go's exit for a fault while the first one is being reported, so more lines follow
    // this one on stderr ("panic during panic", "stack trace unavailable"): only the first line identifies the crash.
    internal const int ExitCode = 4;
    internal const string Message = "fatal error: exception dispatched below goroutine stack bottom";

    // The one constant the overlay changes. TestGoHostFatalOverlayAnchorsInTheRuntime (src/go2cs/internal/repoguard)
    // requires the text in the toolchain's runtime/stack.go.
    internal const string StackReserve = "goos.IsWindows*4096";
    internal const string LargerStackReserve = "goos.IsWindows*32768";

    internal readonly record struct Run(int ExitCode, string StdOut, string StdErr, bool TimedOut = false);

    /// <summary>
    /// Whether <paramref name="run"/> died of the host fatal, or shows a child process that did: a program that runs
    /// itself as a child and prints the child's stderr (PanicWhilePrintingPanic) exits 0 with the message on stdout.
    /// </summary>
    internal static bool Hit(bool hostIsWindows, Run run)
    {
        if (!hostIsWindows || run.TimedOut)
            return false;

        return run.ExitCode == ExitCode && FirstLine(run.StdErr) == Message
            || run.StdOut.Contains($"exit {ExitCode}: {Message}", StringComparison.Ordinal);
    }

    /// <summary>
    /// Runs the Go program at <paramref name="exe"/> and returns the run to compare the C# program with: that run, or on
    /// the host fatal the run of a rebuild with a larger stack reserve.
    /// </summary>
    /// <param name="exe">The program, as the harness built it.</param>
    /// <param name="rebuildDir">Where the rebuild goes. The program keeps its file name.</param>
    /// <param name="hostIsWindows">Whether this host is windows, the only one the fatal exists on.</param>
    /// <param name="run">Runs a program, as the harness runs every reference.</param>
    /// <param name="go">Runs the go command with the given arguments in the program's source directory.</param>
    /// <param name="note">What the harness reports for this row; null when the first run was not the host fatal.</param>
    internal static Run Reference(string exe, string rebuildDir, bool hostIsWindows, Func<string, Run> run, Func<string, Run> go, out string? note)
    {
        Run first = run(exe);
        note = null;

        if (!Hit(hostIsWindows, first))
            return first;

        string rebuilt = Path.Combine(rebuildDir, Path.GetFileName(exe));

        if (Rebuild(rebuilt, rebuildDir, go) is { } failure)
        {
            note = $"not rebuilt, so compared with the crashed run: {failure}";
            return first;
        }

        Run second = run(rebuilt);

        note = second.TimedOut ? "rebuilt with a larger stack reserve; the rebuilt program timed out"
            : Hit(hostIsWindows, second) ? "rebuilt with a larger stack reserve; the rebuilt program crashed the same way"
            : "rebuilt with a larger stack reserve and compared with that build";

        return second;
    }

    // Builds the program with the larger reserve. Returns why it could not, or null.
    private static string? Rebuild(string rebuilt, string rebuildDir, Func<string, Run> go)
    {
        Run env = go("env GOROOT");
        string goRoot = env.StdOut.Trim();

        if (env.ExitCode != 0 || goRoot.Length == 0)
            return $"`go env GOROOT` exited {env.ExitCode}: {FirstLine(env.StdErr)}";

        string stackSource = Path.Combine(goRoot, "src", "runtime", "stack.go");

        if (!File.Exists(stackSource))
            return $"no {stackSource}";

        string text = File.ReadAllText(stackSource);
        int anchor = text.IndexOf(StackReserve, StringComparison.Ordinal);

        if (anchor < 0 || text.IndexOf(StackReserve, anchor + 1, StringComparison.Ordinal) >= 0)
            return $"runtime/stack.go does not have \"{StackReserve}\" exactly once";

        Directory.CreateDirectory(rebuildDir);

        // A program left by an earlier rebuild must not stand in for one that failed now.
        File.Delete(rebuilt);

        string replacement = Path.Combine(rebuildDir, "stack.go.overlay");
        string overlay = Path.Combine(rebuildDir, "overlay.json");

        File.WriteAllText(replacement, text.Replace(StackReserve, LargerStackReserve, StringComparison.Ordinal));
        File.WriteAllText(overlay, JsonSerializer.Serialize(new { Replace = new System.Collections.Generic.Dictionary<string, string> { [stackSource] = replacement } }));

        Run build = go($"build -overlay \"{overlay}\" -o \"{rebuilt}\"");

        return build.TimedOut ? "the rebuild timed out"
            : build.ExitCode != 0 ? $"the rebuild exited {build.ExitCode}: {FirstLine(build.StdErr)}"
            : File.Exists(rebuilt) ? null
            : $"the rebuild left no {rebuilt}";
    }

    private static string FirstLine(string text)
    {
        int end = text.IndexOf('\n');

        return (end < 0 ? text : text[..end]).TrimEnd('\r');
    }
}
