// J57's probe on a hosted Windows runner (not for merging): two programs that decode in generic code, published with
// Native AOT, their output compared with Go's. The publish outlasts the stage's ten-minute hang limit, which counts
// from the last test's end, so the work runs in the background and each test waits four minutes for it.
#nullable enable

using System;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

[TestClass]
public class J57WindowsProbe
{
    private static Task<string>? s_work;

    [TestMethod] public void Wait01() => Wait(1);
    [TestMethod] public void Wait02() => Wait(2);
    [TestMethod] public void Wait03() => Wait(3);
    [TestMethod] public void Wait04() => Wait(4);
    [TestMethod] public void Wait05() => Wait(5);
    [TestMethod] public void Wait06() => Wait(6);
    [TestMethod] public void Wait07() => Wait(7);
    [TestMethod] public void Wait08() => Wait(8);
    [TestMethod] public void Wait09() => Wait(9);
    [TestMethod] public void Wait10() => Wait(10);
    [TestMethod] public void Wait11() => Wait(11);
    [TestMethod] public void Wait12() => Wait(12);
    [TestMethod] public void Wait13() => Wait(13);
    [TestMethod] public void Wait14() => Wait(14);
    [TestMethod] public void Wait15() => Wait(15);
    [TestMethod] public void Wait16() => Wait(16);

    private static void Wait(int step)
    {
        s_work ??= Task.Run(Work);

        if (s_work.Wait(TimeSpan.FromMinutes(4)))
            Console.WriteLine(s_work.Result);
        else if (step == 16)
            Assert.Fail("not finished in 64 minutes");
        else
            Console.WriteLine($"step {step}: still at work");
    }

    private static string Work()
    {
        DirectoryInfo? root = new(AppContext.BaseDirectory);

        while (root is not null && !Directory.Exists(Path.Combine(root.FullName, "src", "tests", "J57Probe")))
            root = root.Parent;

        string tests = Path.Combine(root!.FullName, "src", "tests"), probe = Path.Combine(tests, "J57Probe");
        string o = Program(Path.Combine(probe, "gen2", "gen2.csproj"), "gen2", Path.Combine(probe, "gen2.go.txt"));

        return o + Program(Path.Combine(tests, "Behavioral", "AotDecodeStructValues", "AotDecodeStructValues.csproj"),
            "AotDecodeStructValues", Path.Combine(probe, "row.go.txt"));
    }

    private static string Program(string project, string name, string expected)
    {
        string rid = RuntimeInformation.RuntimeIdentifier, os = OperatingSystem.IsWindows() ? "windows" : "linux";
        string dir = Path.Combine(Path.GetTempPath(), "j57-" + name);
        Stopwatch time = Stopwatch.StartNew();

        (int code, string text) = Run("dotnet", $"publish \"{project}\" -c Release -r {rid} -o \"{dir}\" -p:GoTargetOS={os} -p:UseSharedCompilation=false");
        string result = $"PROBE {name}: publish exit {code}, {time.Elapsed.TotalSeconds:F0} s\n";

        if (code != 0)
            return result + string.Join('\n', text.Split('\n').Where(line => line.Contains("error")).Take(10)) + "\n" + text[Math.Max(0, text.Length - 1500)..] + "\n";

        string exe = Path.Combine(dir, name + (OperatingSystem.IsWindows() ? ".exe" : ""));
        (code, text) = Run(exe, "");
        string[] got = text.ReplaceLineEndings("\n").Split('\n'), want = File.ReadAllText(expected).ReplaceLineEndings("\n").Split('\n');
        result += $"PROBE {name}: {new FileInfo(exe).Length} bytes, dll beside it {File.Exists(Path.Combine(dir, name + ".dll"))}, run exit {code}, lines {got.Length - 1} of {want.Length - 1}\n";

        for (int i = 0; i < Math.Max(got.Length, want.Length); i++)
        {
            string g = i < got.Length ? got[i] : "(none)", w = i < want.Length ? want[i] : "(none)";

            if (g != w)
                result += $"PROBE {name}: line {i + 1} Go   {w}\nPROBE {name}: line {i + 1} here {g[..Math.Min(g.Length, 260)]}\n";
        }

        return result;
    }

    private static (int, string) Run(string file, string arguments)
    {
        ProcessStartInfo start = new(file, arguments) { RedirectStandardOutput = true, RedirectStandardError = true, UseShellExecute = false, StandardOutputEncoding = Encoding.UTF8 };

        foreach (string key in start.Environment.Keys.Where(key => key.StartsWith("MSBuild", StringComparison.OrdinalIgnoreCase)).ToArray())
            start.Environment.Remove(key);

        start.Environment["MSBUILDDISABLENODEREUSE"] = "1";

        using Process process = Process.Start(start)!;
        StringBuilder errors = new();
        process.ErrorDataReceived += (_, e) => { lock (errors) errors.AppendLine(e.Data); };
        process.BeginErrorReadLine();
        string output = process.StandardOutput.ReadToEnd();
        process.WaitForExit();

        return (process.ExitCode, process.ExitCode == 0 ? output : output + errors);
    }
}
