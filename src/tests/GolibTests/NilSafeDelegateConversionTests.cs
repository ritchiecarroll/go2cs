#nullable enable

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// <c>builtin.NilSafeDelegateConversion</c>, what the converter emitted for a func value converted to a defined func type
/// (<c>Visitor(f)</c>) until the 1.26.12 hop. Converted code now emits the nil-safe delegate copy,
/// <c>(f is {} fnᴛ1 ? new Visitor(fnᴛ1) : null)</c>, and golib keeps the helper for code converted by an earlier release,
/// which still calls it. These arms are Go's contract for that code: a nil func converts to a nil func, and a non-nil one
/// converts to a value that calls the same function, sharing a closure's state.
/// </summary>
[TestClass]
public class NilSafeDelegateConversionTests
{
    private delegate int Visitor(int node);

    private delegate int NamedVisitor(int node);

    private delegate T Mapper<T>(T value);

    private delegate T NamedMapper<T>(T value);

    private sealed class Counter
    {
        internal int Calls;

        internal int Visit(int node)
        {
            Calls++;
            return node * 10;
        }
    }

    [TestMethod]
    public void NilInNilOut()
    {
        // The eager delegate-copy constructor throws for a null source; Go's conversion of a nil func does not panic.
        Visitor? nil = null;

        Assert.IsNull(builtin.NilSafeDelegateConversion<NamedVisitor, Visitor>(nil));
        Assert.IsNull(builtin.NilSafeDelegateConversion<NamedVisitor, Delegate>(null));
    }

    [TestMethod]
    public void ConvertedValueCallsTheSameFunction()
    {
        Counter counter = new();
        Visitor source = counter.Visit;

        NamedVisitor? converted = builtin.NilSafeDelegateConversion<NamedVisitor, Visitor>(source);

        Assert.IsNotNull(converted);
        Assert.AreEqual(70, converted(7));
        Assert.AreEqual(1, counter.Calls, "the converted value calls the source's function exactly once per call");
    }

    [TestMethod]
    public void ClosureStateIsSharedNotCopied()
    {
        // A Go closure's captured variables are shared: a write after the conversion is seen through the converted value.
        int offset = 1;
        Visitor source = node => node + offset;
        NamedVisitor converted = builtin.NilSafeDelegateConversion<NamedVisitor, Visitor>(source)!;

        offset = 100;

        Assert.AreEqual(105, converted(5));
    }

    [TestMethod]
    public void ASourceTypedAsDelegateConverts()
    {
        Visitor source = node => node - 1;
        Delegate erased = source;

        NamedVisitor converted = builtin.NilSafeDelegateConversion<NamedVisitor, Delegate>(erased)!;

        Assert.AreEqual(41, converted(42));
    }

    [TestMethod]
    public void GenericDelegateTypesConvert()
    {
        // Instantiations over a value type and a reference type, each converted twice.
        Mapper<int> doubler = value => value * 2;
        Mapper<string> bang = value => value + "!";

        for (int i = 0; i < 2; i++)
        {
            Assert.AreEqual(8, builtin.NilSafeDelegateConversion<NamedMapper<int>, Mapper<int>>(doubler)!(4));
            Assert.AreEqual("go!", builtin.NilSafeDelegateConversion<NamedMapper<string>, Mapper<string>>(bang)!("go"));
        }
    }
}
