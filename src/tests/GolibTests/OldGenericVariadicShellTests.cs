#nullable enable

using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

// A library package that was compiled with go2cs 1.26.12.2 or earlier, beside this golib. go2cs-gen wrote one shell then for a GENERIC interface with a
// variadic method: the generic one, with no object shell and no BindsAtCall (GoInterfaceShellAttribute). That shell binds a method by its name, so it
// answered right for a struct that embeds the interface whose method it is, and the package has to keep these answers when only golib is new.
//
// The classes below are the published 1.26.12.2's output for this program, without the parts that an assertion does not read:
//
//	package a							package b
//	type T struct{}						type T struct{}
//	func (T) v(x ...int) string			func (T) v(x ...int) string
//	type G[X any] interface{			type W interface{ v(...int) string }
//		v(...X) string					type G[X any] interface{ v(...X) string }
//	}
//
//	package c
//	type H struct{ b.W };  type HB struct{ b.Both };  type V struct{ H };  type L struct{ b.G[int] };  type U struct{ a.T; b.W }
//
// The expected answers are those of go1.26.12 for x.(b.G[int]) and x.(a.G[int]), each called with three numbers.
[TestClass]
public class OldGenericVariadicShellTests
{
    private static readonly oldb_package.T s_t = new();

    [TestMethod]
    public void AStructThatEmbedsTheInterfaceAnswersAsBefore()
    {
        Assert.AreEqual("b.T.v3", AskB(new oldc_package.H { W = s_t }));
        Assert.AreEqual("b.T.v3", AskB(Ꮡ(new oldc_package.H { W = s_t })), "through a pointer");
        Assert.AreEqual("b.T.v3", AskB(new oldc_package.L { G = s_t }), "the generic interface itself is embedded");
        Assert.AreEqual("b.T.v3", AskB(Ꮡ(new oldc_package.L { G = s_t })));
    }

    [TestMethod]
    public void AStructOverSuchAStructAnswersAsBefore()
    {
        oldc_package.V v = new() { H = new oldc_package.H { W = s_t } };

        Assert.AreEqual("b.T.v3", AskB(v));
        Assert.AreEqual("b.T.v3", AskB(Ꮡ(v)));
    }

    [TestMethod]
    public void ANilEmbedHoldsTheAssertionAndPanicsAtTheCall()
    {
        Assert.AreEqual("nil", AskB(new oldc_package.H()));
        Assert.AreEqual("nil", AskB(Ꮡ(new oldc_package.H())));
        Assert.AreEqual("nil", AskB(new oldc_package.V()));
        Assert.AreEqual("nil", AskB(new oldc_package.L()));
    }

    [TestMethod]
    public void APointerIsReadAtTheCall()
    {
        ж<oldc_package.H> box = Ꮡ(new oldc_package.H());
        Assert.AreEqual("nil", AskB(box));

        box.Value.W = s_t;
        Assert.AreEqual("b.T.v3", AskB(box));
    }

    // U has two methods v, a's by a.T and b's by b.W, and one forwarder with the name: b's.
    [TestMethod]
    public void TheShellIsNotAskedWhereTheNameIsAnotherPackagesMethod()
    {
        oldc_package.U u = new() { W = s_t };

        Assert.AreEqual("b.T.v3", AskB(u), "b's own method");
        Assert.AreEqual("b.T.v3", AskB(Ꮡ(u)));

        // Go: a.T.v3. The old package has no shell that could call it; 1.26.12.2 called b's here.
        Assert.AreEqual("no", AskA(u));
        Assert.AreEqual("no", AskA(Ꮡ(u)));
    }

    [TestMethod]
    public void ATypeWithTheMethodOfItsOwnIsAsBefore()
    {
        Assert.AreEqual("b.T.v3", AskB(s_t));
        Assert.AreEqual("b.T.v3", AskB(Ꮡ(s_t)));
        Assert.AreEqual("no", AskA(s_t));
        Assert.AreEqual("a.T.v3", AskA(new olda_package.T()));
        Assert.AreEqual("no", AskB(new olda_package.T()));
        Assert.AreEqual("no", AskA(new oldc_package.H { W = s_t }));
    }

    private static string AskB(object x)
    {
        (oldb_package.G<nint> y, bool ok) = x._<oldb_package.G<nint>>(ᐧ);
        return ok ? Called(() => y.v(1, 2, 3)) : "no";
    }

    private static string AskA(object x)
    {
        (olda_package.G<nint> y, bool ok) = x._<olda_package.G<nint>>(ᐧ);
        return ok ? Called(() => y.v(1, 2, 3)) : "no";
    }

    private static string Called(Func<@string> call)
    {
        try
        {
            return call().ToString();
        }
        catch (NullReferenceException)
        {
            return "nil";
        }
    }
}

[GoPackage("a", ImportPath = "example.com/olds/a")]
public static partial class olda_package
{
    [GoType] public struct T;

    [GoType] [GoInterfaceShell(typeof(ΔG<,>), null, "v")]
    public interface G<X>
    {
        @string v(params variadic<X> ʗp);
    }

    internal sealed class ΔG<X, ΔTTarget> : G<X>, IInterfaceAdapter
    {
        private readonly ΔTTarget m_targetᴛ = default!;
        private readonly ж<ΔTTarget>? m_targetᴛ_ptr;
        private readonly bool m_targetᴛ_is_ptr;

        internal static readonly bool ᴛBoundByPtr;
        internal static readonly bool ᴛBoundByVal;

        public ΔG(ΔTTarget targetʗ) => m_targetᴛ = targetʗ;

        public ΔG(ж<ΔTTarget> targetʗ_ptr)
        {
            m_targetᴛ_ptr = targetʗ_ptr;
            m_targetᴛ_is_ptr = true;
        }

        object? IInterfaceAdapter.Value => m_targetᴛ_is_ptr ? m_targetᴛ_ptr : (object?)m_targetᴛ;

        private delegate @string vByPtr(ж<ΔTTarget> targetʗ, params variadic<X> ʗp);
        private delegate @string vByVal(ΔTTarget targetʗ, params variadic<X> ʗp);

        private static readonly vByPtr? s_vByPtr;
        private static readonly vByVal? s_vByVal;
        private static readonly System.Reflection.MethodInfo? s_vByValMethod;

        public @string v(params variadic<X> ʗp)
        {
            if (m_targetᴛ_is_ptr && s_vByPtr is not null)
                return s_vByPtr(m_targetᴛ_ptr!, ʗp);
            else
                return s_vByVal!(m_targetᴛ_is_ptr ? GoReflect.ValueMethodPointee(m_targetᴛ_ptr, s_vByValMethod!) : m_targetᴛ, ʗp);
        }

        static ΔG()
        {
            AdapterBinder.ResolveReceiverMethods(typeof(ΔTTarget), "v", out System.Reflection.MethodInfo? byPtrᴛ, out System.Reflection.MethodInfo? byValᴛ);
            s_vByPtr = byPtrᴛ is null ? null : byPtrᴛ.CreateStaticDelegate(typeof(vByPtr)) as vByPtr;
            s_vByVal = byValᴛ is null ? null : byValᴛ.CreateStaticDelegate(typeof(vByVal)) as vByVal;
            s_vByValMethod = byValᴛ;

            ᴛBoundByPtr = s_vByPtr is not null || s_vByVal is not null;
            ᴛBoundByVal = s_vByVal is not null;
        }
    }
}

[GoMethodHost(typeof(olda_package.T))]
public static partial class oldaᴛT
{
    internal static @string v(this olda_package.T t, params variadic<nint> xʗp) => (@string)$"a.T.v{xʗp.Length}";
}

[GoPackage("b", ImportPath = "example.com/olds/b")]
public static partial class oldb_package
{
    [GoType] public struct T : W, G<nint>
    {
        @string W.v(params variadic<nint> ʗp) => this.v(ʗp);

        @string G<nint>.v(params variadic<nint> ʗp) => this.v(ʗp);
    }

    [GoType] public interface W
    {
        @string v(params variadic<nint> ʗp);
    }

    [GoType] [GoInterfaceShell(typeof(ΔG<,>), null, "v")]
    public interface G<X>
    {
        @string v(params variadic<X> ʗp);
    }

    internal sealed class ΔG<X, ΔTTarget> : G<X>, IInterfaceAdapter
    {
        private readonly ΔTTarget m_targetᴛ = default!;
        private readonly ж<ΔTTarget>? m_targetᴛ_ptr;
        private readonly bool m_targetᴛ_is_ptr;

        internal static readonly bool ᴛBoundByPtr;
        internal static readonly bool ᴛBoundByVal;

        public ΔG(ΔTTarget targetʗ) => m_targetᴛ = targetʗ;

        public ΔG(ж<ΔTTarget> targetʗ_ptr)
        {
            m_targetᴛ_ptr = targetʗ_ptr;
            m_targetᴛ_is_ptr = true;
        }

        object? IInterfaceAdapter.Value => m_targetᴛ_is_ptr ? m_targetᴛ_ptr : (object?)m_targetᴛ;

        private delegate @string vByPtr(ж<ΔTTarget> targetʗ, params variadic<X> ʗp);
        private delegate @string vByVal(ΔTTarget targetʗ, params variadic<X> ʗp);

        private static readonly vByPtr? s_vByPtr;
        private static readonly vByVal? s_vByVal;
        private static readonly System.Reflection.MethodInfo? s_vByValMethod;

        public @string v(params variadic<X> ʗp)
        {
            if (m_targetᴛ_is_ptr && s_vByPtr is not null)
                return s_vByPtr(m_targetᴛ_ptr!, ʗp);
            else
                return s_vByVal!(m_targetᴛ_is_ptr ? GoReflect.ValueMethodPointee(m_targetᴛ_ptr, s_vByValMethod!) : m_targetᴛ, ʗp);
        }

        static ΔG()
        {
            AdapterBinder.ResolveReceiverMethods(typeof(ΔTTarget), "v", out System.Reflection.MethodInfo? byPtrᴛ, out System.Reflection.MethodInfo? byValᴛ);
            s_vByPtr = byPtrᴛ is null ? null : byPtrᴛ.CreateStaticDelegate(typeof(vByPtr)) as vByPtr;
            s_vByVal = byValᴛ is null ? null : byValᴛ.CreateStaticDelegate(typeof(vByVal)) as vByVal;
            s_vByValMethod = byValᴛ;

            ᴛBoundByPtr = s_vByPtr is not null || s_vByVal is not null;
            ᴛBoundByVal = s_vByVal is not null;
        }
    }
}

[GoMethodHost(typeof(oldb_package.T))]
public static partial class oldbᴛT
{
    internal static @string v(this oldb_package.T t, params variadic<nint> xʗp) => (@string)$"b.T.v{xʗp.Length}";
}

[GoPackage("c", ImportPath = "example.com/olds/c")]
public static partial class oldc_package
{
    [GoType] [GoMemberRecord("W", GoMemberFact.Embedded)]
    public struct H : oldb_package.W
    {
        public oldb_package.W W;

        public @string v(params variadic<nint> ʗp) => W.v(ʗp);
    }

    [GoType] [GoMemberRecord("H", GoMemberFact.Embedded)]
    public struct V : oldb_package.W
    {
        public H H;

        public @string v(params variadic<nint> ʗp) => H.W.v(ʗp);
    }

    [GoType] [GoMemberRecord("G", GoMemberFact.Embedded)]
    public struct L : oldb_package.G<nint>
    {
        public oldb_package.G<nint> G;

        public @string v(params variadic<nint> ʗp) => G.v(ʗp);
    }

    [GoType] [GoMemberRecord("T", GoMemberFact.Embedded)] [GoMemberRecord("W", GoMemberFact.Embedded)]
    public struct U : oldb_package.W
    {
        public olda_package.T T;
        public oldb_package.W W;

        @string oldb_package.W.v(params variadic<nint> ʗp) => W.v(ʗp);
    }
}

internal static class oldcᴛHᴛWᴛpromoted
{
    internal static @string v(this oldc_package.H recvᴛ, params variadic<nint> ʗp) => recvᴛ.W.v(ʗp);
}

internal static class oldcᴛVᴛWᴛpromoted
{
    internal static @string v(this oldc_package.V recvᴛ, params variadic<nint> ʗp) => recvᴛ.H.W.v(ʗp);

    internal static @string v(this ж<oldc_package.V> Ꮡrecv, params variadic<nint> ʗp) => Ꮡrecv.Value.v(ʗp);
}

internal static class oldcᴛLᴛGᴛpromoted
{
    internal static @string v(this oldc_package.L recvᴛ, params variadic<nint> ʗp) => recvᴛ.G.v(ʗp);
}

internal static class oldcᴛUᴛWᴛpromoted
{
    internal static @string v(this oldc_package.U recvᴛ, params variadic<nint> ʗp) => recvᴛ.W.v(ʗp);
}
