using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// builtin.AdaptInterface is what every interface-to-interface conversion site reaches through a generated adapter's
// ᐧFrom (`SᴠT.ᐧFrom(x)`): nil stays nil, the first level of the value's adapter chain, outermost first, that already
// is the target is returned as it is, and anything else is adapted. The Behavioral programs InterfaceAdapterNilRoundTrip
// and InterfaceAdapterNetChain hold the same rule against Go, through real emission.
internal interface IAdaptSource
{
    string Name();
}

internal interface IAdaptTarget
{
    string Name();
}

// A Go dynamic value whose C# type implements only the source interface.
internal sealed class SourceOnly : IAdaptSource
{
    public string Name() => "source-only";
}

// A Go dynamic value whose C# type implements both.
internal sealed class Both : IAdaptSource, IAdaptTarget
{
    public string Name() => "both";
}

// The generated `SᴠT` adapter's shape: wraps a source value as the target.
internal sealed class SourceToTarget(IAdaptSource value) : IAdaptTarget, IInterfaceAdapter
{
    public object? Value => value;

    public string Name() => value.Name();
}

// The reverse adapter, `TᴠS`.
internal sealed class TargetToSource(IAdaptTarget value) : IAdaptSource, IInterfaceAdapter
{
    public object? Value => value;

    public string Name() => value.Name();
}

// A level that IS the target while the value it wraps is not (a func value's `FᴠHandler` value adapter IS the
// http.Handler, and its delegate is not): modelled as an interface adapter so the walk would pass through it.
internal sealed class TargetOverNonTarget(object inner) : IAdaptTarget, IAdaptSource, IInterfaceAdapter
{
    public object? Value => inner;

    public string Name() => "target-over-non-target";
}

// A shell over a nil func: an interface adapter whose Value is null.
internal sealed class NullValueShell : IAdaptSource, IInterfaceAdapter
{
    public object? Value => null;

    public string Name() => "null-shell";
}

[TestClass]
public class AdaptInterfaceTests
{
    private static int s_adapted;

    private static IAdaptTarget Adapt(IAdaptSource value)
    {
        s_adapted++;
        return new SourceToTarget(value);
    }

    private static IAdaptSource AdaptBack(IAdaptTarget value) => new TargetToSource(value);

    [TestInitialize]
    public void Reset() => s_adapted = 0;

    [TestMethod]
    public void ANilInterfaceStaysNil()
    {
        Assert.IsNull(builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(null, Adapt));
        Assert.AreEqual(0, s_adapted, "nil is never adapted");
    }

    [TestMethod]
    public void AValueOnlyTheSourceImplementsIsAdapted()
    {
        SourceOnly value = new();
        IAdaptTarget? adapted = builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(value, Adapt);

        Assert.IsInstanceOfType(adapted, typeof(SourceToTarget));
        Assert.AreSame(value, ((IInterfaceAdapter)adapted!).Value);
        Assert.AreEqual("source-only", adapted.Name());
    }

    [TestMethod]
    public void AValueThatAlreadyIsTheTargetIsReturnedAsItIs()
    {
        Both value = new();

        Assert.AreSame(value, builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(value, Adapt));
        Assert.AreEqual(0, s_adapted);
    }

    [TestMethod]
    public void ConvertingBackFindsTheOriginalValueAndDoesNotNest()
    {
        SourceOnly value = new();
        IAdaptTarget? there = builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(value, Adapt);
        IAdaptSource? back = builtin.AdaptInterface<IAdaptTarget, IAdaptSource>(there, AdaptBack);

        Assert.AreSame(value, back, "the way back is the original value, not an adapter over the adapter");

        IAdaptTarget? again = builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(back, Adapt);
        Assert.IsInstanceOfType(again, typeof(SourceToTarget));
        Assert.AreSame(value, ((IInterfaceAdapter)again!).Value, "a second trip wraps the original once");
    }

    [TestMethod]
    public void TheWalkReturnsTheFirstLevelThatIsTheTargetOutermostFirst()
    {
        // outer adapter (source only) -> a level that IS the target -> a value that is not.
        TargetOverNonTarget middle = new("not an interface value");
        TargetToSource outer = new(middle);

        Assert.AreSame(middle, builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(outer, Adapt),
            "the middle level is the target although the innermost value is not");
        Assert.AreEqual(0, s_adapted);
    }

    [TestMethod]
    public void AShellOverANilFuncEndsTheWalkAndIsAdaptedNotDropped()
    {
        NullValueShell shell = new();
        IAdaptTarget? adapted = builtin.AdaptInterface<IAdaptSource, IAdaptTarget>(shell, Adapt);

        Assert.IsNotNull(adapted, "a typed nil func in an interface is a non-nil interface value");
        Assert.AreSame(shell, ((IInterfaceAdapter)adapted!).Value);
    }
}
