using System;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using GoTypeExtensions = go.golib.TypeExtensions;

namespace GolibTests;

// A Go method of a generic type is emitted as a generic extension method (`String<K, V>(this Pair<K, V>)`), and golib's
// method-set scan finds its OPEN definition. The candidate source closes it over the value's type arguments
// (GoTypeExtensions.CloseGoMethod, G's design of 2026-10-19), so no consumer is ever handed an open method:
//   1. through the type's generated IGoMethodSource (go2cs-gen), the only route Native AOT can always answer;
//   2. with dynamic code, by unifying the receiver with the value's element type;
//   3. otherwise kept OPEN in the list as a refused method: its name counts, and reading or binding it refuses BY NAME,
//      as a Go panic. So a type with one such method can still be printed, encoded and asked for its other methods.
// Each fixture type is used by one route only: the candidate cache is keyed by the closed element type.
[TestClass]
public class GenericMethodSourceTests
{
    private static string[] Names(Type t) =>
        [.. Enumerable.Range(0, GoReflect.GoMethodCount(t)).Select(i => GoReflect.GoMethodName(t, i))];

    // Route 1, with dynamic code switched off: the source answers every method, value and pointer, and what the
    // candidate source hands out IS the source's closed method.
    [TestMethod]
    public void TheGeneratedSourceClosesEveryMethodWithoutDynamicCode()
    {
        GoTypeExtensions.DynamicCodeSupportedOverride = false;

        try
        {
            Type value = typeof(genmeth_package.Pair<@string, nint>);

            CollectionAssert.AreEqual(new[] { "Key", "String" }, Names(value));
            CollectionAssert.AreEqual(new[] { "Key", "String", "Swap" }, Names(typeof(ж<genmeth_package.Pair<@string, nint>>)));

            MethodInfo[] candidates = [.. GoTypeExtensions.GetGoMethodSetCandidates(value, true)];
            IGoMethodSource source = default(genmeth_package.Pair<@string, nint>);

            Assert.IsFalse(candidates.Any(static candidate => candidate.ContainsGenericParameters), "no candidate is open");
            Assert.AreEqual(source.GoMethod("String", false), candidates.Single(static candidate => candidate.Name == "String"));
            Assert.AreEqual(source.GoMethod("Swap", true), candidates.Single(static candidate => candidate.Name == "Swap"));

            Delegate func = GoReflect.GoMethodFunc(value, 1)!;
            Assert.AreEqual((@string)"z=26", func.DynamicInvoke(new genmeth_package.Pair<@string, nint>("z", 26)));
        }
        finally
        {
            GoTypeExtensions.DynamicCodeSupportedOverride = null;
        }
    }

    // A generic func type is a delegate, which can carry no source: a package's escape registry registers one.
    [TestMethod]
    public void AFuncTypesRegisteredSourceClosesItsMethodsWithoutDynamicCode() => WithoutDynamicCode(static () =>
    {
        go.golib.GoFuncMethodSources.Register<genmeth_package.Fn<nint>>(new genmeth_package.ᴛFnMethodSource<nint>());

        Type value = typeof(genmeth_package.Fn<nint>);

        // By name: the test host loads an assembly with an extension method on Delegate, which counts as a method of Fn here.
        int twice = System.Array.IndexOf(Names(value), "Twice");

        Assert.AreEqual((nint)14, GoReflect.GoMethodFunc(value, twice)!.DynamicInvoke((genmeth_package.Fn<nint>)(static n => n + 1), (nint)12));

        // Another instantiation, which nothing registered, is refused by name, as before.
        PanicException panic = Assert.ThrowsException<PanicException>(() => GoReflect.GoMethodFunc(typeof(genmeth_package.Fn<short>), twice));
        StringAssert.StartsWith(panic.Message, "go2cs: cannot close method Twice of ");
    });

    // Route 1 serves the interface probe too: a two-parameter generic satisfies fmt.Stringer's shape by full signature.
    [TestMethod]
    public void TheClosedMethodSatisfiesAnInterfaceBySignature()
    {
        Assert.IsTrue(typeof(genmeth_package.Pair<@string, int>).StructurallyImplements(typeof(genmeth_package.Stringer)));
        Assert.IsTrue(typeof(ж<genmeth_package.Pair<@string, int>>).StructurallyImplements(typeof(genmeth_package.Swapper)));
        Assert.IsFalse(typeof(genmeth_package.Pair<@string, int>).StructurallyImplements(typeof(genmeth_package.Swapper)), "Swap is a pointer-receiver method");
    }

    // Route 2: no source, dynamic code. The receiver unifies position by position, whatever order the emitted method
    // declares its type parameters in (`Second<B, A>(this Duo<A, B>)`).
    [TestMethod]
    public void WithoutASourceDynamicCodeClosesByReceiverUnification()
    {
        Type value = typeof(genmeth_package.Duo<@string, double>);
        MethodInfo second = GoTypeExtensions.GetGoMethodSetCandidates(value, false).Single(static candidate => candidate.Name == "Second");

        Assert.IsFalse(second.ContainsGenericParameters);
        CollectionAssert.AreEqual(new[] { typeof(double), typeof(@string) }, second.GetGenericArguments());
        Assert.AreEqual(1.5, GoReflect.GoMethodFunc(value, 0)!.DynamicInvoke(new genmeth_package.Duo<@string, double>("a", 1.5)));
    }

    // Route 3: no source and no dynamic code. The method counts, and its use is refused BY NAME, as a Go panic a recover
    // sees, never an open method handed to a binder and never a CLR exception that ends the process.
    [TestMethod]
    public void WithoutASourceOrDynamicCodeTheMethodIsRefusedByName()
    {
        GoTypeExtensions.DynamicCodeSupportedOverride = false;

        try
        {
            CollectionAssert.AreEqual(new[] { "Second" }, Names(typeof(genmeth_package.Duo<sbyte, byte>)));

            PanicException panic = Assert.ThrowsException<PanicException>(() => GoReflect.GoMethodFunc(typeof(genmeth_package.Duo<sbyte, byte>), 0));

            StringAssert.Contains(panic.Message, "Second");
            StringAssert.Contains(panic.Message, "Duo");
        }
        finally
        {
            GoTypeExtensions.DynamicCodeSupportedOverride = null;
        }
    }

    // A type whose source answers one method and not the others, as a generic struct that promotes methods from an
    // embedded field has it in a Native AOT program. Dynamic code is off, so nothing else can close them.
    private static void WithoutDynamicCode(Action body)
    {
        GoTypeExtensions.DynamicCodeSupportedOverride = false;

        try
        {
            body();
        }
        finally
        {
            GoTypeExtensions.DynamicCodeSupportedOverride = null;
        }
    }

    private static void AssertRefuses(string method, Action use)
    {
        PanicException panic = Assert.ThrowsException<PanicException>(use);
        StringAssert.StartsWith(panic.Message, $"go2cs: cannot close method {method} of ");
        StringAssert.Contains(panic.Message, "Half");
    }

    [TestMethod]
    public void ARefusedMethodCountsAndOnlyItsUseRefuses() => WithoutDynamicCode(static () =>
    {
        Type value = typeof(genmeth_package.Half<sbyte>);

        CollectionAssert.AreEqual(new[] { "Get", "GoString" }, Names(value));
        CollectionAssert.AreEqual(new[] { "Get", "GoString", "Lock" }, Names(typeof(ж<genmeth_package.Half<sbyte>>)));
        Assert.AreEqual((sbyte)7, GoReflect.GoMethodFunc(value, 0)!.DynamicInvoke(new genmeth_package.Half<sbyte>(7)));

        AssertRefuses("GoString", () => GoReflect.GoMethodFunc(value, 1));
        AssertRefuses("GoString", () => GoReflect.GoMethodFuncType(value, 1));
        AssertRefuses("GoString", () => GoReflect.GoMethodValueType(value, 1));
        AssertRefuses("GoString", () => GoReflect.GoMethodValue(value, 1, new genmeth_package.Half<sbyte>(7)));
    });

    // A method the struct promotes from an embedded INTERFACE is in a class of its own, and the struct answers for that
    // class (IGoPromotedMethodSource); beside it, the struct's other methods keep their own source.
    [TestMethod]
    public void AMethodPromotedFromAnEmbeddedInterfaceClosesWithoutDynamicCode() => WithoutDynamicCode(static () =>
    {
        Type value = typeof(genmeth_package.Embeds<sbyte>);
        genmeth_package.Embeds<sbyte> embeds = new(new genmeth_package.Named("n"), 7);

        CollectionAssert.AreEqual(new[] { "Get", "GoString", "String" }, Names(value));
        Assert.AreEqual((sbyte)7, GoReflect.GoMethodFunc(value, 0)!.DynamicInvoke(embeds));
        Assert.AreEqual((@string)"n", GoReflect.GoMethodFunc(value, 2)!.DynamicInvoke(embeds));
        Assert.IsTrue(value.StructurallyImplements(typeof(genmeth_package.Stringer)));
        Assert.IsTrue(AdapterBinder.TryCreate(embeds, typeof(fmt_package.Stringer), out _));

        PanicException panic = Assert.ThrowsException<PanicException>(() => GoReflect.GoMethodFunc(value, 1), "no source lists it");
        StringAssert.StartsWith(panic.Message, "go2cs: cannot close method GoString of ");
    });

    // An interface that asks for no refused name is answered as Go answers; one whose answer hangs on a refused method
    // is refused, never read as "does not implement".
    [TestMethod]
    public void AnInterfaceIsRefusedOnlyWhenItsAnswerHangsOnARefusedMethod() => WithoutDynamicCode(static () =>
    {
        Type value = typeof(genmeth_package.Half<short>), pointer = typeof(ж<genmeth_package.Half<short>>);

        Assert.IsTrue(value.StructurallyImplements(typeof(genmeth_package.Getter)));
        Assert.IsFalse(value.StructurallyImplements(typeof(genmeth_package.Stringer)), "no String");
        Assert.IsFalse(value.StructurallyImplements(typeof(genmeth_package.Locker)), "Lock is a pointer-receiver method");
        Assert.IsFalse(pointer.StructurallyImplements(typeof(genmeth_package.LockerLast)), "Zzz is missing, asked after Lock");
        Assert.IsFalse(pointer.StructurallyImplements(typeof(genmeth_package.LockerFirst)), "Aaa is missing, asked before Lock");
        Assert.AreEqual("Zzz", pointer.FirstMissingMethod(typeof(genmeth_package.LockerLast)));

        AssertRefuses("Lock", () => pointer.StructurallyImplements(typeof(genmeth_package.Locker)));
    });

    // The shell binder answers by the same rule: fmt asks every value it prints for these interfaces.
    [TestMethod]
    public void TheShellBinderRefusesOnlyARefusedMethod() => WithoutDynamicCode(static () =>
    {
        object value = new genmeth_package.Half<int>(1), pointer = Ꮡ(new genmeth_package.Half<int>(1));

        foreach (object source in (object[])[value, pointer])
        {
            Assert.IsFalse(AdapterBinder.TryCreate(source, typeof(fmt_package.Stringer), out _), "no String");
            Assert.IsFalse(AdapterBinder.TryCreate(source, typeof(fmt_package.Formatter), out _), "no Format");
            AssertRefuses("GoString", () => AdapterBinder.TryCreate(source, typeof(fmt_package.GoStringer), out _));
        }

        AdapterBinder.ResolveReceiverMethods(typeof(genmeth_package.Half<int>), "Get", out _, out MethodInfo? get);
        Assert.IsFalse(get!.ContainsGenericParameters);
        AssertRefuses("Lock", () => AdapterBinder.ResolveReceiverMethods(typeof(genmeth_package.Half<int>), "Lock", out _, out _));
    });

    // With dynamic code the same type refuses nothing.
    [TestMethod]
    public void WithDynamicCodeNoMethodIsRefused()
    {
        Assert.IsFalse(GoTypeExtensions.GetGoMethodSetCandidates(typeof(genmeth_package.Half<long>), true).Any(GoTypeExtensions.IsRefusedGoMethod));
        Assert.IsTrue(typeof(ж<genmeth_package.Half<long>>).StructurallyImplements(typeof(genmeth_package.Locker)));
        Assert.IsTrue(AdapterBinder.TryCreate(new genmeth_package.Half<long>(1), typeof(fmt_package.GoStringer), out _));
    }

    // golib's OWN generic extension methods (`slice<T>(this in slice<T>)`) are plumbing, never Go methods, and are not
    // closed over a []int's element: no candidate of a []int is generic. (Its `this object` candidates are golib plumbing
    // too, admitted by the candidate source and dropped from the method TABLE by GetGoMethodSetEntries.)
    [TestMethod]
    public void GolibsOwnGenericExtensionMethodsAreNotCandidates()
    {
        Assert.IsFalse(GoTypeExtensions.GetGoMethodSetCandidates(typeof(slice<nint>), true).Any(static candidate => candidate.IsGenericMethod));
        Assert.AreEqual(0, GoReflect.GoMethodCount(typeof(slice<nint>)));
    }

    // CreateStaticDelegate binds what it is handed: an open method has no delegate, and it no longer guesses a closing
    // from the receiver's FIRST type argument (which was right for one type parameter and wrong for two).
    [TestMethod]
    public void CreateStaticDelegateDoesNotCloseAnOpenMethod()
    {
        MethodInfo open = typeof(genmeth_package).GetMethod(nameof(genmeth_package.Second))!;

        Assert.IsNull(open.CreateStaticDelegate(typeof(Func<genmeth_package.Duo<@string, double>, double>)));
    }

    // A method reflect cannot bind is a Go panic naming the type and the method.
    [TestMethod]
    public void AnUnbindableMethodFuncIsAGoPanicNamingTheMethod()
    {
        PanicException panic = Assert.ThrowsException<PanicException>(() => GoReflect.GoMethodFunc(typeof(genmeth_package.Odd), 0));

        StringAssert.Contains(panic.Message, "go2cs: reflect: cannot bind method", "Go never raises it, so it says it is go2cs's");
        StringAssert.Contains(panic.Message, "Out");
    }

    // The same holds for the BOUND method value (reflect's Value.Method), whose binder is a separate compile.
    [TestMethod]
    public void AnUnbindableMethodValueIsAGoPanicNamingTheMethod()
    {
        PanicException panic = Assert.ThrowsException<PanicException>(() => GoReflect.GoMethodValue(typeof(genmeth_package.Odd), 0, default(genmeth_package.Odd)));

        StringAssert.Contains(panic.Message, "go2cs: reflect: cannot bind method");
        StringAssert.Contains(panic.Message, "Out");
        StringAssert.Contains(panic.Message, "Odd");
    }

    // reflect's Type.Method(i) builds Func LAZILY, as Go reads a method's name without binding its func: Method(i),
    // its Name and Type, and MethodByName's lookup leave Func unbound, and its first use binds it. (Under Native AOT,
    // where binding fails for every method func, Method(i).Name panicked while Func was built eagerly.)
    [TestMethod]
    public void TypeMethodLeavesFuncUnboundUntilItsUse()
    {
        reflect_package.Type t = reflect_package.TypeOf(new genmeth_package.Pair<@string, nint>("z", 26));
        reflect_package.Method m = t.Method(1);

        Assert.AreEqual((@string)"String", m.Name);
        Assert.IsTrue(t.MethodByName("String").Item2);
        Assert.AreEqual(m.Type, m.Func.Type(), "Go's m.Func.Type() == m.Type");
        Assert.IsInstanceOfType(Boxed(m.Func), typeof(GoReflect.LazyMethodFunc), "Method(i) binds nothing");

        Delegate func = (Delegate)m.Func.Interface()!;
        Assert.AreEqual((@string)"z=26", func.DynamicInvoke(new genmeth_package.Pair<@string, nint>("z", 26)));
    }

    private static object? Boxed(reflect_package.Value v) =>
        typeof(reflect_package.Value).GetField("boxed", BindingFlags.NonPublic | BindingFlags.Instance)!.GetValue(v);
}

public static class genmeth_package
{
    public interface Stringer
    {
        @string String();
    }

    public interface Swapper
    {
        int Swap(int v);
    }

    // The emitted shape of `type Pair[K comparable, V any] struct{ k K; v V }` with its generated method source.
    public struct Pair<K, V>(K k, V v) : IGoMethodSource
    {
        public K k = k;
        public V v = v;

        private delegate K ᴛGoMethod0(Pair<K, V> arg0);
        private delegate @string ᴛGoMethod1(Pair<K, V> arg0);
        private delegate V ᴛGoMethod2(ж<Pair<K, V>> recv, V arg1);

        MethodInfo? IGoMethodSource.GoMethod(string name, bool pointerReceiver) => (name, pointerReceiver) switch
        {
            ("Key", false) => ((ᴛGoMethod0)Key<K, V>).Method,
            ("String", false) => ((ᴛGoMethod1)String<K, V>).Method,
            ("Swap", true) => ((ᴛGoMethod2)Swap<K, V>).Method,
            _ => null
        };
    }

    // The emitted shape of `type Fn[V any] func(V) V` with its generated method source beside it.
    public delegate V Fn<V>(V _);

    public static V Twice<V>(this Fn<V> f, V v) => f(f(v));

    public sealed class ᴛFnMethodSource<V> : IGoMethodSource
    {
        private delegate V ᴛGoMethod0(Fn<V> arg0, V arg1);

        MethodInfo? IGoMethodSource.GoMethod(string name, bool pointerReceiver) =>
            (name, pointerReceiver) is ("Twice", false) ? ((ᴛGoMethod0)Twice<V>).Method : null;
    }

    // A generic type with NO method source: route 2, or the refusal.
    public struct Duo<A, B>(A a, B b)
    {
        public A a = a;
        public B b = b;
    }

    // Its source has an arm for Get alone: GoString and Lock are closed by dynamic code or not at all.
    public struct Half<T>(T v) : IGoMethodSource
    {
        public T v = v;

        private delegate T ᴛGoMethod0(Half<T> arg0);

        MethodInfo? IGoMethodSource.GoMethod(string name, bool pointerReceiver) =>
            (name, pointerReceiver) is ("Get", false) ? ((ᴛGoMethod0)Get<T>).Method : null;
    }

    // `type Embeds[T any] struct{ Stringer; v T }` with its two sources: Get is its own, String promoted. The class of the
    // promoted methods declares GoString too, which its source does not list.
    public struct Embeds<T>(Stringer stringer, T v) : IGoMethodSource, IGoPromotedMethodSource
    {
        public Stringer Stringer = stringer;
        public T v = v;

        private delegate T ᴛGoMethod0(Embeds<T> arg0);

        MethodInfo? IGoMethodSource.GoMethod(string name, bool pointerReceiver) =>
            (name, pointerReceiver) is ("Get", false) ? ((ᴛGoMethod0)Get<T>).Method : null;

        MethodInfo? IGoPromotedMethodSource.PromotedGoMethod(Type host, string name) =>
            host == typeof(genmethᴛEmbedsᴛStringerᴛpromoted) ? genmethᴛEmbedsᴛStringerᴛpromoted.ᴛGoMethod<T>(name) : null;
    }

    public sealed class Named(@string name) : Stringer
    {
        public @string String() => name;
    }

    public static T Get<T>(this Embeds<T> e) => e.v;

    public interface Getter
    {
        short Get();
    }

    public interface Locker
    {
        void Lock();
    }

    public interface LockerLast
    {
        void Lock();
        void Zzz();
    }

    public interface LockerFirst
    {
        void Aaa();
        void Lock();
    }

    public static T Get<T>(this Half<T> h) => h.v;

    public static @string GoString<T>(this Half<T> h) => $"half {h.v}";

    public static void Lock<T>(this ж<Half<T>> Ꮡh) { }

    public struct Odd;

    public static K Key<K, V>(this Pair<K, V> p) => p.k;

    public static @string String<K, V>(this Pair<K, V> p) => $"{p.k}={p.v}";

    [GoRecv] public static V Swap<K, V>(this ref Pair<K, V> p, V v)
    {
        V old = p.v;
        p.v = v;
        return old;
    }

    public static V Swap<K, V>(this ж<Pair<K, V>> Ꮡp, V v) => Ꮡp.Value.Swap(v);

    public static B Second<B, A>(this Duo<A, B> d) => d.b;

    // An out parameter has no Func<> form, so reflect cannot build this method's func.
    public static void Out(this Odd o, out nint n) => n = 1;
}

internal static class genmethᴛEmbedsᴛStringerᴛpromoted
{
    private delegate @string ᴛGoMethod0<T>(genmeth_package.Embeds<T> recvᴛ);

    internal static @string String<T>(this genmeth_package.Embeds<T> recvᴛ) => recvᴛ.Stringer.String();

    internal static @string GoString<T>(this genmeth_package.Embeds<T> recvᴛ) => "unlisted";

    internal static MethodInfo? ᴛGoMethod<T>(string name) => name == "String" ? ((ᴛGoMethod0<T>)String<T>).Method : null;
}
