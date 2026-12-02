// GenericInterfaceShellTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

// A GENERIC interface's shells, as go2cs-gen writes them (InterfaceShellEmitter): both generic over the interface's own
// type parameters, and the interface carrying a public static builder of its object shell, which the binder reads in
// place of MakeGenericType. The shapes below are that output written by hand, since this assembly runs no generator.
[GoInterfaceShell(typeof(genShellGeneric<,>), typeof(genShellObject<>), "Next", "Name")]
internal interface genSource<T>
{
    T Next();

    @string Name();

    public static readonly Func<object, GoShellBinding, object> genShellObjectᴛNew = static (target, binding) => new genShellObject<T>(target, binding);
}

// The delegate shell: never closed in these tests' refused arms, and holding no constructor over the value, so the
// binder's reference-typed path falls through it to the object shell under the JIT as well.
internal sealed class genShellGeneric<T, TTarget> : genSource<T>
{
    public T Next() => throw new InvalidOperationException("the delegate shell is not built in these tests");

    public @string Name() => throw new InvalidOperationException("the delegate shell is not built in these tests");
}

internal sealed class genShellObject<T>(object target, GoShellBinding binding) : genSource<T>, IInterfaceAdapter
{
    object? IInterfaceAdapter.Value => target;

    public T Next() => (T)binding.Invoke(0, target)!;

    public @string Name() => (@string)binding.Invoke(1, target)!;
}

// One value type per test, because the binder memoizes its decision per (value type, interface) pair.
internal struct genShellBuilt
{
    internal nint N;
}

internal struct genShellRefused;

internal struct genShellRefusedPtr;

internal struct genShellNoName;

internal static class GenericInterfaceShellTestExtensions
{
    internal static nint Next(this genShellBuilt v) => v.N;

    internal static @string Name(this genShellBuilt _) => "built";

    internal static nint Next(this genShellRefused _) => 1;

    internal static @string Name(this genShellRefused _) => "refused";

    internal static nint Next(this genShellRefusedPtr _) => 2;

    internal static @string Name(this genShellRefusedPtr _) => "refused ptr";

    internal static nint Next(this genShellNoName _) => 3;
}

[TestClass]
public class GenericInterfaceShellTests
{
    [TestMethod]
    public void AGenericInterfaceShellIsBuiltFromTheInterfacesOwnBuilder()
    {
        object value = new genShellBuilt { N = 4 };

        Assert.IsTrue(AdapterBinder.TryCreate(value, typeof(genSource<nint>), out object? built), "a value with Next() int and Name() is a genSource[int]");

        genSource<nint> shell = (genSource<nint>)built;

        Assert.AreEqual(typeof(genShellObject<nint>), shell.GetType(), "the object shell closed over the asserted type argument");
        Assert.AreEqual((nint)4, shell.Next());
        Assert.AreEqual("built", shell.Name().ToString());
        Assert.AreSame(value, ((IInterfaceAdapter)shell).Value);
    }

    // The builder is a static FIELD, so nothing Go-visible counts it: reflect's method set holds the two Go methods, and
    // the Go type name is the interface's own.
    [TestMethod]
    public void TheShellBuilderIsInvisibleToGo()
    {
        Type iface = typeof(genSource<nint>);

        Assert.IsNotNull(iface.GetField("genShellObject\u1d1bNew"), "the probe interface carries the builder, as go2cs-gen writes it");
        Assert.AreEqual(2, GoReflect.GoMethodCount(iface), "reflect.Type.NumMethod counts the Go methods alone");
        Assert.AreEqual("Name", GoReflect.GoMethodName(iface, 0));
        Assert.AreEqual("Next", GoReflect.GoMethodName(iface, 1));
        Assert.AreEqual(-1, GoReflect.GoMethodIndex(iface, "genShellObject\u1d1bNew"));
        Assert.AreEqual(0, GoReflect.GoFields(iface).Length, "reflect's field projection reads instance fields only");
    }

    // Native AOT has no code for a shell over a type argument the program never named. A value whose method set
    // satisfies the interface must not read as a miss there, which would be a silent wrong answer: it panics by name.
    [TestMethod]
    public void AnUnclosableShellOverAMatchingValuePanicsByName()
    {
        AdapterBinder.RefuseShellClosingForTest = true;

        try
        {
            PanicException panic = Assert.ThrowsException<PanicException>(() => AdapterBinder.TryCreate(new genShellRefused(), typeof(genSource<nint>), out _));

            StringAssert.Contains(panic.Message, "implements");
            StringAssert.Contains(panic.Message, "genShellRefused");
        }
        finally
        {
            AdapterBinder.RefuseShellClosingForTest = false;
        }
    }

    [TestMethod]
    public void AnUnclosableShellOverAMatchingPointerPanicsByName()
    {
        ж<genShellRefusedPtr> box = new StandardBox<genShellRefusedPtr>(new genShellRefusedPtr());

        AdapterBinder.RefuseShellClosingForTest = true;

        try
        {
            Assert.ThrowsException<PanicException>(() => AdapterBinder.TryCreate(box, typeof(genSource<nint>), out _));
        }
        finally
        {
            AdapterBinder.RefuseShellClosingForTest = false;
        }
    }

    // The panic is for a real match only: a value missing one of the methods still answers false where the shell
    // cannot be closed, as it does everywhere else.
    [TestMethod]
    public void AnUnclosableShellOverAValueThatDoesNotMatchStillAnswersFalse()
    {
        AdapterBinder.RefuseShellClosingForTest = true;

        try
        {
            Assert.IsFalse(AdapterBinder.TryCreate(new genShellNoName(), typeof(genSource<nint>), out _), "a value without Name() is no genSource[int]");
        }
        finally
        {
            AdapterBinder.RefuseShellClosingForTest = false;
        }
    }
}
