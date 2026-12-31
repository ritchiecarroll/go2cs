using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using static go.runtime_package;

namespace GolibTests;

/// <summary>
/// Guards the linux bootstrap constants (increment 7 of the runtime row): physPageSize is the OS page
/// size Go's osinit path would have read from AT_PAGESZ, and physHugePageSize is the transparent
/// huge page size parsed exactly as getHugePageSize parses the sysfs file — read here a SECOND way so
/// the arm is a derivation, not a restatement. Linux only: the fields are the linux flavour's.
/// </summary>
[TestClass]
public class RuntimeBootstrapConstantsTests
{
    private static bool OnLinux => OperatingSystem.IsLinux();

    [TestMethod]
    public void PhysPageSizeIsTheSystemPageSize()
    {
        if (!OnLinux) Assert.Inconclusive("the constants are the linux flavour's");
        (nuint pageSize, nuint _) = GoBootstrapConstants();
        Assert.AreEqual((nuint)Environment.SystemPageSize, pageSize, "sysconf(_SC_PAGESIZE) is AT_PAGESZ");
        Assert.IsTrue(pageSize >= 4096, "mallocinit's minPhysPageSize");
        Assert.AreEqual((nuint)0, pageSize & (pageSize - 1), "a power of two");
    }

    [TestMethod]
    public void PhysHugePageSizeIsTheSysfsValueUnderGosParse()
    {
        if (!OnLinux) Assert.Inconclusive("the constants are the linux flavour's");
        (nuint _, nuint hugePageSize) = GoBootstrapConstants();

        // The second derivation: the file, read and parsed independently of the runtime's own read.
        const string path = "/sys/kernel/mm/transparent_hugepage/hpage_pmd_size";
        nuint expected = 0;

        if (File.Exists(path))
        {
            string text = File.ReadAllText(path).Trim();
            if (ulong.TryParse(text, out ulong value) && value != 0 && (value & (value - 1)) == 0)
                expected = (nuint)value;
        }

        Assert.AreEqual(expected, hugePageSize, "the runtime holds what the file says, or 0 when it cannot be read");
        Assert.AreEqual((nuint)0, hugePageSize & (hugePageSize - 1), "zero or a power of two — mallocinit's own check");
    }

    // runtime.getAuxv, which golang.org/x/sys pulls: tag and value in turn, without the AT_NULL pair that ends the vector.
    [TestMethod]
    public void TheAuxiliaryVectorIsTheKernels()
    {
        if (!OnLinux) Assert.Inconclusive("the vector is the linux flavour's");
        slice<uintptr> vector = GoLinknameGetAuxv();

        Assert.IsTrue(len(vector) > 0 && len(vector) % 2 == 0, $"pairs, got {len(vector)} words");

        nuint? pageSize = null;

        for (nint i = 0; i < len(vector); i += 2)
        {
            Assert.AreNotEqual((nuint)0, (nuint)vector[i], "AT_NULL ends the vector and is not in it");
            if ((nuint)vector[i] == 6) pageSize = vector[i + 1]; // AT_PAGESZ
        }

        Assert.AreEqual((nuint)Environment.SystemPageSize, pageSize, "AT_PAGESZ");
    }

    [TestMethod]
    public void TheAuxiliaryVectorIsReadWithoutTheKernelsFile()
    {
        if (!OnLinux) Assert.Inconclusive("the auxiliary vector is the linux flavour's");

        // Issue 106: a program with file capabilities cannot read /proc/self/auxv. libc has the same values.
        Dictionary<nuint, nuint> file = Pairs(GoReadAuxv("/proc/self/auxv"));
        Dictionary<nuint, nuint> libc = Pairs(GoReadAuxv("/proc/self/no-such-file"));

        Assert.AreEqual((nuint)Environment.SystemPageSize, file[6], "AT_PAGESZ from the file");
        Assert.IsTrue(file.ContainsKey(16) && file.ContainsKey(23), "AT_HWCAP and AT_SECURE from the file");

        foreach ((nuint tag, nuint value) in file)
        {
            // getauxval knows no tag 1 (AT_IGNORE), and this program asks for none past 63.
            if (tag is > 1 and < 64)
                Assert.AreEqual(value, libc.TryGetValue(tag, out nuint asked) ? asked : (nuint?)null, $"tag {tag} from libc");
        }

        Assert.IsTrue(libc.Keys.All(file.ContainsKey), "libc answers no tag that the kernel did not give");

        static Dictionary<nuint, nuint> Pairs(nuint[] vector) =>
            vector.Chunk(2).ToDictionary(pair => pair[0], pair => pair[1]);
    }

    [TestMethod]
    public void TheParseIsGetHugePageSizes()
    {
        Assert.AreEqual((nuint)2097152, GoParseHugePageSize("2097152\n"), "leading digits, newline ignored");
        Assert.AreEqual((nuint)0, GoParseHugePageSize(""), "an empty read answers 0");
        Assert.AreEqual((nuint)0, GoParseHugePageSize("abc"), "no digits answers 0");
        Assert.AreEqual((nuint)0, GoParseHugePageSize("3000000"), "a non-power-of-two answers 0, as Go's `v&(v-1) != 0` does");
        Assert.AreEqual((nuint)4096, GoParseHugePageSize("4096 bytes"), "Go stops at the first non-digit");
    }
}
