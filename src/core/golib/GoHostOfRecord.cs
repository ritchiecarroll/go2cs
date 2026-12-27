// GoHostOfRecord.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using System.Threading;

namespace go;

/// <summary>
/// Announces, once, when a converted program is running a build of the standard library that was
/// made for a different operating system than the one it is running on, or, for the linux build, for a
/// different architecture; and when the program itself was built for one (<see cref="DescribeProgram"/>).
/// </summary>
/// <remarks>
/// <para>
/// This exists to make ONE documented cost of the NuGet packaging shape audible. A converted package
/// whose C# varies by GOOS ships a per-RID assembly for every runtime identifier the release
/// supports, plus a RID-agnostic <c>lib/</c> copy that NuGet resolves when no shipped RID matches the
/// running one. That fallback copy has to carry SOME flavor, and it carries the host of record —
/// Windows. On a RID the release does not ship (linux-arm64, say), a consumer therefore loads the
/// Windows flavor and gets Windows answers from a Linux machine: silently, and with no failure until
/// something platform-specific gives a wrong result.
/// </para>
/// <para>
/// The alternative packaging shapes were considered and rejected for reasons that have not changed
/// (see push-nuget.ps1's header): a <c>ref/</c> assembly would turn the fallback into a loud missing-
/// assembly error, but there is no neutral surface to put in it — <c>syscall</c> exports 270 names in
/// common out of 992/2,186/1,899, and <c>log/syslog</c> exports nothing at all on Windows. So the
/// fallback stays, and this makes it announce itself instead of being a footnote in a design document.
/// </para>
/// <para>
/// It is deliberately a WARNING and not an exception. The mismatch is not necessarily fatal — a
/// program using only pure-managed packages will behave correctly — and turning a working, if
/// unsupported, configuration into a hard failure would be a worse trade than telling the truth about
/// it once.
/// </para>
/// <para>
/// Platform-NEUTRAL by construction: it detects the host at run time and takes the compile-time GOOS
/// as an argument, so this file compiles to identical IL in every flavor of the runtime. Only the
/// caller (<c>core/runtime/hostofrecord_impl.cs</c>) differs between flavors, and only because the
/// constant it passes does.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class GoHostOfRecord
{
    private static int s_announced;

    /// <summary>
    /// Warns on standard error, at most once per process, when <paramref name="bakedGOOS"/> — the
    /// GOOS this assembly was built for — is not the operating system it is running on.
    /// </summary>
    /// <param name="bakedGOOS">The compile-time <c>runtime.GOOS</c> constant of the calling assembly.</param>
    public static void Verify(@string bakedGOOS) => Verify(bakedGOOS, "");

    /// <summary>
    /// Warns on standard error, at most once per process, when the build of the standard library this
    /// assembly belongs to does not describe the host: see <see cref="Describe"/>.
    /// </summary>
    /// <param name="bakedGOOS">The compile-time <c>runtime.GOOS</c> constant of the calling assembly.</param>
    /// <param name="bakedGOARCH">The compile-time <c>runtime.GOARCH</c> constant of the calling assembly.</param>
    public static void Verify(@string bakedGOOS, @string bakedGOARCH)
    {
        string hostGOOS = HostGOOS();
        Architecture processArchitecture = RuntimeInformation.ProcessArchitecture;

        // The library first: where its build does not describe the host, the program's does not matter any more.
        string? message = Describe(bakedGOOS.ToString(), bakedGOARCH.ToString(), hostGOOS, processArchitecture) ??
                          DescribeProgram(AppContext.GetData(ProgramPlatformKey) as string, AppContext.TryGetSwitch(ProgramConvertedKey, out bool converted) && converted, hostGOOS, processArchitecture);

        if (message is null || Interlocked.Exchange(ref s_announced, 1) != 0)
        {
            return;
        }

        Console.Error.WriteLine(message);
    }

    /// <summary>
    /// The warning for a build of the standard library made for <paramref name="bakedGOOS"/> and
    /// <paramref name="bakedGOARCH"/> running on <paramref name="hostGOOS"/> with
    /// <paramref name="processArchitecture"/>, or <see langword="null"/> when there is nothing to say.
    /// </summary>
    /// <param name="bakedGOOS">The GOOS the build was made for.</param>
    /// <param name="bakedGOARCH">The GOARCH the build was made for; empty when the caller does not pass one.</param>
    /// <param name="hostGOOS">The running operating system named as Go names it; empty when it is not recognized.</param>
    /// <param name="processArchitecture">The running process's architecture.</param>
    public static string? Describe(string bakedGOOS, string bakedGOARCH, string hostGOOS, Architecture processArchitecture)
    {
        // An unrecognized host says nothing. A warning naming a platform this build does not know how
        // to identify would be a guess, and a false alarm here is worse than a missed one: the whole
        // value of the message is that seeing it means something is genuinely wrong.
        if (hostGOOS.Length == 0)
        {
            return null;
        }

        if (string.Equals(bakedGOOS, hostGOOS, StringComparison.Ordinal))
        {
            // THE SAME OPERATING SYSTEM, ANOTHER ARCHITECTURE. Only the linux flavour is checked: it makes system
            // calls by number and lays out kernel structures per architecture, so its amd64 build on an arm64 host
            // is another ABI, the case a portable app built on linux-x64 and run on linux-arm64 reaches and no build
            // can see. The windows and darwin flavours reach the system through its own libraries, whose calls do
            // not depend on the architecture, and their amd64 build is what the packages ship for win-arm64 and
            // Apple silicon; a warning there would be a false alarm.
            string hostGOARCH = GoArchOf(processArchitecture);
            if (bakedGOOS != "linux" || bakedGOARCH.Length == 0 || hostGOARCH.Length == 0 ||
                string.Equals(bakedGOARCH, hostGOARCH, StringComparison.Ordinal))
            {
                return null;
            }

            return
                $"go2cs: WARNING - this program is running the \"{bakedGOOS}/{bakedGOARCH}\" build of the converted Go " +
                $"standard library on a \"{hostGOOS}/{hostGOARCH}\" host.\n" +
                $"  The linux build makes system calls by number and lays out kernel structures for \"{bakedGOARCH}\";\n" +
                $"  on \"{hostGOARCH}\" both differ, so system calls will fail or misbehave. The packages ship no\n" +
                $"  linux/{hostGOARCH} build: run on a platform they ship.";
        }

        return
            $"go2cs: WARNING - this program is running the \"{bakedGOOS}\" build of the converted Go standard " +
            $"library on a \"{hostGOOS}\" host.\n" +
            "  A published go2cs package carries a per-RID assembly for each runtime identifier the release\n" +
            "  ships, plus a RID-agnostic fallback that carries the host-of-record flavor (windows). Running\n" +
            "  on any other RID resolves that fallback, which is what has happened here.\n" +
            "  Platform-specific behavior - syscalls, file paths, time zones, process creation - will be\n" +
            $"  wrong or will fail. Publish for a supported runtime identifier, or build the corpus from\n" +
            $"  source with -p:GoTargetOS={hostGOOS}.";
    }

    // The runtimeconfig.json properties go.lib.targets writes: the runtime identifier the program was built for, and whether a
    // conversion chose it.
    private const string ProgramPlatformKey = "go2cs.BuildRuntimeIdentifier";
    private const string ProgramConvertedKey = "go2cs.BuildRuntimeIdentifierConverted";

    /// <summary>
    /// The warning for a PROGRAM built for <paramref name="buildRid"/> running on <paramref name="hostGOOS"/> with
    /// <paramref name="processArchitecture"/>, or <see langword="null"/> when there is nothing to say.
    /// </summary>
    /// <remarks>
    /// A portable build runs on every platform the packages ship, and .NET loads that platform's library beside it. The
    /// program's own code does not follow: C# copies a constant's value into the code that uses it, so <c>os.O_CREATE</c> of a
    /// program built on macOS is 512, which Linux reads as <c>O_TRUNC</c>, and a converted module has the files of the platform
    /// it was converted for. The architecture is left out: the constants (os.O_APPEND, O_CREATE, O_EXCL, O_SYNC and O_TRUNC are
    /// the only public ones that differ by platform) are the same on each architecture of one operating system, and a program
    /// built on linux-x64 and run on linux-arm64, as in a container, is no mistake. Between Windows and Linux the flags for
    /// opening files are the same but for <c>O_SYNC</c>, so only a converted module, which has the files of one system, is named.
    /// </remarks>
    /// <param name="buildRid">The runtime identifier the program was built for; <see langword="null"/> when it records none.</param>
    /// <param name="converted">Whether that is the platform a go2cs conversion chose, and not the building machine's.</param>
    /// <param name="hostGOOS">The running operating system named as Go names it; empty when it is not recognized.</param>
    /// <param name="processArchitecture">The running process's architecture, for the platform the message names.</param>
    public static string? DescribeProgram(string? buildRid, bool converted, string hostGOOS, Architecture processArchitecture)
    {
        string buildGOOS = GoosOf(buildRid ?? "");

        if (buildGOOS.Length == 0 || hostGOOS.Length == 0 || string.Equals(buildGOOS, hostGOOS, StringComparison.Ordinal))
        {
            return null;
        }

        string hostRid = (hostGOOS switch { "windows" => "win", "darwin" => "osx", _ => hostGOOS }) +
                         (processArchitecture is Architecture.Arm64 ? "-arm64" : "-x64");
        string convert = $"go2cs -platforms {hostGOOS}/{GoArchOf(processArchitecture)}";
        string build = $"dotnet build -r {hostRid}";

        if (buildGOOS == "darwin" || hostGOOS == "darwin")
        {
            // The flag that empties a file that exists: macOS's O_CREATE is O_TRUNC elsewhere, and elsewhere's O_APPEND is macOS's.
            string flag = hostGOOS == "darwin" ? "os.O_APPEND" : "os.O_CREATE";

            return
                $"go2cs: WARNING - files opened with {flag} can be emptied: this program was built for \"{buildGOOS}\"\n" +
                $"  and is running on \"{hostGOOS}\", which reads its flags for opening files as other ones.\n" +
                (converted
                    ? $"  Convert it for this system, {convert}, and build it with {build}."
                    : $"  Build it for this system: {build}.");
        }

        return converted
            ? $"go2cs: WARNING - this program was converted for \"{buildGOOS}\" and is running on \"{hostGOOS}\".\n" +
              $"  It has the files its Go module has for \"{buildGOOS}\", so what they do can be wrong or fail here.\n" +
              $"  Convert it for this system, {convert}, and build it with {build}."
            : null;
    }

    // A runtime identifier's operating system as Go names it, "" for one the packages do not ship. Every Linux family starts with
    // `linux` (linux-musl-x64), and an older Windows identifier has its version (win10-x64).
    private static string GoosOf(string rid) =>
        rid.StartsWith("win", StringComparison.Ordinal) ? "windows" :
        rid.StartsWith("osx", StringComparison.Ordinal) ? "darwin" :
        rid.StartsWith("linux", StringComparison.Ordinal) ? "linux" : "";

    /// <summary>
    /// A process architecture named as Go's GOARCH names it, or <c>""</c> when there is no single name for it.
    /// </summary>
    internal static string GoArchOf(Architecture architecture) => architecture switch
    {
        Architecture.X64 => "amd64",
        Architecture.X86 => "386",
        Architecture.Arm64 => "arm64",
        Architecture.Arm => "arm",
        Architecture.S390x => "s390x",
        Architecture.Ppc64le => "ppc64le",
        Architecture.RiscV64 => "riscv64",
        Architecture.LoongArch64 => "loong64",
        _ => ""
    };

    /// <summary>
    /// The running operating system named as Go names it, or <c>""</c> when it is one this build does
    /// not recognize.
    /// </summary>
    internal static string HostGOOS()
    {
        if (OperatingSystem.IsWindows())
        {
            return "windows";
        }

        if (OperatingSystem.IsLinux())
        {
            return "linux";
        }

        if (OperatingSystem.IsMacOS())
        {
            return "darwin";
        }

        if (OperatingSystem.IsFreeBSD())
        {
            return "freebsd";
        }

        // OSPlatform.Create covers the remaining GOOS values .NET can report but has no
        // OperatingSystem.Is* helper for. Anything else falls through to silence.
        if (RuntimeInformation.IsOSPlatform(OSPlatform.Create("ILLUMOS")))
        {
            return "illumos";
        }

        if (RuntimeInformation.IsOSPlatform(OSPlatform.Create("SOLARIS")))
        {
            return "solaris";
        }

        return "";
    }
}
