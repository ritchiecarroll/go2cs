using System;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// The number golib gives an allocation has 29 bits and starts again after 2^29 allocations, so two live variables can hold one
/// number. They are two variables all the same: their pointers are not equal, and a map holds both.
/// </summary>
[TestClass]
public class PointerNumberReuseTests
{
    private const long Numbers = 1L << 29;

    private struct Inner
    {
        public long Pad;
        public uint Sema;

        public static ref uint ᏑSema(ref Inner i) => ref i.Sema;
    }

    private struct Outer
    {
        public long Pad;
        public Inner In;

        public static ref Inner ᏑIn(ref Outer o) => ref o.In;
    }

    private static readonly FieldInfo s_last = typeof(ManagedPointerTokens).GetField("s_lastIdentity", BindingFlags.Static | BindingFlags.NonPublic)!;

    // Two pointers that place makes over two allocations, the second made to take the number of the first. The count then goes
    // on from where it was, so no other allocation of the test process shares a number.
    private static (ж<T> first, ж<T> second) OneNumber<T>(Func<ж<T>> place)
    {
        for (int attempt = 0; attempt < 100; attempt++)
        {
            long before = (long)s_last.GetValue(null)!;
            ж<T> first = place();
            nuint number = first.PointerOrderToken;
            long after = (long)s_last.GetValue(null)!;

            s_last.SetValue(null, before + Numbers);
            ж<T> second = place();
            nuint again = second.PointerOrderToken;
            s_last.SetValue(null, after);

            if (number == again)
                return (first, second);
        }

        throw new AssertInconclusiveException("another thread took a number each time");
    }

    private static ж<T> New<T>(T value)
    {
        heap(value, out ж<T> box);
        return box;
    }

    private static void AreTwo<T>(string what, Func<ж<T>> place)
    {
        (ж<T> first, ж<T> second) = OneNumber(place);

        Assert.AreEqual(first.PointerOrderToken, second.PointerOrderToken, $"{what}: the control, one number");
        Assert.IsFalse(first.Equals(second), $"{what}: two variables, one pointer");
        Assert.IsFalse(first == second, $"{what}: ==");

        map<ж<T>, nint> m = new() { [first] = 1, [second] = 2 };
        Assert.AreEqual((nint)2, len(m), $"{what}: a map of both");
        Assert.AreEqual((nint)1, m[first], what);
    }

    [TestMethod]
    public void TwoVariablesWithOneNumberAreTwoPointers()
    {
        AreTwo("a variable", () => New(5L));
        AreTwo("a field", () => New(default(Outer)).of(Outer.ᏑIn));
        AreTwo("a field of a field", () => New(default(Outer)).of(Outer.ᏑIn).of(Inner.ᏑSema));
        AreTwo("an element", () => Ꮡ(new long[4].slice(), 2));
        AreTwo("a field of an element", () => Ꮡ(new Inner[4].slice(), 2).of(Inner.ᏑSema));
        AreTwo("a field of an element's field", () => Ꮡ(new Outer[4].slice(), 2).of(Outer.ᏑIn).of(Inner.ᏑSema));
    }

    [TestMethod]
    public void OnePlaceReachedTwoWaysIsStillOnePointer()
    {
        slice<Outer> xs = new Outer[4].slice();
        Assert.IsTrue(Ꮡ(xs, 2).of(Outer.ᏑIn).of(Inner.ᏑSema).Equals(Ꮡ(xs[1..], 1).of(Outer.ᏑIn).of(Inner.ᏑSema)));
        Assert.IsFalse(Ꮡ(xs, 2).of(Outer.ᏑIn).of(Inner.ᏑSema).Equals(Ꮡ(xs, 1).of(Outer.ᏑIn).of(Inner.ᏑSema)));
    }
}
