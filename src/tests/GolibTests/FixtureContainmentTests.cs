using System;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go.testing_runtime;

namespace GolibTests;

[TestClass]
public class FixtureContainmentTests
{
    // THE INVARIANT: a fixture whose source lies in the host's directory and whose target lies in the run
    // root is staged, however either directory is SPELLED; anything outside either bound is refused.
    //
    // CopyFixtures resolves each source with Path.GetFullPath, and on windows GetFullPath expands an 8.3
    // short component (RUNNER~1 -> runneradmin) when the path exists. AppContext.BaseDirectory keeps the
    // spelling the host was launched by. A host launched through a short path therefore compared a long
    // source against a short base, and every -tests host on a hosted windows runner whose output sits
    // under %TEMP% refused at start: "fixture escapes run root: cgot4.go" (cgo-e2e, run 46320019423 at
    // f015f9e960, TestACgoPackageConvertsWithItsTestsAndMatchesGo and
    // TestACgoTestsConversionOverACgoOffEmissionRemovesTheStub).
    //
    // The prefix test was also lexical in the other direction: a run root "<parent>/ab12cd34" admitted a
    // target in a sibling "<parent>/ab12cd34x", because the boundary had no separator.

    private sealed class Sandbox : IDisposable
    {
        public readonly string Base = Path.Combine(Path.GetTempPath(), "g2cs-fixture-containment-" + Guid.NewGuid().ToString("N"));

        public Sandbox() => Directory.CreateDirectory(Base);

        public string Make(params string[] parts)
        {
            string path = Path.Combine([Base, .. parts]);
            Directory.CreateDirectory(path);
            return path;
        }

        public void Dispose()
        {
            try
            {
                Directory.Delete(Base, true);
            }
            catch (Exception ex) when (ex is IOException or UnauthorizedAccessException)
            {
            }
        }
    }

    // A fixture as CopyFixtures resolves it: the source under the host directory, the target under the
    // package's working directory inside the run root.
    private static (string source, string target) Resolve(string hostDirectory, string runRoot, string fixture)
    {
        string source = Path.GetFullPath(Path.Combine(hostDirectory, fixture));
        string target = Path.GetFullPath(Path.Combine(runRoot, "src", "example.com", "pkg", fixture));

        return (source, target);
    }

    private static string WithSeparator(string directory) =>
        Path.TrimEndingDirectorySeparator(directory) + Path.DirectorySeparatorChar;

    [TestMethod]
    public void AFixtureInsideBothBoundsIsStaged()
    {
        using Sandbox sandbox = new();
        string host = WithSeparator(sandbox.Make("publish"));
        string runRoot = sandbox.Make("ab12cd34");
        sandbox.Make("ab12cd34", "src", "example.com", "pkg");

        (string source, string target) = Resolve(host, runRoot, "pkg.go");

        Assert.IsNull(TestHost.FixtureEscape(source, host, target, runRoot));
    }

    [TestMethod]
    public void AFixtureOutsideTheHostDirectoryIsRefused()
    {
        using Sandbox sandbox = new();
        string host = WithSeparator(sandbox.Make("publish"));
        string runRoot = sandbox.Make("ab12cd34");
        string source = Path.GetFullPath(Path.Combine(sandbox.Base, "elsewhere", "pkg.go"));
        string target = Path.GetFullPath(Path.Combine(runRoot, "pkg.go"));

        Assert.IsNotNull(TestHost.FixtureEscape(source, host, target, runRoot));
    }

    [TestMethod]
    public void ATargetInARunRootsPrefixSharingSiblingIsRefused()
    {
        using Sandbox sandbox = new();
        string host = WithSeparator(sandbox.Make("publish"));
        string runRoot = sandbox.Make("ab12cd34");
        string sibling = sandbox.Make("ab12cd34x");
        string source = Path.GetFullPath(Path.Combine(host, "pkg.go"));
        string target = Path.GetFullPath(Path.Combine(sibling, "pkg.go"));

        string? escape = TestHost.FixtureEscape(source, host, target, runRoot);

        Assert.IsNotNull(escape, $"a target in '{sibling}' was admitted as inside the run root '{runRoot}'");
    }

    [TestMethod]
    public void AShortSpelledHostAndRunRootStageTheirFixturesOnWindows()
    {
        if (!OperatingSystem.IsWindows())
            Assert.Inconclusive("NOT MEASURED: 8.3 short names are a windows spelling");

        using Sandbox sandbox = new();
        string longHost = sandbox.Make("published-host-directory", "publish");
        string longRun = sandbox.Make("run-root-directory");
        sandbox.Make("run-root-directory", "src", "example.com", "pkg");
        File.WriteAllText(Path.Combine(longHost, "pkg.go"), "package pkg\n");

        string shortBase = ShortPath(sandbox.Base);

        if (shortBase.Equals(sandbox.Base, StringComparison.OrdinalIgnoreCase) || !shortBase.Contains('~'))
            Assert.Inconclusive($"NOT MEASURED: the volume gave '{sandbox.Base}' no 8.3 name");

        // The host as AppContext.BaseDirectory names it when it was launched through the short path, and
        // the run root in the same spelling.
        string host = WithSeparator(Path.Combine(shortBase, ShortName(longHost, sandbox.Base), "publish"));
        string runRoot = Path.Combine(shortBase, ShortName(longRun, sandbox.Base));

        (string source, string target) = Resolve(host, runRoot, "pkg.go");

        // The premise: GetFullPath expanded the short spelling. Without it there is nothing to compare.
        if (source.Contains('~'))
            Assert.Inconclusive($"NOT MEASURED: Path.GetFullPath kept the short spelling '{source}'");

        string? escape = TestHost.FixtureEscape(source, host, target, runRoot);

        Assert.IsNull(escape, $"a fixture inside a short-spelled host and run root was refused: {escape}");
    }

    // THE SAME CLASS IN PackageAncestry: three containment tests there compared two GetFullPath'd strings
    // by prefix with no separator (EnsureWritable's sandbox test, and both ends of StageFixtureLinks).
    // The 8.3 spelling cannot trip them, but a run root "<parent>/ab12cd34" admitted "<parent>/ab12cd34x".
    // At EnsureWritable that is a DELETE outside the sandbox: ComponentsBetween walks "../ab12cd34x/..."
    // and replaces any link it finds there with an empty directory (P3 NIT 2, 001255Z).

    [TestMethod]
    public void EnsureWritableLeavesALinkInARunRootsPrefixSharingSiblingAlone()
    {
        using Sandbox sandbox = new();
        string runRoot = sandbox.Make("ab12cd34");
        string sibling = sandbox.Make("ab12cd34x");
        string real = sandbox.Make("elsewhere");
        File.WriteAllText(Path.Combine(real, "sentinel.txt"), "content outside the run root");

        string link = Path.Combine(sibling, "linked");
        Directory.CreateSymbolicLink(link, real);

        PackageAncestry.EnsureWritable(Path.Combine(link, "nested"), runRoot);

        Assert.IsNotNull(new DirectoryInfo(link).LinkTarget,
            $"a link in '{sibling}' was replaced as if it were inside the run root '{runRoot}'");
        Assert.IsTrue(File.Exists(Path.Combine(link, "sentinel.txt")),
            "the link outside the run root no longer presents its target's content");
    }

    [TestMethod]
    public void AFixtureLinkWhoseTargetIsInARunRootsPrefixSharingSiblingIsRefused()
    {
        using Sandbox sandbox = new();
        string runRoot = sandbox.Make("ab12cd34");
        string goRoot = sandbox.Make("goroot");
        sandbox.Make("goroot", "src", "example", "ab12cd34");
        sandbox.Make("goroot", "src", "example", "ab12cd34x", "prog");

        try
        {
            // The working directory is the run root itself, so "../ab12cd34x/prog" lands in its sibling.
            InvalidOperationException refusal = Assert.ThrowsException<InvalidOperationException>(
                () => PackageAncestry.StageFixtureLinks(["../ab12cd34x/prog"], goRoot, "example/ab12cd34", runRoot, runRoot));

            StringAssert.Contains(refusal.Message, "fixture link escapes run root",
                $"a link target in a sibling of '{runRoot}' was not refused as outside it");
            Assert.IsFalse(Directory.Exists(Path.Combine(sandbox.Base, "ab12cd34x", "prog")),
                "a link was staged outside the run root");
        }
        finally
        {
            PackageAncestry.ReleaseFixtureLinks();
        }
    }

    [TestMethod]
    public void AFixtureLinkWhoseSourceIsInThePackagesPrefixSharingSiblingIsRefused()
    {
        using Sandbox sandbox = new();
        string runRoot = sandbox.Make("run");
        string workingDirectory = sandbox.Make("run", "src", "example", "ab12cd34");
        string goRoot = sandbox.Make("goroot");
        sandbox.Make("goroot", "src", "example", "ab12cd34");
        sandbox.Make("goroot", "src", "example", "ab12cd34x", "prog");

        try
        {
            // The target stays inside the run root; the link would point into the package's sibling.
            InvalidOperationException refusal = Assert.ThrowsException<InvalidOperationException>(
                () => PackageAncestry.StageFixtureLinks(["../ab12cd34x/prog"], goRoot, "example/ab12cd34", workingDirectory, runRoot));

            StringAssert.Contains(refusal.Message, "fixture link escapes the package's source directory",
                "a link into a sibling of the package's source directory was not refused as outside it");
        }
        finally
        {
            PackageAncestry.ReleaseFixtureLinks();
        }
    }

    // The 8.3 name of the first path segment below parent on the way to path.
    private static string ShortName(string path, string parent)
    {
        string relative = Path.GetRelativePath(parent, path);
        string first = relative.Split(Path.DirectorySeparatorChar)[0];
        string shortFirst = Path.GetFileName(ShortPath(Path.Combine(parent, first)));

        return shortFirst;
    }

    private static string ShortPath(string path)
    {
        StringBuilder buffer = new(1024);
        uint length = GetShortPathNameW(path, buffer, (uint)buffer.Capacity);

        return length == 0 || length >= buffer.Capacity ? path : buffer.ToString();
    }

    [DllImport("kernel32", CharSet = CharSet.Unicode, SetLastError = true)]
    private static extern uint GetShortPathNameW(string longPath, StringBuilder shortPath, uint bufferLength);
}
