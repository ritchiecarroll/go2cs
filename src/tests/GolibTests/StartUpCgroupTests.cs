using System;
using System.Collections.Generic;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Text;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

using cgroup = go.@internal.runtime.cgroup_package;

namespace GolibTests;

/// <summary>
/// A linux program's start finds its CPU cgroup by a short way (runtime/linux/cgroup_linux_impl.cs), because Go's own
/// functions are over 200 methods to compile. The short way may leave a file to Go's functions, and must otherwise answer
/// what they answer. So these tests give both the same text: the converted parseCPUCgroup, parseCPUMount and
/// parseV2Limit are the judge, and each row says whether the short way has to answer it itself.
///
/// Linux flavour only: the functions live in runtime/linux (GolibTests.csproj excludes this file under every other
/// $(GoTargetOS)).
/// </summary>
[TestClass]
public class StartUpCgroupTests
{
    private const string V1Mounts =
        "23 1 0:22 / / rw,relatime - ext4 /dev/root rw\n" +
        "42 23 0:29 / /sys/fs/cgroup rw,relatime - tmpfs tmpfs rw,mode=755\n" +
        "44 42 0:31 / /sys/fs/cgroup/cpuacct rw,relatime - cgroup cgroup rw,cpuacct\n" +
        "43 42 0:30 / /sys/fs/cgroup/cpu rw,relatime shared:9 master:1 - cgroup cgroup rw,cpu,x\n" +
        "52 42 0:39 / /sys/fs/cgroup/unified rw,relatime - cgroup2 cgroup2 rw\n";

    private const string V2Mounts =
        "23 1 0:22 / / rw,relatime - overlay overlay rw,lowerdir=/a:/b\n" +
        "30 23 0:26 / /sys/fs/cgroup rw,nosuid shared:4 - cgroup2 cgroup2 rw,nsdelegate\n";

    private const string Below = "30 23 0:26 /docker/7f /sys/fs/cgroup ro - cgroup2 cgroup rw\n";
    private const string Namespace = "31 23 0:4 net:[4026531840] /run/netns/a rw - nsfs nsfs rw\n";

    // The text of /proc/self/cgroup, that of /proc/self/mountinfo, and whether the short way answers.
    private static IEnumerable<(string name, string cgroup, string mounts, bool answers)> Rows()
    {
        yield return ("v2", "0::/a/b\n", V2Mounts, true);
        yield return ("v2 at the root", "0::/\n", V2Mounts, true);
        yield return ("v2 below the mount's root", "0::/docker/7f/x\n", Below, true);
        yield return ("v2 at the mount's root", "0::/docker/7f\n", Below, true);
        yield return ("v2 beside the mount's root", "0::/docker/7fa\n", Below, true);
        yield return ("v2, the second mount reaches it", "0::/docker/7fa\n", Below + V2Mounts, true);
        yield return ("v2 outside the namespace", "0::/../x\n", V2Mounts, true);
        yield return ("v2 at /..", "0::/..\n", V2Mounts, true);
        yield return ("v2 in a directory that begins with ..", "0::/..x\n", V2Mounts, true);
        yield return ("v2 without a mount", "0::/a\n", V1Mounts.Replace("cgroup2", "tmpfs"), true);
        yield return ("v1", "9:pids:/p\n1:cpu,cpuacct:/a\n0::/u\n", V1Mounts, true);
        yield return ("v1 after v2", "0::/u\n1:cpuacct,cpu:/a\n", V1Mounts, true);
        yield return ("v2 beside v1 without cpu", "3:cpuset:/s\n2:cpuacct:/t\n0::/u\n", V1Mounts, true);
        yield return ("v1 without cpu, no v2", "3:cpuset:/s\n2:cpuacct:/t\n", V1Mounts, true);
        yield return ("v1 with a colon in the path", "1:cpu:/a:b\n", V1Mounts, true);
        yield return ("a named v1 hierarchy", "1:name=systemd:/a\n1:cpu:/b\n", V1Mounts, true);
        yield return ("a namespace mount after the match", "0::/a\n", V2Mounts + Namespace, true);
        yield return ("a namespace mount before the match", "0::/a\n", Namespace + V2Mounts, false);
        yield return ("an escape in another mount", "0::/a\n", "9 1 0:3 / /mnt/a\\040b rw - ext4 /dev/x rw\n" + V2Mounts, true);
        yield return ("an escape in the mount point", "0::/a\n", V2Mounts.Replace("/sys/fs/cgroup", "/sys/c\\040g"), false);
        yield return ("an escape in the mount's root", "0::/a b/c\n", Below.Replace("/docker/7f", "/a\\040b"), false);
        yield return ("an empty cgroup file", "", V2Mounts, true);
        yield return ("no slash", "0::a\n", V2Mounts, false);
        yield return ("no colon", "junk\n", V2Mounts, false);
        yield return ("one colon", "0:/a\n", V2Mounts, false);
        yield return ("no last newline", "0::/a", V2Mounts, false);
        yield return ("a short mount line", "0::/a\n", "junk\n" + V2Mounts, false);
        yield return ("a mount line without its separator", "0::/a\n", "9 1 0:3 / /mnt rw ext4 /dev/x rw\n" + V2Mounts, false);
        yield return ("a path of 4096 bytes", "0::/" + new string('a', 4095) + "\n", V2Mounts, false);
        yield return ("a path that fits", "0::/" + new string('a', 4000) + "\n", V2Mounts, true);
    }

    [TestMethod]
    public void TheShortWayFindsTheCgroupGoFinds()
    {
        foreach ((string name, string cgroupText, string mounts, bool answers) in Rows())
        {
            string got = Short(cgroupText, mounts);

            Assert.AreEqual(answers, got != Left, $"{name}: whether the short way answers");

            if (answers)
                Assert.AreEqual(Judge(cgroupText, mounts), got, name);
        }
    }

    // Files put together from good and bad parts. The short way may leave any of them; what it answers is held to Go's.
    [TestMethod]
    public void TheShortWayAgreesWithGoOnGeneratedFiles()
    {
        string[] paths = ["/", "/a", "/a/b", "/ab", "/..", "/../x", "/a/../b", "/..a", "", "a", "/a b"];
        string[] ids = ["0", "1", "12", "00", ""];
        string[] controllers = ["", "cpu", "cpuset", "cpuacct,cpu", "cpu,cpuacct", ",cpu", "cpu,", "name=cpu", "cpux"];
        string[] roots = ["/", "/a", "/a/b", "/ab", "/..", "/../x", "net:[1]", "/a\\040b", ""];
        string[] points = ["/m", "/m/n", "/", "/m\\011", ""];
        string[] options = ["rw", "rw shared:1", "rw shared:1 master:2", "", "-", "rw -"];
        string[] kinds = ["cgroup", "cgroup2", "tmpfs", "cgroup2x", ""];
        string[] supers = ["rw,cpu", "rw,cpuset", "cpu", "rw", "", "rw,cpu,cpuacct"];

        Random random = new(20261223);
        string Pick(string[] of) => of[random.Next(3) == 0 ? random.Next(of.Length) : random.Next(Math.Min(3, of.Length))];

        int answered = 0, found = 0;

        for (int i = 0; i < 20000; i++)
        {
            StringBuilder cgroupText = new(), mounts = new();

            for (int n = random.Next(1, 4); n > 0; n--)
                cgroupText.Append($"{Pick(ids)}:{Pick(controllers)}:{Pick(paths)}\n");

            for (int n = random.Next(1, 5); n > 0; n--)
                mounts.Append($"3{n} 1 0:{n} {Pick(roots)} {Pick(points)} {Pick(options)} - {Pick(kinds)} src {Pick(supers)}\n");

            string got = Short(cgroupText.ToString(), mounts.ToString());

            if (got == Left)
                continue;

            answered++;
            found += got == None ? 0 : 1;
            Assert.AreEqual(Judge(cgroupText.ToString(), mounts.ToString()), got, $"cgroup:\n{cgroupText}mountinfo:\n{mounts}");
        }

        Console.WriteLine($"READING generated files answered = {answered}, with a cgroup = {found}");
        Assert.IsTrue(answered > 5000 && found > 1000, $"answered {answered}, with a cgroup {found}: the files are not a test of the short way");
    }

    [TestMethod]
    [DataRow("max 100000\n", true)]
    [DataRow("50000 100000\n", true)]
    [DataRow("250000 100000\n", true)]
    [DataRow("1 1000000\n", true)]
    [DataRow("999999999999999999 1\n", true)]
    [DataRow("0 100000\n", false)]
    [DataRow("-1 100000\n", false)]
    [DataRow("9223372036854775807 100000\n", false)]
    [DataRow("250000 0\n", false)]
    [DataRow("250000 100000", false)]
    [DataRow("250000\n", false)]
    [DataRow("max\n", false)]
    [DataRow("2x 100000\n", false)]
    [DataRow("2 1 1\n", false)]
    [DataRow("", false)]
    public void TheShortWayReadsTheLimitGoReads(string text, bool answers)
    {
        byte[] bytes = Encoding.ASCII.GetBytes(text);
        double got = runtime_package.GoStartLimitV2(bytes);

        Assert.AreEqual(answers, got >= 0, "whether the short way answers");

        if (!answers)
            return;

        ITuple judge = (ITuple)Go("parseV2Limit").Invoke(null, [new slice<byte>(bytes)])!;

        Assert.IsNull(judge[2], "Go's error");
        Assert.AreEqual((bool)judge[1]! ? (double)(float64)judge[0]! : 0D, got);
    }

    // The whole of it over this host's own files: the start had an answer of its own here, and it is Go's.
    [TestMethod]
    public void TheShortWayGivesThisProcessGosDefault()
    {
        nint got = runtime_package.GoStartProcsProbe();

        Assert.AreNotEqual((nint)0, got, "the short way left this host's files to Go's functions, so every program started here pays for compiling them");
        Assert.AreEqual(runtime_package.GoDefaultGOMAXPROCSProbe(), got);
    }

    private const string Left = "left to Go";
    private const string None = "no cgroup";

    private static string Short(string cgroupText, string mounts)
    {
        byte[] path = new byte[4096];
        int length = runtime_package.GoStartCgroupPath(Encoding.UTF8.GetBytes(cgroupText), Encoding.UTF8.GetBytes(mounts), path, out int version);

        return length < 0 ? Left : length == 0 ? None : $"v{version} {Encoding.UTF8.GetString(path, 0, length)}";
    }

    // FindCPU over text: its two halves, as internal/runtime/cgroup's own tests call them. A file it cannot read is an
    // error other than "no cgroup", and no answer of the short way equals that.
    private static string Judge(string cgroupText, string mounts)
    {
        slice<byte> path = new(new byte[4096]);
        slice<byte> scratch = new(new byte[65536]);

        ITuple first = (ITuple)Go("parseCPUCgroup").Invoke(null, [(nint)0, Reader(cgroupText), path, scratch])!;

        if (first[2] is error err)
            return err.Error() == cgroup.ErrNoCgroup.Error() ? None : $"error {err.Error()}";

        ITuple second = (ITuple)Go("parseCPUMount").Invoke(null, [(nint)0, Reader(mounts), path, path[..(int)(nint)first[0]!], first[1], scratch])!;

        if (second[1] is error err2)
            return err2.Error() == cgroup.ErrNoCgroup.Error() ? None : $"error {err2.Error()}";

        return $"v{first[1]} {Encoding.UTF8.GetString(path.ToArray(), 0, (int)(nint)second[0]!)}";
    }

    private static MethodInfo Go(string name) =>
        typeof(cgroup).GetMethod(name, BindingFlags.Static | BindingFlags.NonPublic) ?? throw new MissingMethodException(name);

    private static Func<nint, slice<byte>, (nint, uintptr)> Reader(string text)
    {
        byte[] bytes = Encoding.UTF8.GetBytes(text);
        int at = 0;

        return (_, into) =>
        {
            int n = Math.Min(bytes.Length - at, (int)into.Length);

            for (int i = 0; i < n; i++)
                into[i] = bytes[at + i];

            at += n;
            return (n, 0);
        };
    }
}
