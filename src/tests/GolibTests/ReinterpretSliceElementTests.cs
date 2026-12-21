// ReinterpretSliceElementTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// A slice of one struct type read as a slice of another with the same fields, the form Kubernetes' conversion-gen emits:
/// <c>out.Env = *(*[]api.ExecEnvVar)(unsafe.Pointer(&amp;in.Env))</c>. In Go both slices share one array, so a write through
/// either is seen by both. Here the two backing arrays have different CLR types, and the cast refused every such pair. It
/// aliases now where both elements are value types of one layout, and still refuses by name where an element is itself a
/// reference (a pointer to another type) or the elements differ in size.
/// </summary>
[TestClass]
public class ReinterpretSliceElementTests
{
    private struct EnvA
    {
        public @string Name;
        public @string Value;
    }

    private struct EnvB
    {
        public @string Name;
        public @string Value;
    }

    // Go's `type TreeA struct{ Name string; Kids []TreeA }`: a comparison of the two element types meets itself again.
    private struct TreeA
    {
        public @string Name;
        public slice<TreeA> Kids;
    }

    private struct TreeB
    {
        public @string Name;
        public slice<TreeB> Kids;
    }

    // The same, with a last field that differs: the recursion must not answer for the fields after it.
    private struct LeafA
    {
        public slice<LeafA> Kids;
        public ж<nint> P;
    }

    private struct LeafB
    {
        public slice<LeafB> Kids;
        public ж<@string> P;
    }

    // One size and the same two fields in another order. Go reads the bytes: PointerFirst.P as NumberFirst.N. The CLR puts the
    // reference first in both, so a match of the fields by name would read the wrong one, and no match is Go's.
    private struct PointerFirst
    {
        public ж<nint> P;
        public long N;
    }

    private struct NumberFirst
    {
        public long N;
        public ж<nint> P;
    }

    // No references: the bytes lie where Go has them, so the view reads Go's bytes.
    private struct HeadA
    {
        public int A, B;
        public long C;
    }

    private struct HeadB
    {
        public long C;
        public int A, B;
    }

    // Fixed arrays. The C# type of a Go array says nothing of its length, which the declaring field carries.
    private struct PairA
    {
        public array<EnvA> Envs = new(2);

        public PairA() { }
    }

    private struct PairB
    {
        public array<EnvB> Envs = new(2);

        public PairB() { }
    }

    private struct TripleB
    {
        public array<EnvB> Envs = new(3);

        public TripleB() { }
    }

    // Go gives these two one size, 24: the key is followed by padding.
    private struct Key3
    {
        public array<byte> Key = new(3);
        public @string Name;

        public Key3() { }
    }

    private struct Key4
    {
        public array<byte> Key = new(4);
        public @string Name;

        public Key4() { }
    }

    private struct Wide
    {
        public @string Name;
        public @string Value;
        public @string More;
    }

    // A defined pointer type, `type PT *int`: a single-field struct over the pointer.
    private struct PT
    {
        public ж<nint> P;
    }

    private const string NoAddress = "dereference of a managed pointer with no address";

    private static EnvA[] Live() => [new EnvA { Name = "a", Value = "1" }, new EnvA { Name = "b", Value = "2" }, default, default];

    private static void Refused<T, TDst>(T value)
    {
        ж<TDst> view = Ꮡ(value).Reinterpret<T, TDst>();

        try
        {
            _ = view.ValueSlot;
        }
        catch (PanicException panic)
        {
            StringAssert.Contains(panic.Message ?? "", NoAddress);
            return;
        }

        Assert.Fail($"no panic: {typeof(T)} was read as {typeof(TDst)}");
    }

    [TestMethod]
    public void BothSlicesShareOneArray()
    {
        EnvA[] backing = Live();
        ж<slice<EnvA>> source = Ꮡ(new slice<EnvA>(backing, 0, 2));
        slice<EnvB> view = source.Reinterpret<slice<EnvA>, slice<EnvB>>().ValueSlot;

        Assert.AreEqual((nint)2, len(view));
        Assert.AreEqual((nint)4, cap(view));
        Assert.AreEqual("b", view[1].Name.ToString());

        view[0].Value = "view";
        backing[1].Name = "source";

        Assert.AreEqual("view", backing[0].Value.ToString());
        Assert.AreEqual("source", view[1].Name.ToString());
    }

    [TestMethod]
    public void AStoreThroughTheViewReachesTheSliceVariable()
    {
        ж<slice<EnvA>> source = Ꮡ(new slice<EnvA>(Live(), 0, 2));
        ж<slice<EnvB>> view = source.Reinterpret<slice<EnvA>, slice<EnvB>>();

        view.ValueSlot = append(view.ValueSlot, new EnvB { Name = "c", Value = "3" });
        Assert.AreEqual((nint)3, len(source.ValueSlot));
        Assert.AreEqual("c", source.ValueSlot[2].Name.ToString());

        // An ordinary slice of the view's type, then an append past its capacity through the source's own type.
        view.ValueSlot = new slice<EnvB>([new EnvB { Name = "x" }]);
        source.ValueSlot = append(source.ValueSlot, new EnvA { Name = "y" });
        Assert.AreEqual((nint)2, len(view.ValueSlot));
        Assert.AreEqual("x", view.ValueSlot[0].Name.ToString());
        Assert.AreEqual("y", view.ValueSlot[1].Name.ToString());
    }

    [TestMethod]
    public void ASubSliceOfTheViewSharesTheArray()
    {
        EnvA[] backing = Live();
        slice<EnvB> sub = Ꮡ(new slice<EnvA>(backing, 0, 2)).Reinterpret<slice<EnvA>, slice<EnvB>>().ValueSlot[1..2];

        sub[0].Name = "sub";
        Assert.AreEqual("sub", backing[1].Name.ToString());

        sub = append(sub, new EnvB { Name = "in capacity" });
        Assert.AreEqual("in capacity", backing[2].Name.ToString());
    }

    [TestMethod]
    public void NumbersAtOtherOffsetsAreReadAsTheirBytes()
    {
        HeadA[] backing = [new HeadA { A = 1, B = 2, C = 3 }];
        slice<HeadB> view = Ꮡ(new slice<HeadA>(backing, 0, 1)).Reinterpret<slice<HeadA>, slice<HeadB>>().ValueSlot;

        Assert.AreEqual((2L << 32) | 1, view[0].C);
        Assert.AreEqual(3, view[0].A);
        Assert.AreEqual(0, view[0].B);
    }

    [TestMethod]
    public void ReferencesAtOtherOffsetsAreRefused() =>
        Refused<slice<PointerFirst>, slice<NumberFirst>>(new slice<PointerFirst>([new PointerFirst { P = Ꮡ((nint)1), N = 2 }], 0, 1));

    [TestMethod]
    public void FixedArraysOfOneLengthAreShared()
    {
        PairA[] backing = [new PairA()];
        slice<PairB> view = Ꮡ(new slice<PairA>(backing, 0, 1)).Reinterpret<slice<PairA>, slice<PairB>>().ValueSlot;

        view[0].Envs[1].Name = "view";
        Assert.AreEqual((nint)2, len(view[0].Envs));
        Assert.AreEqual("view", backing[0].Envs[1].Name.ToString());
    }

    // Read as the other type, each of these would show an array of the wrong length.
    [TestMethod]
    public void FixedArraysOfAnotherLengthAreRefused()
    {
        Refused<PairA, TripleB>(new PairA());
        Refused<slice<PairA>, slice<TripleB>>(new slice<PairA>([new PairA()], 0, 1));
        Refused<array<EnvA>, array<EnvB>>(new array<EnvA>(3));
        Refused<slice<Key3>, slice<Key4>>(new slice<Key3>([new Key3()], 0, 1));
    }

    [TestMethod]
    public void AStructWhoseArrayFieldHasAnotherLengthIsRefused() =>
        Refused<Key3, Key4>(new Key3());

    // []*int read as []PT. The element types have one size and one layout, but a pointer element IS a reference, so an
    // array of them read as an array of structs would be an object of the wrong type to every reader (the CLR's
    // ArrayTypeMismatchException where a value-type element is not required).
    [TestMethod]
    public void ASliceOfPointersReadAsASliceOfADefinedPointerTypeIsRefused() =>
        Refused<slice<ж<nint>>, slice<PT>>(new slice<ж<nint>>([Ꮡ((nint)1), Ꮡ((nint)2)]));

    // []int64 read as []int32: elements of another size cannot share an array, whatever they hold.
    [TestMethod]
    public void ASliceOfElementsOfAnotherSizeIsRefused() =>
        Refused<slice<long>, slice<int>>(new slice<long>([1L, 2L]));

    [TestMethod]
    public void ANilSliceStaysNil()
    {
        ж<slice<EnvA>> source = Ꮡ(default(slice<EnvA>));
        Assert.IsTrue(source.Reinterpret<slice<EnvA>, slice<EnvB>>().ValueSlot.IsNil);
    }

    [TestMethod]
    public void ACopyBetweenAViewAndAnOrdinarySliceMovesTheElements()
    {
        EnvA[] backing = Live();
        slice<EnvB> view = Ꮡ(new slice<EnvA>(backing, 0, 2)).Reinterpret<slice<EnvA>, slice<EnvB>>().ValueSlot;
        slice<EnvB> own = new(new EnvB[2]);

        Assert.AreEqual((nint)2, copy(own, view));
        own[0].Name = "own";
        Assert.AreEqual("a", backing[0].Name.ToString());
        Assert.AreEqual((nint)2, copy(view, own));
        Assert.AreEqual("own", backing[0].Name.ToString());
    }

    [TestMethod]
    public void TheViewKeepsTheArrayAliveAndItsReferencesCurrent()
    {
        slice<EnvB> view = Fresh();

        for (int i = 0; i < 64; i++)
        {
            view[i % 2].Value = new string('v', i + 1);
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }

        Assert.AreEqual(63, view[0].Value.ToString().Length);
        Assert.AreEqual(64, view[1].Value.ToString().Length);

        [MethodImpl(MethodImplOptions.NoInlining)]
        static slice<EnvB> Fresh() => Ꮡ(new slice<EnvA>(Live(), 0, 2)).Reinterpret<slice<EnvA>, slice<EnvB>>().ValueSlot;
    }

    [TestMethod]
    public void ARecursiveElementTypeIsComparedOnce()
    {
        ж<slice<TreeA>> source = Ꮡ(new slice<TreeA>([new TreeA { Name = "root", Kids = new slice<TreeA>([new TreeA { Name = "kid" }]) }]));
        slice<TreeB> view = source.Reinterpret<slice<TreeA>, slice<TreeB>>().ValueSlot;

        view[0].Kids[0].Name = "renamed";
        Assert.AreEqual("renamed", source.ValueSlot[0].Kids[0].Name.ToString());
    }

    [TestMethod]
    public void ARecursiveElementTypeWithADifferentPointerIsRefused() =>
        Refused<slice<LeafA>, slice<LeafB>>(new slice<LeafA>([new LeafA()]));

    // The array of a []*T holds typed references. Read as another pointer type, every element would be a reference of the
    // wrong CLR type.
    [TestMethod]
    public void ASliceOfPointersToAnotherTypeIsRefused() =>
        Refused<slice<ж<EnvA>>, slice<ж<EnvB>>>(new slice<ж<EnvA>>([Ꮡ(new EnvA())]));

    [TestMethod]
    public void ElementsOfAnotherSizeAreRefused() =>
        Refused<slice<EnvA>, slice<Wide>>(new slice<EnvA>(Live()));

    [TestMethod]
    public void AMapOfAnotherElementTypeIsRefused() =>
        Refused<map<@string, EnvA>, map<@string, EnvB>>(new map<@string, EnvA>());
}
