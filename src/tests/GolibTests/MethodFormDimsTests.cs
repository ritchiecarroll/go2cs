using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// The lengths of a method's array parameters and results are recorded on the method the Go source declares. The forms
// go2cs-gen and the converter write beside it have no record of their own and answer with the declared method's: the
// `ж<T>` form of a method emitted over `this ref T`, a promoted method's forwarder and a method expression's lambda.
[TestClass]
public class MethodFormDimsTests
{
    private static int Index(Type t, string name) => GoReflect.GoMethodIndex(t, name);

    private static nint[]? Dims(Type t, string name, int param) => GoReflect.MethodParamDims(t, Index(t, name))?[param];

    private static nint[] Of(params nint[] dims) => dims;

    [TestMethod]
    public void APointerMethodOfAMethodSetHasTheLengthsOfItsRefForm()
    {
        CollectionAssert.AreEqual(Of(3), Dims(typeof(ж<methodforms_package.Arith>), "Sum", 1));
        Assert.IsNull(Dims(typeof(ж<methodforms_package.Arith>), "Sum", 0), "the receiver has none");
        CollectionAssert.AreEqual(Of(3), GoReflect.FuncParamDims((Func<ж<methodforms_package.Arith>, array<nint>, nint>)methodforms_package.Sum)![1]);
    }

    [TestMethod]
    public void AGenericPointerMethodHasTheLengthsOfItsRefForm() =>
        CollectionAssert.AreEqual(Of(2), Dims(typeof(ж<methodforms_package.Box<nint>>), "Keep", 1));

    [TestMethod]
    public void AMethodOfTheSameNameOnAnotherTypeKeepsItsOwn()
    {
        CollectionAssert.AreEqual(Of(7), Dims(typeof(ж<methodforms_package.Other>), "Sum", 1));
        Assert.IsNull(Dims(typeof(ж<methodforms_package.Plain>), "Sum", 1), "no record, and none borrowed from Arith's Sum");
    }

    [TestMethod]
    public void APromotedMethodHasTheLengthsOfTheFieldsMethod()
    {
        CollectionAssert.AreEqual(Of(3), Dims(typeof(ж<methodforms_package.Svc>), "Sum", 1));
        CollectionAssert.AreEqual(Of(3), Dims(typeof(ж<methodforms_package.Deep>), "Sum", 1), "through two embedded fields");
    }

    [TestMethod]
    public void AMethodExpressionsLambdaHasTheLengthsOfTheMethodItNames()
    {
        Func<ж<methodforms_package.Svc>, array<nint>, nint> promoted = [GoWrapper("(*Svc).Sum")] (p0, p1) => 0;
        CollectionAssert.AreEqual(Of(3), GoReflect.FuncParamDims(promoted)![1]);

        Func<methodforms_package.Summer, array<nint>, nint> ofInterface = [GoWrapper("Summer.Sum")] (p0, p1) => p0.Sum(p1);
        nint[]?[]? dims = GoReflect.FuncParamDims(ofInterface);
        Assert.AreEqual(2, dims!.Length, "the interface's method has no receiver parameter, the lambda has");
        Assert.IsNull(dims[0]);
        CollectionAssert.AreEqual(Of(5), dims[1]);

        Func<methodforms_package.Svc, array<nint>, nint> unknown = [GoWrapper("Svc.Gone")] (p0, p1) => 0;
        Assert.IsNull(GoReflect.FuncParamDims(unknown), "a name the type does not have");
    }

    [TestMethod]
    public void AFuncTypedParameterAndAnArrayResultFollowTheSameRule()
    {
        foreach (Type t in new[] { typeof(ж<methodforms_package.Arith>), typeof(ж<methodforms_package.Svc>) })
        {
            GoSigDims? sig = GoReflect.MethodSigDims(t, Index(t, "Apply"));
            CollectionAssert.AreEqual(Of(4), sig!.NestedIns![1]!.Ins![0], t.ToString());
            CollectionAssert.AreEqual(Of(6), sig.Outs![0], t.ToString());
        }
    }
}

// "package methodforms", as the converter and go2cs-gen write it: the source's method over `this ref T` with the record,
// and its `ж<T>` form without one.
[GoParamDims("Sum", new[] { typeof(Arith), typeof(array<nint>) }, 1, 3)]
[GoParamDims("Sum", new[] { typeof(Other), typeof(array<nint>) }, 1, 7)]
[GoParamDims("Keep", new[] { typeof(Box<>), typeof(array<>) }, 1, 2)]
[GoParamSigDims("Apply", new[] { typeof(Arith), typeof(Func<array<nint>, nint>) }, 1, "func([4])()")]
[GoParamSigDims("Apply", new[] { typeof(Arith), typeof(Func<array<nint>, nint>) }, -1, "func()([6])")]
public static class methodforms_package
{
    public struct Arith { public nint calls; }

    public struct Other { public nint calls; }

    public struct Plain { public nint calls; }

    public struct Box<T> { public T last; }

    public struct Svc { [GoEmbedded] public Arith Arith; }

    public struct Deep { [GoEmbedded] public ж<Svc> Svc; }

    [GoParamDims("Sum", new[] { typeof(array<nint>) }, 0, 5)]
    public interface Summer { nint Sum(array<nint> args); }

    [GoRecv] public static nint Sum(this ref Arith t, array<nint> args) => ++t.calls;
    public static nint Sum(this ж<Arith> t, array<nint> args) => 0;

    [GoRecv] public static nint Sum(this ref Other t, array<nint> args) => ++t.calls;
    public static nint Sum(this ж<Other> t, array<nint> args) => 0;

    [GoRecv] public static nint Sum(this ref Plain t, array<nint> args) => ++t.calls;
    public static nint Sum(this ж<Plain> t, array<nint> args) => 0;

    [GoRecv] public static T Keep<T>(this ref Box<T> b, array<T> args) => b.last;
    public static T Keep<T>(this ж<Box<T>> b, array<T> args) => default!;

    [GoRecv] public static array<nint> Apply(this ref Arith t, Func<array<nint>, nint> f) => default!;
    public static array<nint> Apply(this ж<Arith> t, Func<array<nint>, nint> f) => default!;

    [GoPromoted(Depth = 1)] [GoRecv] public static nint Sum(this ref Svc t, array<nint> args) => 0;
    public static nint Sum(this ж<Svc> t, array<nint> args) => 0;

    [GoPromoted(Depth = 1)] [GoRecv] public static array<nint> Apply(this ref Svc t, Func<array<nint>, nint> f) => default!;
    public static array<nint> Apply(this ж<Svc> t, Func<array<nint>, nint> f) => default!;

    [GoPromoted(Depth = 2)] [GoRecv] public static nint Sum(this ref Deep t, array<nint> args) => 0;
    public static nint Sum(this ж<Deep> t, array<nint> args) => 0;
}
