using Microsoft.VisualStudio.TestTools.UnitTesting;
using System;
using go;

namespace GolibTests;

// x.(struct{ ... }) where another function wrote the struct (GoReflect.AnonymousStructs.cs), for the fields Go carries
// and C# cannot: a slice, map, pointer, channel or func over a nested anonymous struct has a C# type per function, and
// a copy would not share what the original refers to. The assertion stops and names the limit, in the comma-ok form
// too: Go answers true there, so a false would be a wrong answer. What does carry across is the behavioral row
// AnonStructAssertFieldTypes, since it prints what Go prints.
[TestClass]
public class AnonymousStructAssertTests
{
    private const string Refusal = "go2cs: cannot assert to an anonymous struct that another function wrote: its field ";

#pragma warning disable CS0649
    // struct{ N int }, as two functions write it.
    [GoType("dyn")] private struct NOfA { public nint N; }
    [GoType("dyn")] private struct NOfB { public nint N; }

    // struct{ F T } for the T each test names, as two functions write it.
    [GoType("dyn")] private struct FieldOfA<T> { public T F; }
    [GoType("dyn")] private struct FieldOfB<T> { public T F; }
#pragma warning restore CS0649

    [TestMethod]
    public void AHeldReferenceIsRefusedByName()
    {
        AssertRefused<slice<NOfA>, slice<NOfB>>(new slice<NOfA>([new NOfA { N = 1 }]), "a slice");
        AssertRefused<slice<NOfA>, slice<NOfB>>(new slice<NOfA>(new NOfA[0]), "an empty slice, which is not nil");
        AssertRefused<ж<NOfA>, ж<NOfB>>(builtin.@new<NOfA>(), "a pointer");
        AssertRefused<map<@string, NOfA>, map<@string, NOfB>>(new map<@string, NOfA> { ["k"] = new NOfA { N = 1 } }, "a map's element");
        AssertRefused<map<NOfA, nint>, map<NOfB, nint>>(new map<NOfA, nint> { [new NOfA { N = 1 }] = 2 }, "a map's key");
        AssertRefused<channel<NOfA>, channel<NOfB>>(new channel<NOfA>(1), "a channel");
        AssertRefused<Func<NOfA>, Func<NOfB>>(() => new NOfA(), "a func's result");
        AssertRefusedNested<slice<NOfA>, slice<NOfB>>(new slice<NOfA>([new NOfA()]), "a slice inside a struct field");
    }

    [TestMethod]
    public void ANilReferenceIsCarried()
    {
        AssertCarried<slice<NOfA>, slice<NOfB>>(default, value => value == builtin.nil, "a slice");
        AssertCarried<ж<NOfA>, ж<NOfB>>(null!, value => value == builtin.nil, "a pointer");
        AssertCarried<map<@string, NOfA>, map<@string, NOfB>>(default, value => value == builtin.nil, "a map");
        AssertCarried<channel<NOfA>, channel<NOfB>>(default, value => value == builtin.nil, "a channel");
        AssertCarried<Func<NOfA>, Func<NOfB>>(null!, value => value is null, "a func");
    }

    [TestMethod]
    public void AnotherStructInsideIsAMissAndNotARefusal()
    {
        object held = new FieldOfA<slice<NOfA>> { F = new slice<NOfA>([new NOfA { N = 1 }]) };

        Assert.IsFalse(held._<FieldOfB<slice<FieldOfB<nint>>>>(out _), "[]struct{ N int } as []struct{ F int }");
        Assert.IsFalse(held._<FieldOfB<ж<NOfB>>>(out _), "[]struct{ N int } as *struct{ N int }");
    }

    // The struct nested one level down: struct{ F struct{ F T } }.
    private static void AssertRefusedNested<TOfA, TOfB>(TOfA value, string form)
    {
        object held = new FieldOfA<FieldOfA<TOfA>> { F = new FieldOfA<TOfA> { F = value } };
        AssertPanics(() => held._<FieldOfB<FieldOfB<TOfB>>>(out _), form);
    }

    private static void AssertRefused<TOfA, TOfB>(TOfA value, string form)
    {
        object held = new FieldOfA<TOfA> { F = value };
        AssertPanics(() => held._<FieldOfB<TOfB>>(out _), $"{form}, comma-ok");
        AssertPanics(() => held._<FieldOfB<TOfB>>(), form);
    }

    private static void AssertPanics(Action assertion, string form)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(assertion, $"{form}: the assertion must not answer");
        StringAssert.StartsWith(panic.Message, Refusal + "F holds a ", $"{form}: the refusal's text");
    }

    private static void AssertCarried<TOfA, TOfB>(TOfA value, Func<TOfB, bool> isNil, string form)
    {
        object held = new FieldOfA<TOfA> { F = value };
        Assert.IsTrue(held._<FieldOfB<TOfB>>(out FieldOfB<TOfB> asserted), $"{form}: a nil field is the same type");
        Assert.IsTrue(isNil(asserted.F), $"{form}: and stays nil");
    }
}
