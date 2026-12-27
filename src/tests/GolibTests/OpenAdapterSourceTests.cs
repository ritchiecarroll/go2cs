using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// The pointer adapter of a GENERIC struct is registered open (AdapterRegistry.RegisterOpen), and golib closes it over the
// box's type arguments. Under Native AOT the closed class has compiled code only where the program names it, so the struct
// names it itself (IGoPointerAdapterSource, go2cs-gen); a struct without the source, of an older package, is still closed by
// reflection. Issue 160; the native proof is row SealedInterfaceThroughEmbed, published.
[TestClass]
public class OpenAdapterSourceTests
{
    public interface ISealed
    {
        string Route { get; }
    }

    public struct Named<T> : IGoPointerAdapterSource
    {
        public T V;

        readonly Func<object, object>? IGoPointerAdapterSource.PointerAdapter(Type interfaceType) =>
            interfaceType == typeof(ISealed) ? static box => new NamedAdapter<T>((ж<Named<T>>)box, "source") : null;
    }

    public sealed class NamedAdapter<T>(ж<Named<T>> box, string route) : ISealed
    {
        public NamedAdapter(ж<Named<T>> box) : this(box, "reflection") { }

        public ж<Named<T>> Box { get; } = box;

        public string Route { get; } = route;
    }

    public struct Older<T>
    {
        public T V;
    }

    public sealed class OlderAdapter<T>(ж<Older<T>> box) : ISealed
    {
        public ж<Older<T>> Box { get; } = box;

        public string Route => "reflection";
    }

    [TestMethod]
    public void TheStructsOwnSourceNamesTheClosedAdapter()
    {
        AdapterRegistry.RegisterOpen(typeof(Named<>), typeof(ISealed), typeof(NamedAdapter<>));

        ж<Named<int>> box = new StaticBox<Named<int>>(new Named<int> { V = 7 });

        Assert.IsTrue(AdapterRegistry.TryWrap(box, typeof(ISealed), out object? wrapped));
        Assert.AreEqual("source", ((ISealed)wrapped).Route, "reflection closed an adapter that the struct names");
        Assert.AreSame(box, ((NamedAdapter<int>)wrapped).Box);
    }

    [TestMethod]
    public void AStructWithoutASourceIsClosedByReflection()
    {
        AdapterRegistry.RegisterOpen(typeof(Older<>), typeof(ISealed), typeof(OlderAdapter<>));

        ж<Older<int>> box = new StaticBox<Older<int>>(new Older<int> { V = 7 });

        Assert.IsTrue(AdapterRegistry.TryWrap(box, typeof(ISealed), out object? wrapped));
        Assert.AreSame(box, ((OlderAdapter<int>)wrapped).Box);
    }
}
