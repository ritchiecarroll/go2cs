using System;
using System.Diagnostics;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Text.RegularExpressions;
using System.Threading.Tasks;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// `Ꮡ(rvalue)` must not keep the value it boxed alive (1.26.10.2, the sibling of HeapInitRootingTests; COORD ruled it
// in-hop).
//
// THE DEFECT. Go's `&T{...}` converts to `Ꮡ(new T(...))`, and golib's one-argument Ꮡ took `in T`. For an rvalue
// argument the compiler spills the value into a hidden local of the CALLER and passes its address. That local is
// never cleared, and once its address is taken the JIT reports it live for the caller's whole frame unless Ꮡ is
// inlined. The dump of crypto/internal/fips140cache's hung TestCache showed one such spill, `Ꮡ(new value())` at
// [rsp+0x288] passed by `lea`. There `value`'s field was nil, but a struct whose fields hold references keeps
// them alive the same way after the box's copy drops them. Ꮡ never aliases its argument: it always copies into a new
// box, so taking the value by value changes no meaning.
//
// THE GUARDS, as for heap:
//   - the caller's IL: a frame whose only T value is the rvalue it boxes declares no local of type T;
//   - Ꮡ's own IL clears its parameter once the box holds the value (`ldarga.s 0; initobj`). Inlined into a large
//     frame, that parameter is a caller slot, and the box constructor takes it `in`;
//   - reachability, a reference T, measured only under DOTNET_JitNoInline=1 (Ꮡ not inlined), inconclusive
//     otherwise. A struct T's reachability cannot be measured there: with nothing inlined, the struct's own
//     constructor temp roots its fields in every shape (a post-hop finding), so the IL guard covers it.
[TestClass]
public class AddressOfRvalueRootingTests
{
    // A struct as the converter emits one for a Go struct literal: a positional constructor (`new pair(v, 1)`).
    private struct Holder
    {
        public ж<long>? p;
        public nint n;

        public Holder(ж<long>? p, nint n)
        {
            this.p = p;
            this.n = n;
        }
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static ж<long> NewKey() => new StandardBox<long>(1L);

    private static bool Dies(WeakReference weak)
    {
        for (int i = 0; i < 10; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
            GC.Collect();

            if (!weak.IsAlive)
                return true;
        }

        return false;
    }

    // `p := &k` over an rvalue of reference type: Ꮡ(newKey()).
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static bool ReferenceRvalueBoxed()
    {
        ж<ж<long>> box = Ꮡ(NewKey());
        WeakReference weak = new(box.ValueSlot);
        box.ValueSlot = default!;
        bool dies = Dies(weak);
        GC.KeepAlive(box);
        return dies;
    }

    // The control: the same box, filled through the slot, with no rvalue argument to spill.
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static bool ReferenceSlotFilled()
    {
        ж<ж<long>> box = Ꮡ<ж<long>>(default!);
        box.ValueSlot = NewKey();
        WeakReference weak = new(box.ValueSlot);
        box.ValueSlot = default!;
        bool dies = Dies(weak);
        GC.KeepAlive(box);
        return dies;
    }

    // `p := &S{p: obj}`: Ꮡ(new S(obj, 1)).
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static bool StructRvalueBoxed()
    {
        ж<Holder> box = Ꮡ(new Holder(NewKey(), 1));
        WeakReference weak = new(box.ValueSlot.p);
        box.ValueSlot.p = default;
        bool dies = Dies(weak);
        GC.KeepAlive(box);
        return dies;
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static WeakReference StorageOf(ж<array<byte>> box) => new(box.ValueSlot.Source);

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void Drop(ж<array<byte>> box) => box.ValueSlot = default;

    // `x := new([N]byte)`: Ꮡ(new array<byte>(N)). The array's header is a struct of 16 bytes over its storage, and Windows x64 passes
    // it by the address of a copy in this frame, which the JIT reports live until the method returns.
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static bool ArrayRvalueBoxed()
    {
        ж<array<byte>> box = Ꮡ(new array<byte>(100_000));
        WeakReference weak = StorageOf(box);
        Drop(box);
        bool dies = Dies(weak);
        GC.KeepAlive(box);
        return dies;
    }

    // An escaping variable: heap(new array<byte>(N), out var Ꮡx).
    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.AggressiveOptimization)]
    private static bool ArrayRvalueEscapes()
    {
        heap(new array<byte>(100_000), out ж<array<byte>> box);
        WeakReference weak = StorageOf(box);
        Drop(box);
        bool dies = Dies(weak);
        GC.KeepAlive(box);
        return dies;
    }

    // Red on Windows until 2026-12-28 (J512, Go's TestUserArenaClearsPointerBits): Ꮡ cleared its parameter by a store that the JIT
    // dropped, since nothing read the parameter after it. Green on Linux either way, where the header comes in registers. The JIT
    // drops it in optimized code alone, and Ꮡ is not optimized at its first call unless tiered compilation is off, whatever its
    // caller is: so the test runs in a child process with DOTNET_TieredCompilation=0, as Go's runtime tests do.
    [TestMethod]
    public void ABoxedArrayRvalueLeavesNothingInItsCallersFrame()
    {
        if (typeof(AddressOfRvalueRootingTests).Assembly.GetCustomAttribute<DebuggableAttribute>() is { IsJITOptimizerDisabled: true })
            Assert.Inconclusive("a Debug build keeps every temporary of a frame: run GolibTests with -c Release");

        if (!JitMode.OptimizedFromFirstCall())
        {
            RunOptimized(nameof(ABoxedArrayRvalueLeavesNothingInItsCallersFrame));
            return;
        }

        Assert.IsTrue(ArrayRvalueBoxed(), "the storage of the array that Ꮡ boxed is held by the frame of its caller");
        Assert.IsTrue(ArrayRvalueEscapes(), "the storage of the array that heap boxed is held by the frame of its caller");
    }

    // Runs one test of this class in a child process that compiles every method optimized from its first call.
    private static void RunOptimized(string test)
    {
        ProcessStartInfo start = new("dotnet", ["test", typeof(AddressOfRvalueRootingTests).Assembly.Location, "--filter",
            $"FullyQualifiedName={typeof(AddressOfRvalueRootingTests).FullName}.{test}"])
        {
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false
        };

        start.Environment["DOTNET_TieredCompilation"] = "0";

        using Process process = Process.Start(start)!;
        Task<string> stdout = process.StandardOutput.ReadToEndAsync();
        Task<string> stderr = process.StandardError.ReadToEndAsync();

        if (!process.WaitForExit(180_000))
        {
            process.Kill(entireProcessTree: true);
            Assert.Fail("the optimized child did not finish in 180 s");
        }

        string output = stdout.Result + stderr.Result;
        Assert.AreEqual(0, process.ExitCode, $"optimized child:\n{output}");

        // A child that skipped the test, or found none, has shown nothing.
        Match passed = Regex.Match(output, @"Passed:\s+(\d+)");
        Assert.IsTrue(passed.Success && passed.Groups[1].Value == "1", $"the optimized child did not pass one test:\n{output}");
    }

    // What Ꮡ does where the platform passes the value by the address of the caller's copy, on every platform.
    [TestMethod]
    public void BoxingByReferenceClearsTheCallersCopy()
    {
        Holder value = new(NewKey(), 7);
        ж<Holder> box = BoxAndClear(ref value);

        Assert.AreEqual(1L, box.ValueSlot.p!.Value);
        Assert.AreEqual((nint)7, box.ValueSlot.n);
        Assert.IsNull(value.p);
        Assert.AreEqual((nint)0, value.n);
    }

    private static Type[] LocalTypes(string frame) =>
        typeof(AddressOfRvalueRootingTests).GetMethod(frame, BindingFlags.NonPublic | BindingFlags.Static)!
            .GetMethodBody()!.LocalVariables.Select(local => local.LocalType).ToArray();

    [TestMethod]
    [DataRow(nameof(ReferenceRvalueBoxed), typeof(ж<long>))]
    [DataRow(nameof(StructRvalueBoxed), typeof(Holder))]
    public void BoxingAnRvalueSpillsNoLocalOfItsType(string frame, Type boxed)
    {
        // Compile-time, so no JIT decision can hide it: the frame's only value of the boxed type is the rvalue
        // argument, so any local of that type is the compiler's spill of it, the slot that roots it.
        Type[] locals = LocalTypes(frame);

        Assert.IsFalse(locals.Contains(boxed),
            $"{frame} declares [{string.Join(", ", locals.Select(type => type.Name))}]: boxing an rvalue spilled a " +
            $"{boxed.Name} local, so Ꮡ's one-argument parameter is taking an address (`in`)");
    }

    [TestMethod]
    public void AddressOfClearsItsParameterOnceTheBoxHoldsTheValue()
    {
        // `target = default!` over a generic T compiles to `ldarga.s 0; initobj !!T` (0F 00 FE 15).
        MethodInfo addressOf = typeof(builtin).GetMethods(BindingFlags.Public | BindingFlags.Static)
            .Single(method => method.Name == "Ꮡ" && method.IsGenericMethodDefinition && method.GetParameters().Length == 1);
        byte[] il = addressOf.GetMethodBody()!.GetILAsByteArray()!;

        bool clearsTarget = Enumerable.Range(0, il.Length - 3)
            .Any(i => il[i] == 0x0F && il[i + 1] == 0x00 && il[i + 2] == 0xFE && il[i + 3] == 0x15);

        Assert.IsTrue(clearsTarget,
            $"Ꮡ<T>(T) leaves its parameter holding the boxed value ({il.Length} IL bytes, no `ldarga.s 0; initobj`): " +
            "inlined into a large frame, that parameter is a caller slot the box constructor takes by address");
    }

    [TestMethod]
    public void ABoxedReferenceRvalueIsCollectedOnceTheBoxIsCleared()
    {
        if (Environment.GetEnvironmentVariable("DOTNET_JitNoInline") != "1")
            Assert.Inconclusive("measures the caller-spill condition, Ꮡ NOT inlined at full optimization: run GolibTests " +
                "-c Release with DOTNET_JitNoInline=1 (in a small frame Ꮡ inlines, and the spill is undone)");

        if (!ReferenceSlotFilled())
            Assert.Inconclusive("POSITIVE CONTROL: the slot-filled box's value did not die either, so this run cannot observe a collection");

        Assert.IsTrue(ReferenceRvalueBoxed(),
            "`Ꮡ(rvalue)` kept the boxed value alive after the box was cleared: Ꮡ's one-argument overload must take " +
            "its value without an address, or the call site roots it for the whole frame");
    }
}
