#nullable enable

using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// <c>GoHostOfRecord.Describe</c>, the run-time half of the unshipped-platform refusal (go.lib.targets'
/// GoRefuseUnshippedRid is the build-time half). A portable app built on a shipped platform and RUN elsewhere loads
/// <c>lib/</c>, the Windows flavour, or a flavour built for another architecture; the build cannot see the host, so
/// the converted runtime describes the mismatch once on stderr. Every case is the decision alone, with the host
/// supplied, so each one runs on any machine.
/// </summary>
[TestClass]
public class HostOfRecordTests
{
    [TestMethod]
    public void TheBuildOfTheHostsOwnPlatformSaysNothing()
    {
        Assert.IsNull(GoHostOfRecord.Describe("linux", "amd64", "linux", Architecture.X64));
        Assert.IsNull(GoHostOfRecord.Describe("windows", "amd64", "windows", Architecture.X64));
        Assert.IsNull(GoHostOfRecord.Describe("darwin", "amd64", "darwin", Architecture.X64));
    }

    [TestMethod]
    public void AnotherOperatingSystemsBuildIsNamed()
    {
        string? message = GoHostOfRecord.Describe("windows", "amd64", "linux", Architecture.X64);
        Assert.IsNotNull(message);
        StringAssert.Contains(message, "\"windows\" build");
        StringAssert.Contains(message, "\"linux\" host");
    }

    [TestMethod]
    public void AnUnrecognizedHostSaysNothing()
    {
        Assert.IsNull(GoHostOfRecord.Describe("windows", "amd64", "", Architecture.Arm64));
    }

    // The linux flavour makes system calls by number and lays out kernel structures by architecture, so its amd64
    // build on an arm64 host is a different ABI: the case a portable app built on linux-x64 and run on linux-arm64
    // reaches, which no build-time check can see.
    [TestMethod]
    public void TheLinuxBuildOfAnotherArchitectureIsNamed()
    {
        string? message = GoHostOfRecord.Describe("linux", "amd64", "linux", Architecture.Arm64);
        Assert.IsNotNull(message);
        StringAssert.Contains(message, "\"amd64\"");
        StringAssert.Contains(message, "\"arm64\"");
    }

    // The windows and darwin flavours reach the operating system through its own libraries, whose calls do not
    // depend on the architecture, and their amd64 build is what the packages ship for win-arm64 (without a word at
    // build time) and for Apple silicon (a supported platform). A warning there would be a false alarm.
    [TestMethod]
    public void TheWindowsAndDarwinBuildsOfAnotherArchitectureSayNothing()
    {
        Assert.IsNull(GoHostOfRecord.Describe("windows", "amd64", "windows", Architecture.Arm64));
        Assert.IsNull(GoHostOfRecord.Describe("darwin", "amd64", "darwin", Architecture.Arm64));
    }

    // The old single-argument Verify passes no GOARCH: an empty one checks the operating system only, so a runtime
    // assembly built before this check keeps its behaviour against a newer go.lib.
    [TestMethod]
    public void NoArchitectureChecksTheOperatingSystemOnly()
    {
        Assert.IsNull(GoHostOfRecord.Describe("linux", "", "linux", Architecture.Arm64));
    }

    // A PROGRAM built for one system and run on another (#64). The library loaded beside it is the host's own, so Describe has
    // nothing to say, but the program has the constants it was built with. With macOS on one side its flags for opening files are
    // read as others, and the message says first what that does.
    [TestMethod]
    [DataRow("osx-arm64", "linux", Architecture.X64, "darwin", "os.O_CREATE", "dotnet build -r linux-x64.", "go2cs -platforms linux/amd64,")]
    [DataRow("osx-x64", "windows", Architecture.X64, "darwin", "os.O_CREATE", "dotnet build -r win-x64.", "go2cs -platforms windows/amd64,")]
    [DataRow("linux-musl-x64", "darwin", Architecture.Arm64, "linux", "os.O_APPEND", "dotnet build -r osx-arm64.", "go2cs -platforms darwin/arm64,")]
    [DataRow("win-x64", "darwin", Architecture.X64, "windows", "os.O_APPEND", "dotnet build -r osx-x64.", "go2cs -platforms darwin/amd64,")]
    public void AProgramWhoseFlagsMeanOthersSaysThatFilesCanBeEmptied(string rid, string goos, Architecture architecture, string built, string flag, string build, string convert)
    {
        foreach (bool converted in new[] { false, true })
        {
            string? message = GoHostOfRecord.DescribeProgram(rid, converted, goos, architecture);
            Assert.IsNotNull(message);
            StringAssert.StartsWith(message, $"go2cs: WARNING - files opened with {flag} can be emptied: ");
            StringAssert.Contains(message, $"built for \"{built}\"");
            StringAssert.Contains(message, $"running on \"{goos}\"");
            StringAssert.Contains(message, build);
            Assert.AreEqual(converted, message.Contains(convert));
        }
    }

    // Between Windows and Linux the flags are the same. A converted module has the files of one of the two, and is named; a C#
    // project of one's own has nothing that is wrong there.
    [TestMethod]
    [DataRow("win-x64", "linux", Architecture.Arm64, "windows", "go2cs -platforms linux/arm64,", "dotnet build -r linux-arm64.")]
    [DataRow("linux-x64", "windows", Architecture.X64, "linux", "go2cs -platforms windows/amd64,", "dotnet build -r win-x64.")]
    public void BetweenWindowsAndLinuxOnlyAConvertedModuleIsNamed(string rid, string goos, Architecture architecture, string built, string convert, string build)
    {
        Assert.IsNull(GoHostOfRecord.DescribeProgram(rid, false, goos, architecture));

        string? message = GoHostOfRecord.DescribeProgram(rid, true, goos, architecture);
        Assert.IsNotNull(message);
        StringAssert.Contains(message, $"converted for \"{built}\" and is running on \"{goos}\"");
        StringAssert.Contains(message, convert);
        StringAssert.Contains(message, build);
        Assert.IsFalse(message.Contains("emptied"));
    }

    // The same operating system on any architecture (its constants are the same), a program that records none (built with an
    // earlier go.lib, or with GoAllowReferenceFlavor=true), and names nobody knows.
    [TestMethod]
    [DataRow("linux-x64", "linux", Architecture.X64)]
    [DataRow("linux-x64", "linux", Architecture.Arm64)]
    [DataRow("linux-musl-arm64", "linux", Architecture.Arm64)]
    [DataRow("win-x64", "windows", Architecture.Arm64)]
    [DataRow("osx-x64", "darwin", Architecture.Arm64)]
    [DataRow(null, "linux", Architecture.X64)]
    [DataRow("", "linux", Architecture.X64)]
    [DataRow("freebsd-x64", "linux", Architecture.X64)]
    [DataRow("osx-x64", "", Architecture.X64)]
    public void AProgramBuiltForItsHostSaysNothing(string? rid, string goos, Architecture architecture)
    {
        Assert.IsNull(GoHostOfRecord.DescribeProgram(rid, false, goos, architecture));
        Assert.IsNull(GoHostOfRecord.DescribeProgram(rid, true, goos, architecture));
    }
}
