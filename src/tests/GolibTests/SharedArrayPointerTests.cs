using System;
using System.Collections;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// Go's conversion of a pointer to an array type to a pointer to another array type of the same underlying type,
/// <c>(*[3]int)(&amp;b)</c> with <c>type arr [3]int</c>: one pointer, whose writes both sides see
/// (<see cref="SharedArrayBox{T}"/>). The behavioral row ArrayPointerConversion compares the converted form with Go.
/// </summary>
[TestClass]
public class SharedArrayPointerTests
{
    [TestMethod]
    public void AConvertedPointerIsTheSourcePointer()
    {
        ж<Arr3> b = new StandardBox<Arr3>(new Arr3());
        ж<array<nint>> p = b.Reinterpret<Arr3, array<nint>>();

        Assert.IsTrue(p == b.Reinterpret<Arr3, array<nint>>(), "two conversions of one pointer differ");
        Assert.AreEqual(p.GetHashCode(), b.Reinterpret<Arr3, array<nint>>().GetHashCode());
        Assert.AreEqual((nuint)(uintptr)b, (nuint)(uintptr)p, "the number is not the source's");
        Assert.AreEqual(b.PointerOrderToken, p.PointerOrderToken);
        Assert.AreSame(b, p.Reinterpret<array<nint>, Arr3>(), "converting back is not the source");
        Assert.IsTrue(p.Reinterpret<array<nint>, Sib3>() == b.Reinterpret<Arr3, Sib3>(), "the route taken shows in the result");
        Assert.IsTrue(p.at<nint>(1) == b.at<nint>(1), "an element's pointer differs");

        ж<Arr3> other = new StandardBox<Arr3>(new Arr3());
        Assert.IsFalse(p == other.Reinterpret<Arr3, array<nint>>(), "pointers to two variables are equal");

        map<ж<array<nint>>, nint> keyed = new() { [p] = 7 };
        Assert.AreEqual(7, keyed[b.Reinterpret<Arr3, array<nint>>()]);
    }

    [TestMethod]
    public void AWriteThroughEitherPointerIsReadThroughTheOther()
    {
        // The source has never been written: its elements are made by the conversion, in the source's own storage.
        ж<Arr3> b = new StandardBox<Arr3>(new Arr3());
        ж<array<nint>> p = b.Reinterpret<Arr3, array<nint>>();

        p.Value[0] = 4;
        b.Value[1] = 5;
        b.Reinterpret<Arr3, Sib3>().Value[2] = 6;
        CollectionAssert.AreEqual(new nint[] { 4, 5, 6 }, b.Value.ToSpan().ToArray());
        CollectionAssert.AreEqual(new nint[] { 4, 5, 6 }, p.Value.ToSpan().ToArray());

        p.Value.Assign(new array<nint>([1, 2, 3]));
        CollectionAssert.AreEqual(new nint[] { 1, 2, 3 }, b.Value.ToSpan().ToArray());

        ж<array<nint>> a = new StandardBox<array<nint>>(new array<nint>([7, 8, 9]));
        a.Reinterpret<array<nint>, Arr3>().Value[0] = 70;
        Assert.AreEqual(70, a.Value[0], "an unnamed array read as the defined type is a copy");
    }

    [TestMethod]
    public void NilConvertsToNil()
    {
        Assert.IsTrue(go.ж<Arr3>.NilBox.Reinterpret<Arr3, array<nint>>().IsNilPointer);
        Assert.IsTrue(((ж<array<nint>>?)null).Reinterpret<array<nint>, Arr3>().IsNilPointer);
    }

    [TestMethod]
    public void AnotherLengthOrElementIsNotShared()
    {
        ж<array<nint>> two = new StandardBox<array<nint>>(new array<nint>(2));

        Assert.IsNull(SharedArrayBox<Arr3>.TryOver(two), "a [2]int was read as a [3]int");
        Assert.IsNotNull(SharedArrayBox<Sib3>.TryOver(new StandardBox<Arr3>(new Arr3())));
        Assert.IsFalse(SharedArrayPair<array<int>, Arr3>.Applies, "an int32 array was read as an int array");
        Assert.IsFalse(SharedArrayPair<array<nint>, array<nint>>.Applies);
        Assert.IsFalse(SharedArrayPair<nint, Arr3>.Applies);
        Assert.IsFalse(SharedArrayPair<slice<nint>, Arr3>.Applies);
    }

    [TestMethod]
    public void ReflectAnswersTheSamePointer()
    {
        ж<Arr3> b = new StandardBox<Arr3>(new Arr3());

        Assert.IsTrue(GoReflect.TryConvertTypedPointer(b, typeof(ж<array<nint>>), out object? converted));
        Assert.AreEqual(b.Reinterpret<Arr3, array<nint>>(), converted);
        ((ж<array<nint>>)converted!).Value[1] = 9;
        Assert.AreEqual(9, b.Value[1]);

        Assert.IsTrue(GoReflect.TryConvertTypedPointer(converted, typeof(ж<Arr3>), out object? back));
        Assert.AreSame(b, back);
        Assert.IsTrue(GoReflect.TryConvertTypedPointer(converted, typeof(ж<Sib3>), out object? sibling));
        Assert.AreEqual(b.Reinterpret<Arr3, Sib3>(), sibling);
    }

    [TestMethod]
    public void TwoGoroutinesFirstConversionsShareOneArray()
    {
        for (int round = 0; round < 2000; round++)
        {
            ж<Arr3> b = new StandardBox<Arr3>(new Arr3());
            using Barrier start = new(2);

            Thread first = new(() => { start.SignalAndWait(); b.Reinterpret<Arr3, array<nint>>().Value[0] = 1; });
            first.Start();
            start.SignalAndWait();
            b.Reinterpret<Arr3, Sib3>().Value[1] = 2;
            first.Join();

            CollectionAssert.AreEqual(new nint[] { 1, 2, 0 }, b.Value.ToSpan().ToArray(), $"round {round} lost a write");
        }
    }

    // The go2cs-gen shape of `type arr [3]int`: one reference, published by the first use.
    private struct Arr3(array<nint> value) : IArray<nint>, IGoArrayStorage<Arr3, nint>
    {
        private StrongBox<array<nint>>? m_value = new(value);

        private array<nint> Value => m_value is { } held ? held.Value : (Interlocked.CompareExchange(ref m_value, new(new array<nint>(3)), null) ?? m_value).Value;

        public nint[] Source => Value.Source;
        Array? IArray.Source => Value.Source;
        public nint Length => Value.Length;
        public ref nint this[nint index] => ref Value[index];
        public slice<nint> this[Range range] => Value[range];
        object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (nint)value!; }
        public Span<nint> ꓸꓸꓸ => Value.ꓸꓸꓸ;
        public Span<nint> ToSpan() => Value.ToSpan();
        public object Clone() => new Arr3(Value.Clone());
        IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
        IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)Value).GetEnumerator();

        static array<nint> IGoArrayStorage<Arr3, nint>.ElementsOf(ref Arr3 self) => self.Value;
        static Arr3 IGoArrayStorage<Arr3, nint>.FromElements(array<nint> elements) => new(elements);
    }

    private struct Sib3(array<nint> value) : IArray<nint>, IGoArrayStorage<Sib3, nint>
    {
        private StrongBox<array<nint>>? m_value = new(value);

        private array<nint> Value => m_value is { } held ? held.Value : (Interlocked.CompareExchange(ref m_value, new(new array<nint>(3)), null) ?? m_value).Value;

        public nint[] Source => Value.Source;
        Array? IArray.Source => Value.Source;
        public nint Length => Value.Length;
        public ref nint this[nint index] => ref Value[index];
        public slice<nint> this[Range range] => Value[range];
        object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (nint)value!; }
        public Span<nint> ꓸꓸꓸ => Value.ꓸꓸꓸ;
        public Span<nint> ToSpan() => Value.ToSpan();
        public object Clone() => new Sib3(Value.Clone());
        IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
        IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)Value).GetEnumerator();

        static array<nint> IGoArrayStorage<Sib3, nint>.ElementsOf(ref Sib3 self) => self.Value;
        static Sib3 IGoArrayStorage<Sib3, nint>.FromElements(array<nint> elements) => new(elements);
    }
}
