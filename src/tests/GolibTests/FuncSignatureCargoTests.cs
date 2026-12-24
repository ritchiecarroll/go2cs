using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// The array lengths and channel directions of a func type, which its delegate type has not, ride on GoSigDims: on a func
// value, on a nil one's carrier, and on a pointer, slice, map or channel whose elements reach the func type.
[TestClass]
public class FuncSignatureCargoTests
{
    private const string Signature = "func([2],<-,func(->))(->,[4][8])";

    private static nint[] Of(params nint[] dims) => dims;

    [TestMethod]
    public void TheTextRoundTrips()
    {
        GoSigDims sig = GoSigDims.Parse(Signature);

        Assert.AreEqual(Signature, new GoSigDims(sig.Ins, sig.Outs, sig.NestedIns, sig.NestedOuts, sig.InDirs, sig.OutDirs).Text);
        CollectionAssert.AreEqual(Of(2), sig.Ins![0]);
        CollectionAssert.AreEqual(Of(4, 8), sig.Outs![1]);
        Assert.AreEqual(GoChanDir.Recv, sig.InDirs![1]);
        Assert.AreEqual(GoChanDir.Send, sig.OutDirs![0]);
        Assert.AreEqual(GoChanDir.Send, sig.InSig(2)!.InDirs![0]);
        Assert.IsNull(GoSigDims.Parse("func([2])").InDirs, "no channel, no directions");
        Assert.AreEqual("func(,<-)", GoSigDims.Parse("func(,<-)").Text);
    }

    [TestMethod]
    public void AnUnreadableDirectionIsRefused()
    {
        Assert.ThrowsException<InvalidOperationException>(() => GoSigDims.Parse("func(<)"));
        Assert.ThrowsException<InvalidOperationException>(() => GoSigDims.Parse("func(<-[2])"));
    }

    [TestMethod]
    public void TheOwnDirectionsAreNoPartOfTheKeyTailAndNestedOnesAre()
    {
        Assert.AreEqual("", GoSigDims.Parse("func(<-)").KeyTail, "the descriptor's direction vectors render them");
        Assert.AreNotEqual(GoSigDims.Parse("func(func(<-))").KeyTail, GoSigDims.Parse("func(func(->))").KeyTail);
        Assert.AreNotEqual(GoSigDims.Parse("func(<-)").AsElement.KeyTail, GoSigDims.Parse("func(->)").AsElement.KeyTail);
    }

    [TestMethod]
    public void AFuncValueCarriesTheSignatureOfItsStaticType()
    {
        Action<array<nint>, channel<nint>> func = new Holder().Method;
        object boxed = func.OrTypedNilFunc("func([2],<-)");

        Assert.AreSame(func, boxed);
        CollectionAssert.AreEqual(Of(2), GoReflect.FuncParamDims(boxed)![0]);
        Assert.AreEqual(GoChanDir.Recv, GoReflect.FuncChanDirs(boxed).ins![1]);
        Assert.IsNull(GoReflect.FuncParamDims((Action<array<nint>, channel<nint>>)new Holder().Method), "another value has none");
    }

    [TestMethod]
    public void AFuncKeepsWhatItHasAndASlotGivesOnlyToOneThatHasNothing()
    {
        Action<array<nint>, channel<nint>> func = new Holder().Method;
        GoReflect.CarrySlotSignature(func, GoSigDims.Parse("func([2])"));
        CollectionAssert.AreEqual(Of(2), GoReflect.FuncParamDims(func)![0]);

        GoReflect.CarrySlotSignature(func, GoSigDims.Parse("func([3],<-)"));
        CollectionAssert.AreEqual(Of(2), GoReflect.FuncParamDims(func)![0]);
        Assert.IsNull(GoReflect.FuncChanDirs(func).ins);

        GoReflect.CarrySignature(func, GoSigDims.Parse("func([3],<-)"));
        CollectionAssert.AreEqual(Of(2), GoReflect.FuncParamDims(func)![0]);
        Assert.AreEqual(GoChanDir.Recv, GoReflect.FuncChanDirs(func).ins![1], "what it lacked is added");

        Func<array<nint>, nint> literal = ([GoArrayDims(3)] array<nint> a) => 0;
        GoReflect.CarrySlotSignature(literal, GoSigDims.Parse("func([2])"));
        CollectionAssert.AreEqual(Of(3), GoReflect.FuncParamDims(literal)![0], "a literal states its own");
    }

    [TestMethod]
    public void AStructFieldsSignatureIsPartOfItsShape()
    {
        static Type Made(string? signature) => GoStructSynthesis.SynthesizeStructType([new GoSynthField("F", typeof(Func<array<nint>, nint>), "", false, null, null, "", signature)], "");

        Type two = Made("func([2])");
        Assert.AreSame(two, Made("func([2])"));
        Assert.AreNotSame(two, Made("func([3])"));
        Assert.AreNotSame(two, Made(null));
        Assert.AreEqual("func([2])", GoReflect.GoFields(two)[0].FuncSignature!.Text);
    }

    [TestMethod]
    public void ANilFuncIsOneCarrierForEachTypeAndSignature()
    {
        Action<array<nint>>? none = null;
        object two = none.OrTypedNilFunc("func([2])");

        Assert.AreSame(two, none.OrTypedNilFunc("func([2])"));
        Assert.AreNotSame(two, none.OrTypedNilFunc("func([3])"));
        Assert.AreNotSame(two, none.OrTypedNilFunc());
        CollectionAssert.AreEqual(Of(2), GoReflect.FuncParamDims(two)![0]);
    }

    [TestMethod]
    public void AnAssertionComparesTheDirections()
    {
        Action<channel<nint>>? none = null;
        object receive = none.OrTypedNilFunc("func(<-)");

        Assert.IsTrue(receive._ᶠ<Action<channel<nint>>>(out _, "func(<-)"));
        Assert.IsFalse(receive._ᶠ<Action<channel<nint>>>(out _, "func(->)"));
        Assert.IsTrue(none.OrTypedNilFunc()._ᶠ<Action<channel<nint>>>(out _, "func(->)"), "a value that states none agrees with any");
    }

    [TestMethod]
    public void AContainerCarriesTheSignatureItsElementsReach()
    {
        slice<Action<array<nint>>> funcs = default;
        map<@string, Action<array<nint>>> byName = default;
        ж<Action<array<nint>>>? pointer = null;

        foreach (object box in new object[] { funcs.OrTypedNil("func([2])"), byName.OrTypedNil("func([2])"), pointer.OrTypedNil("func([2])"), ((channel<Action<array<nint>>>)default).OrTypedNil("func([2])") })
            CollectionAssert.AreEqual(Of(2), GoReflect.ElementSignature(box)!.Ins![0], box.GetType().ToString());

        Assert.AreSame(pointer.OrTypedNil("func([2])"), pointer.OrTypedNil("func([2])"));
        Assert.IsNull(GoReflect.ElementSignature(funcs));
        Assert.AreEqual("[]func([2]int)", GoReflect.GoTypeName(typeof(slice<Action<array<nint>>>), null, null, null, null, null, null, GoSigDims.Parse("func([2])").AsElement));
    }

    private sealed class Holder
    {
        public void Method(array<nint> a, channel<nint> c) { }
    }
}
