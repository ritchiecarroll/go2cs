using System.IO;
using System.Runtime.CompilerServices;
using System.Xml.Linq;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Go's linker writes the toolchain's version into <c>runtime.buildVersion</c>. No linker does so in a converted program,
/// so <c>runtime.Version()</c>, and with it <c>debug.ReadBuildInfo()</c>'s GoVersion, was empty. It names the Go release
/// whose library this is, and src/version.props is the one place that states it.
/// </summary>
[TestClass]
public class RuntimeVersionTests
{
    private static string Stated([CallerFilePath] string thisFile = "")
    {
        string props = Path.Combine(Path.GetDirectoryName(thisFile)!, "..", "..", "version.props");

        foreach (XElement element in XDocument.Load(props).Descendants("GoStdLibVersion"))
            return "go" + element.Value.Trim();

        throw new InvalidDataException("no GoStdLibVersion in " + props);
    }

    [TestMethod]
    public void TheRuntimesVersionIsTheGoReleaseOfTheLibrary() =>
        Assert.AreEqual(Stated(), go.runtime_package.Version().ToString());
}
