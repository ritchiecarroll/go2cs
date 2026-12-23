using System;
using System.Runtime;
using System.Runtime.CompilerServices;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// What a program pays before <c>main</c> is mostly compilation: a converted program compiles its golib generics once per
/// type argument, and the runtime package takes the address of many fields of many structs while it starts. A method that
/// each (struct, field type) pair compiles is therefore paid some twenty times by every program, "hello" included. The
/// count of compiled methods does not swing with the load of the host, so it is what these tests hold.
/// </summary>
[TestClass]
public class StartUpMethodCountTests
{
    private struct WarmField { public nint n; }
    private struct Warm
    {
        public WarmField F;
        internal static ref WarmField ᏑF(ref Warm s) => ref s.F;
        internal static readonly FieldRefFunc<Warm, WarmField> ᏑF‿ = ᏑF;
    }

    private struct MeasuredField { public nint n; }
    private struct Measured
    {
        public MeasuredField F;
        internal static ref MeasuredField ᏑF(ref Measured s) => ref s.F;
        internal static readonly FieldRefFunc<Measured, MeasuredField> ᏑF‿ = ᏑF;
    }

    // The first `&p.f` of a struct, and a store through it. It took 28 methods before the wrapper table lost its lambda and
    // an empty view slot its search, and takes 23 since (linux/amd64, .NET 10). The bound leaves two for another platform.
    private const int FieldPointerMethods = 25;

    [TestMethod]
    public void TheFirstFieldPointerOfAStructCompilesNoMoreThanItNeeds()
    {
        if (!RuntimeFeature.IsDynamicCodeCompiled)
            Assert.Inconclusive("nothing is compiled at run time here");

        // The same path over other types, so that only what is instantiated per (struct, field type) is counted.
        ж<Warm> warm = new StandardBox<Warm>(new Warm());
        warm.of(Warm.ᏑF‿).Value.n = 1;

        ж<Measured> box = new StandardBox<Measured>(new Measured());
        FieldRefFunc<Measured, MeasuredField> token = Measured.ᏑF‿;

        long before = JitInfo.GetCompiledMethodCount(currentThread: true);
        ж<MeasuredField> field = box.of(token);
        field.Value.n = 2;
        long compiled = JitInfo.GetCompiledMethodCount(currentThread: true) - before;

        Console.WriteLine($"READING methods compiled for the first field pointer of a struct = {compiled}");
        Assert.AreEqual((nint)2, box.Value.F.n, "the store through the field pointer");
        Assert.IsTrue(compiled <= FieldPointerMethods, $"the first field pointer of a struct compiled {compiled} methods, not at most {FieldPointerMethods}");
    }

    /// <summary>
    /// On linux Go's reader of the CPU cgroup, with all it reaches, is some 200 methods to compile. The start leaves it to
    /// the first reader of the limit where .NET's own count says that no limit applies.
    /// </summary>
    [TestMethod]
    public void TheStartLeavesTheCpuCgroupToItsFirstReader()
    {
        if (!OperatingSystem.IsLinux())
            Assert.Inconclusive("only linux has a CPU cgroup");

        string godebug = Environment.GetEnvironmentVariable("GODEBUG") ?? "";

        if (Environment.ProcessorCount != runtime_package.NumCPU() || Environment.GetEnvironmentVariable("DOTNET_PROCESSOR_COUNT") is not null ||
            godebug.Contains("maxprocs", StringComparison.Ordinal))
            Assert.Inconclusive($".NET counts {Environment.ProcessorCount} CPUs of {runtime_package.NumCPU()}, or a setting asks for the cgroup: the start reads it here");

        Assert.IsTrue(runtime_package.GoCpuCgroupLeftUnreadAtStart, "the start opened the CPU cgroup, though no limit applies");
    }
}
