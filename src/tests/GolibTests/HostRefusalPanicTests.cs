// HostRefusalPanicTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Runtime.CompilerServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

// Go programs recover from what they call: a server's handler, a plugin, a test. A NotSupportedException of .NET (Native AOT
// without code for a type made at run time, an operation this system lacks) passed every recover and ended the program.
// RuntimeErrorPanic.TryAsPanic now makes it a panic that says what is missing. Behavioral row RecoverHostRefusal runs the
// same through converted code.
[TestClass]
public class HostRefusalPanicTests
{
    private struct Alike { public int A; public long B; }
    private struct NotAlike { public object A; public long B; }

    private static class Unsupported
    {
        public static readonly int Value = Raise(new PlatformNotSupportedException("inside an initializer"));
    }

    private static class Outer
    {
        public static readonly int Value = Unsupported.Value;
    }

    private static class Refused
    {
        public static readonly int Value = Raise(panic("a named refusal"));
    }

    private static class Broken
    {
        public static readonly int Value = Raise(new InvalidOperationException("go2cs is broken"));
    }

    // A converted package's class: package variables are its static fields.
    private static class host_package
    {
        public static readonly int Value = Raise(panic("a package's initialization"));
    }

    private static class unsupported_package
    {
        public static readonly int Value = Raise(new NotSupportedException("no code for a package variable"));
    }

    // An error value whose copy, which a type assertion takes, is refused.
    private struct Uncopyable : error, IGoValueClone
    {
        public array<nint> Data;

        public @string Error() => "uncopyable"u8;

        object ICloneable.Clone() => throw new PanicException("go2cs: no copy of this value");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static int Raise(Exception ex) => throw ex;

    // What a deferred recover() returns, or the exception that passed it.
    private static object? Recovered(Action body)
    {
        object? value = null;
        GoFrame frame = default;

        try
        {
            frame.Push(() => value = recover());
            body();
        }
        catch (Exception ex) when (GoFrame.IsPanic(ex, out PanicException? panic))
        {
            GoFrame.Capture(panic);
        }
        finally
        {
            frame.Run();
        }

        return value;
    }

    private static string Text(Action body)
    {
        object? value = Recovered(body);
        Assert.IsInstanceOfType(value, typeof(@string), "the recovered value is a Go string");
        return ((@string)value!).ToString();
    }

    [TestMethod]
    public void ADotNetRefusalIsRecoveredWithItsReason()
    {
        Assert.AreEqual("go2cs: .NET does not support this operation: no seek", Text(() => Raise(new NotSupportedException("no seek"))));
        Assert.AreEqual("go2cs: .NET does not support this operation on this system: no fork", Text(() => Raise(new PlatformNotSupportedException("no fork"))));

        // A sentence of golib's own is kept as it is.
        Assert.AreEqual("go2cs: no code for f", Text(() => Raise(new NotSupportedException("go2cs: no code for f"))));

        // A real one, raised by .NET itself.
        StringAssert.StartsWith(Text(() => new MemoryStream([]).SetLength(8)), "go2cs: .NET does not support this operation: ");
    }

    [TestMethod]
    public void AReflectionRefusalUnderNativeAotNamesTheMissingCode()
    {
        const string Expected = "go2cs: this Native AOT program holds no compiled code for the types this operation needs: 'f' is missing native code";

        Assert.AreEqual("go2cs: .NET does not support this operation: 'f' is missing native code", Text(() => Raise(new ReflectionRefusal())));

        go.golib.TypeExtensions.DynamicCodeSupportedOverride = false;

        try
        {
            Assert.AreEqual(Expected, Text(() => Raise(new ReflectionRefusal())));

            // Not from reflection: an operation of the program's own.
            Assert.AreEqual("go2cs: .NET does not support this operation: no seek", Text(() => Raise(new NotSupportedException("no seek"))));
        }
        finally
        {
            go.golib.TypeExtensions.DynamicCodeSupportedOverride = null;
        }
    }

    // Native AOT's own refusal: its innermost frame is reflection's.
    private sealed class ReflectionRefusal() : NotSupportedException("'f' is missing native code")
    {
        public override string StackTrace => "   at System.Reflection.Runtime.TypeInfos.RuntimeTypeInfo.get_TypeHandle()\n   at go.main_package.f()";
    }

    [TestMethod]
    public void ARefusalInsideAnInitializerIsRecoveredEveryTime()
    {
        // .NET stores the first failure and raises it at every later use of the type.
        for (int i = 0; i < 3; i++)
        {
            Assert.AreEqual("go2cs: .NET does not support this operation on this system: inside an initializer", Text(() => _ = Unsupported.Value));
            Assert.AreEqual("go2cs: .NET does not support this operation on this system: inside an initializer", Text(() => _ = Outer.Value));
            Assert.AreEqual("a named refusal", Text(() => _ = Refused.Value));
        }
    }

    [TestMethod]
    public void APanicInAPackagesInitializationIsNotRecovered()
    {
        // Go runs it before main, where no recover of the program is waiting.
        TypeInitializationException escaped = Assert.ThrowsException<TypeInitializationException>(() => Recovered(() => _ = host_package.Value));

        Assert.IsInstanceOfType(escaped.InnerException, typeof(PanicException));
        Assert.IsTrue(CrashReport.TryUnwrapPanic(escaped, out PanicException? panic, out _), "the crash report still names the panic");
        Assert.AreEqual("a package's initialization", panic!.Message);

        // .NET's refusal there is no different.
        escaped = Assert.ThrowsException<TypeInitializationException>(() => Recovered(() => _ = unsupported_package.Value));
        Assert.IsTrue(CrashReport.TryUnwrapPanic(escaped, out panic, out _), "the crash report still names the refusal");
        Assert.AreEqual("go2cs: .NET does not support this operation: no code for a package variable", panic!.Message);
    }

    [TestMethod]
    public void ACommaOkAssertionOfAnErrorLetsARefusalOut()
    {
        error value = new Uncopyable();

        // A failed assertion is false, and gives the zero value.
        Assert.IsFalse(value._(out Alike none));
        Assert.AreEqual(0, none.A);
        Assert.IsFalse(value._(typeof(Alike), out object? zero));
        Assert.AreEqual(default(Alike), zero);
        Assert.IsFalse(((error)null!)._(out none));

        // A refusal inside the assertion is not an answer: it was false too.
        Assert.AreEqual("go2cs: no copy of this value", Text(() => value._(out Uncopyable _)));
        Assert.AreEqual("go2cs: no copy of this value", Text(() => value._(typeof(Uncopyable), out object? _)));
    }

    [TestMethod]
    public void ADefectOfGo2csIsStillNotAPanic()
    {
        Assert.ThrowsException<InvalidOperationException>(() => Recovered(() => Raise(new InvalidOperationException("go2cs is broken"))));
        Assert.ThrowsException<NotImplementedException>(() => Recovered(() => Raise(new NotImplementedException())));
        Assert.ThrowsException<TypeInitializationException>(() => Recovered(() => _ = Broken.Value));
        Assert.ThrowsException<GoFatalException>(() => Recovered(() => Raise(new GoFatalException(FatalError.DeadLock()))));
    }

    [TestMethod]
    public void GolibsOwnRefusalIsAGoPanicWithAGoString()
    {
        Assert.AreEqual(5L, structcast<Alike, Alike>(new Alike { A = 4, B = 5 }).B);

        string text = Text(() => structcast<Alike, NotAlike>(default));
        StringAssert.StartsWith(text, "go2cs: conversion of ");
        StringAssert.EndsWith(text, "the two C# structs do not hold their fields alike");

        // Whoever raises a panic with a C# string, recover() returns a Go string.
        Assert.IsInstanceOfType(new PanicException("text").State, typeof(@string));
        Assert.AreEqual("text", new PanicException("text").Message);
    }
}
