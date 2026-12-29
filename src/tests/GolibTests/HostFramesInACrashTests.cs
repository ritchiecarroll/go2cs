using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// J564: a C# program that calls converted Go has frames of its own on the stack of a panic nobody recovered, and the
// crash report left them out, so it said what went wrong and not where. They print now, in the form Go gives a frame
// whose arguments it cannot show, `Namespace.Type.Method(...)`, with the C# file and line beneath and no ` +0x`.
// This class is such a program: it is in no namespace go2cs writes into. The traceback is read through the seam
// CrashReportTests reads it through, runtime's own renderer.
[TestClass]
public class HostFramesInACrashTests
{
    private const string Scope = "GolibTests.HostFramesInACrashTests.";

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static nint Deep()
    {
        slice<nint> xs = new slice<nint>(1);

        return xs[3]; // HOST-DEEP
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static nint Middle()
    {
        return Deep() + 1; // HOST-MIDDLE
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static nint Outer()
    {
        return Middle() + 1; // HOST-OUTER
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static nint CallsGo()
    {
        return hostframeprobe_package.At(new slice<nint>(1), 3) + 1; // HOST-CALLS-GO
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static void CallsEach()
    {
        hostframeprobe_package.Each(new slice<nint>(2), static _ => Deep()); // HOST-CALLS-EACH
    }

    [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
    private static void ThroughDotNet()
    {
        Array.ForEach(new nint[1], static _ => Deep()); // HOST-THROUGH-DOTNET
    }

    private static class Nested<T>
    {
        [MethodImpl(MethodImplOptions.NoInlining | MethodImplOptions.NoOptimization)]
        internal static nint Fail()
        {
            return Deep() + 1; // HOST-NESTED
        }
    }

    private readonly record struct Frame(string Name, bool Elided, string File, int Line, string Position);

    // The frames of the report for the panic body raises, as the crash would print them.
    private static List<Frame> CrashFramesOf(Action body) => CrashFramesOf(body, out _);

    private static List<Frame> CrashFramesOf(Action body, out Exception thrown)
    {
        Exception escaped = null;

        try
        {
            body();
        }
        catch (Exception ex)
        {
            escaped = ex;
        }

        Assert.IsNotNull(escaped, "the panic must escape");
        Assert.IsTrue(CrashReport.TryUnwrapPanic(escaped, out PanicException panic, out thrown), "the escape must be a panic");

        string traceback = runtime_package.GoCrashTraceback(panic, thrown);
        string[] lines = traceback.Split('\n', StringSplitOptions.RemoveEmptyEntries);

        Assert.AreEqual("goroutine 1 [running]:", lines[0], traceback);

        List<Frame> frames = [];

        for (int i = 1; i < lines.Length; i++)
        {
            string line = lines[i];

            Assert.IsFalse(line.StartsWith('\t'), $"a position with no frame above it: {traceback}");

            int open = line.IndexOf('(');
            string position = i + 1 < lines.Length && lines[i + 1].StartsWith('\t') ? lines[++i] : string.Empty;
            int colon = position.LastIndexOf(':');
            int end = position.IndexOf(' ', colon < 0 ? 0 : colon);
            string number = colon < 0 ? string.Empty : end < 0 ? position[(colon + 1)..] : position[(colon + 1)..end];

            frames.Add(new Frame(line[..open], line[open..] == "(...)", colon < 0 ? string.Empty : position[1..colon],
                int.TryParse(number, out int parsed) ? parsed : 0, position));
        }

        return frames;
    }

    // A C# frame prints as `Name(...)`, and beneath it the file this class is in and the line that carries the marker.
    private static void AssertHostFrame(Frame frame, string name, string marker)
    {
        Assert.AreEqual(Scope + name, frame.Name);
        Assert.IsTrue(frame.Elided, $"{frame.Name} must print as Go prints a frame with no arguments to show, `(...)`");
        Assert.IsFalse(frame.Position.Contains(" +0x"), $"a C# frame has no offset: {frame.Position}");
        StringAssert.EndsWith(frame.File, "HostFramesInACrashTests.cs");
        Assert.IsTrue(File.Exists(frame.File), $"the symbols name a file that is not there: {frame.File}");

        string[] source = File.ReadAllLines(frame.File);

        Assert.IsTrue(frame.Line >= 1 && frame.Line <= source.Length, $"{frame.Name}: line {frame.Line}");
        StringAssert.Contains(source[frame.Line - 1], marker, $"{frame.Name} at line {frame.Line}");
    }

    // C5's program: an index out of range in the program's own method, three calls deep. Nothing printed but the head.
    [TestMethod]
    public void AnIndexOutOfRangeInCSharpPrintsEveryCSharpFrameWithItsFileAndLine()
    {
        List<Frame> frames = CrashFramesOf(static () => Outer());

        Assert.IsTrue(frames.Count >= 3, $"read {frames.Count} frames");
        AssertHostFrame(frames[0], "Deep", "HOST-DEEP");
        AssertHostFrame(frames[1], "Middle", "HOST-MIDDLE");
        AssertHostFrame(frames[2], "Outer", "HOST-OUTER");
    }

    // The panic is Go's own: its frame first, as it always printed, then the C# that called it.
    [TestMethod]
    public void APanicInGoPrintsTheGoFrameAndThenTheCSharpThatCalledIt()
    {
        List<Frame> frames = CrashFramesOf(static () => CallsGo());

        Assert.IsTrue(frames.Count >= 2, $"read {frames.Count} frames");
        Assert.AreEqual("hostframeprobe.At", frames[0].Name);
        Assert.IsFalse(frames[0].Elided, "a Go frame prints as it did, `()`");
        AssertHostFrame(frames[1], "CallsGo", "HOST-CALLS-GO");
    }

    // Go calls back into C#: the C# above the Go frame and the C# below it both print, in stack order.
    [TestMethod]
    public void ACallbackFromGoPrintsTheCSharpOnBothSidesOfTheGoFrame()
    {
        List<Frame> frames = CrashFramesOf(static () => CallsEach());

        Assert.IsTrue(frames.Count >= 4, $"read {frames.Count} frames");
        AssertHostFrame(frames[0], "Deep", "HOST-DEEP");

        // The lambda keeps the name .NET gives it; it is on CallsEach's line.
        StringAssert.StartsWith(frames[1].Name, Scope);
        StringAssert.Contains(frames[1].Name, "<CallsEach>");
        Assert.IsTrue(frames[1].Elided);
        Assert.AreEqual("hostframeprobe.Each", frames[2].Name);
        Assert.IsFalse(frames[2].Elided);
        AssertHostFrame(frames[3], "CallsEach", "HOST-CALLS-EACH");
    }

    // A nested type's method carries every enclosing type, and a generic type its arity, as .NET names them.
    [TestMethod]
    public void ANestedGenericTypesMethodIsNamedWithItsEnclosingTypes()
    {
        List<Frame> frames = CrashFramesOf(static () => Nested<int>.Fail());

        AssertHostFrame(frames[0], "Deep", "HOST-DEEP");
        AssertHostFrame(frames[1], "Nested`1.Fail", "HOST-NESTED");
    }

    // .NET's own frames and golib's stay out. The control first: the slice's indexer, which is golib's, raised the panic,
    // and Array.ForEach, which is .NET's, called the lambda, so both are on the stack the report is made from.
    [TestMethod]
    public void FramesOfDotNetAndOfGolibStayOut()
    {
        List<Frame> frames = CrashFramesOf(static () => ThroughDotNet(), out Exception thrown);
        bool dotNet = false, golib = false;

        foreach (StackFrame raw in new StackTrace(thrown, fNeedFileInfo: false).GetFrames())
        {
            Type declaring = raw.GetMethod()?.DeclaringType;

            dotNet |= declaring == typeof(Array);
            golib |= declaring?.Assembly == typeof(CrashReport).Assembly;
        }

        Assert.IsTrue(dotNet, "the control: a frame of .NET's must be on the stack");
        Assert.IsTrue(golib, "the control: a frame of golib's must be on the stack");

        foreach (Frame frame in frames)
            StringAssert.StartsWith(frame.Name, Scope, "a frame that is not this program's C#");

        AssertHostFrame(frames[0], "Deep", "HOST-DEEP");
        StringAssert.Contains(frames[1].Name, "<ThroughDotNet>");
        AssertHostFrame(frames[2], "ThroughDotNet", "HOST-THROUGH-DOTNET");
    }

    // Only the crash report asks: runtime.Stack, which debug.Stack and a test's failure output read, prints Go's frames
    // alone, as it did.
    [TestMethod]
    public void RuntimeStackStillPrintsGoFramesAlone()
    {
        string stack = tracebackprobe_package.StackText();

        StringAssert.Contains(stack, "tracebackprobe.StackText");
        Assert.IsFalse(stack.Contains("GolibTests."), stack);
    }
}
