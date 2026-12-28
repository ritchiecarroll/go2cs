// DeclaredTypeTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using ChansPointer = go.ж<go.slice<go.channel<nint>>>;

namespace GolibTests;

/// <summary>
/// The Go type that stands beside a value the program puts into an <c>any</c>, <c>[]&lt;-chan int</c> or <c>[]Any</c> (DeclaredType.cs), and
/// the two spellings of a channel's direction in a type (GoReflect.ChanDirections.cs).
/// </summary>
[TestClass]
public class DeclaredTypeTests
{
    private static readonly Type Recvs = typeof(slice<RecvChanᴅ<nint>>);
    private static readonly Type Sends = typeof(slice<SendChanᴅ<nint>>);

    private static object Declared => DeclaredType.Of(new slice<channel<nint>>(2), Recvs);

    // The call of a package that an earlier go2cs compiled: the overload without StatedType.
    private static object? Earlier(string name, Type type, params object?[] args) =>
        typeof(builtin).GetMethods().Single(method => method.Name == name && method.GetGenericArguments().Length == 1 &&
            method.GetParameters() is { } parameters && parameters.Length == args.Length && parameters[0].ParameterType == typeof(object) &&
            (args.Length == 1 || parameters[1].ParameterType == typeof(bool)) &&
            parameters.All(parameter => parameter.ParameterType != typeof(StatedType) && !parameter.ParameterType.IsByRefLike)).MakeGenericMethod(type).Invoke(null, args);

    [TestMethod]
    public void ACarrierNamesTheDirectionAndIsStoredAsTheChannel()
    {
        Assert.AreEqual("[]<-chan int", GoReflect.GoTypeName(Recvs));
        Assert.AreEqual("map[string]chan<- <-chan int", GoReflect.GoTypeName(typeof(map<@string, SendChanᴅ<RecvChanᴅ<nint>>>)));
        Assert.AreEqual(typeof(slice<channel<nint>>), GoReflect.StoredTypeOf(Recvs));
        Assert.AreEqual(typeof(map<@string, channel<channel<nint>>>), GoReflect.StoredTypeOf(typeof(map<@string, SendChanᴅ<RecvChanᴅ<nint>>>)));
        Assert.AreEqual(GoReflect.Chan, GoReflect.KindOf(typeof(RecvChanᴅ<nint>)));
        Assert.AreEqual(typeof(nint), GoReflect.ElementType(typeof(RecvChanᴅ<nint>)));
    }

    [TestMethod]
    public void TheValueStaysTheContainerItIs()
    {
        Assert.IsInstanceOfType(Declared, typeof(slice<channel<nint>>));
        Assert.AreEqual(Recvs, GoReflect.GoDynamicTypeOf(Declared));
        Assert.AreEqual(typeof(slice<channel<nint>>), GoReflect.GoDynamicTypeOf(new slice<channel<nint>>(2)));
    }

    [TestMethod]
    public void AnAssertionIsExact()
    {
        Assert.IsTrue(Declared.AsGoType(Recvs)._<slice<channel<nint>>>(ᐧ).Item2);
        Assert.IsFalse(Declared.AsGoType(Sends)._<slice<channel<nint>>>(ᐧ).Item2);
        Assert.IsFalse(Declared._<slice<channel<nint>>>(ᐧ).Item2);
        Assert.IsFalse(Declared._<slice<channel<nint>>>(out _));
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => Declared._<slice<channel<nint>>>()).Message, "is []<-chan int, not []chan int");
    }

    [TestMethod]
    public void ATypeSwitchTellsTheTwoApart()
    {
        Assert.AreEqual("recv", kind(Declared));
        Assert.AreEqual("both", kind(new slice<channel<nint>>(1)));
        Assert.AreEqual("other", kind(DeclaredType.Of(new slice<channel<nint>>(1), Sends)));

        static string kind(object value)
        {
            switch (value.type())
            {
                case slice<channel<nint>>:
                    return "both";
                case { } operand when operand.AsGoType(Recvs)._<slice<channel<nint>>>(out _):
                    return "recv";
                default:
                    return "other";
            }
        }
    }

    [TestMethod]
    public void AnAlreadyCompiledPackageAnswersByTheCSharpType()
    {
        Assert.AreEqual(2, (int)((slice<channel<nint>>)Earlier("_", typeof(slice<channel<nint>>), Declared)!).Length);
        Assert.IsTrue((((slice<channel<nint>>, bool))Earlier("_", typeof(slice<channel<nint>>), Declared, true)!).Item2);
        Assert.IsInstanceOfType(typeof(builtin).GetMethod("type", [typeof(object)])!.Invoke(null, [Declared]), typeof(slice<channel<nint>>));
    }

    [TestMethod]
    public void AValueThatStatesNothingAnswersAsBefore()
    {
        object plain = new slice<channel<nint>>(1);

        Assert.IsTrue(plain.AsGoType(Recvs)._<slice<channel<nint>>>(ᐧ).Item2);
        Assert.IsTrue(plain._<slice<channel<nint>>>(ᐧ).Item2);
    }

    [TestMethod]
    public void EqualityGoesByTheStatedTypes()
    {
        channel<nint> shared = new(1);
        object recv = DeclaredType.Of(new array<channel<nint>>([shared]), typeof(array<RecvChanᴅ<nint>>));
        object send = DeclaredType.Of(new array<channel<nint>>([shared]), typeof(array<SendChanᴅ<nint>>));
        object same = DeclaredType.Of(new array<channel<nint>>([shared]), typeof(array<RecvChanᴅ<nint>>));

        Assert.IsTrue(AreEqual(recv, same));
        Assert.IsFalse(AreEqual(recv, send));
        Assert.IsTrue(AreEqual(recv, new array<channel<nint>>([shared])));
    }

    [TestMethod]
    public void ANilPointerAndANilFuncHaveTheirOwn()
    {
        object pointer = DeclaredType.Of(ChansPointer.NilBox, typeof(ж<slice<RecvChanᴅ<nint>>>));
        object func = DeclaredType.Of<Action<slice<channel<nint>>>>(null!, typeof(Action<slice<RecvChanᴅ<nint>>>));

        Assert.AreEqual("*[]<-chan int", GoReflect.GoTypeName(GoReflect.GoDynamicTypeOf(pointer)));
        Assert.AreEqual("func([]<-chan int)", GoReflect.GoTypeName(GoReflect.GoDynamicTypeOf(func)));
        Assert.AreNotSame(ChansPointer.NilBox, pointer);
        Assert.IsTrue(((INilPointer)pointer).IsNilPointer);
        Assert.IsTrue(AreEqual(pointer, DeclaredType.Of(ChansPointer.NilBox, typeof(ж<slice<RecvChanᴅ<nint>>>))));
        Assert.IsTrue(func.AsGoType(typeof(Action<slice<RecvChanᴅ<nint>>>))._ᶠ<Action<slice<channel<nint>>>>(true).Item2);
        Assert.IsFalse(func._ᶠ<Action<slice<channel<nint>>>>(true).Item2);
        Assert.AreEqual(typeof(ж<slice<channel<nint>>>), GoReflect.GoDynamicTypeOf(ChansPointer.NilBox));
    }

    [TestMethod]
    public void TheTwoSpellingsOfADirectionAreOne()
    {
        Split(typeof(RecvChanᴅ<slice<SendChanᴅ<nint>>>), typeof(channel<slice<SendChanᴅ<nint>>>), [GoChanDir.Recv]);
        Split(typeof(ж<SendChanᴅ<RecvChanᴅ<nint>>>), typeof(ж<channel<channel<nint>>>), [GoChanDir.Send, GoChanDir.Recv]);
        Split(Recvs, Recvs, null);

        Assert.AreEqual(typeof(RecvChanᴅ<nint>), GoReflect.StateChanDirections(typeof(channel<nint>), [GoChanDir.Recv], null, null));
        Assert.AreEqual(typeof(ж<SendChanᴅ<RecvChanᴅ<nint>>>),
            GoReflect.StateChanDirections(typeof(ж<channel<channel<nint>>>), [GoChanDir.Send, GoChanDir.Recv], null, null));
        Assert.AreEqual(typeof(channel<nint>), GoReflect.StateChanDirections(typeof(channel<nint>), null, null, null));

        static void Split(Type stated, Type type, GoChanDir[]? directions)
        {
            GoChanDir[]? chain = null, ins = null, outs = null;
            GoReflect.SplitChanDirections(ref stated, ref chain, ref ins, ref outs);

            Assert.AreEqual(type, stated);
            CollectionAssert.AreEqual(directions, chain);
        }
    }

    [TestMethod]
    public void AFuncsOwnPositionsStandBesideItsType()
    {
        Type type = typeof(Func<RecvChanᴅ<nint>, slice<RecvChanᴅ<nint>>, SendChanᴅ<nint>>);
        GoChanDir[]? chain = null, ins = null, outs = null;
        GoReflect.SplitChanDirections(ref type, ref chain, ref ins, ref outs);

        Assert.AreEqual(typeof(Func<channel<nint>, slice<RecvChanᴅ<nint>>, channel<nint>>), type);
        CollectionAssert.AreEqual(new[] { GoChanDir.Recv, GoChanDir.Unstamped }, ins);
        CollectionAssert.AreEqual(new[] { GoChanDir.Send }, outs);
        Assert.AreEqual(typeof(Func<RecvChanᴅ<nint>, slice<RecvChanᴅ<nint>>, SendChanᴅ<nint>>), GoReflect.StateChanDirections(type, null, ins, outs));
    }

    // An interface value as reflect.Type's: an adapter over a pointer, which is what makes it one type.
    private sealed class TypeValue(Type type, params GoChanDir[] chain) : IжAdapter, ISharedGoType
    {
        private readonly ж<nint> m_pointer = new StandardBox<nint>(0);

        public object? Box => m_pointer;

        public SharedGoType? Shared { get; init; } = new(type, "DeclaredTypeTests", chain.Length == 0 ? null : chain, null, null, SharedTypeSource.Program);

        public @string TypeName => GoReflect.GoTypeName(type);

        internal TypeValue Entered()
        {
            Shared!.Enter(this);
            return this;
        }
    }

    [TestMethod]
    public void APlainTypeMeetsEachNamedOneAndTwoNamedOnesDiffer()
    {
        _ = Declared; // A program that names no such type asks for none of this.

        Type plainType = typeof(slice<channel<nint>>);

        Assert.IsTrue(GoReflect.TypesMeet(plainType, Recvs) && GoReflect.TypesMeet(Sends, plainType));
        Assert.IsFalse(GoReflect.TypesMeet(Recvs, Sends));
        Assert.IsFalse(GoReflect.TypesMeet(plainType, typeof(slice<channel<@string>>)));

        // Each position is asked by itself.
        Assert.IsTrue(GoReflect.TypesMeet(typeof(map<RecvChanᴅ<nint>, channel<nint>>), typeof(map<channel<nint>, SendChanᴅ<nint>>)));
        Assert.IsFalse(GoReflect.TypesMeet(typeof(map<RecvChanᴅ<nint>, channel<nint>>), typeof(map<SendChanᴅ<nint>, channel<nint>>)));

        TypeValue plain = new(plainType), receives = new(Recvs), sends = new(Sends);

        Assert.IsTrue(AreEqual((object)plain, receives) && AreEqual((object)sends, plain) && AreEqual((object)plain, plain));
        Assert.IsFalse(AreEqual((object)receives, sends));
        Assert.AreEqual(plain.Shared!.Hash, receives.Shared!.Hash);
        Assert.AreEqual(plain.Shared.Hash, sends.Shared!.Hash);
    }

    [TestMethod]
    public void AChannelTypeByItselfHasItsDirection()
    {
        _ = Declared;

        TypeValue both = new(typeof(channel<nint>)), receive = new(typeof(channel<nint>), GoChanDir.Recv);

        Assert.IsFalse(AreEqual((object)both, receive));

        SharedGoType element(params GoChanDir[] chain) => new(typeof(channel<nint>), "", chain.Length == 0 ? null : chain, null, null, SharedTypeSource.Container);

        Assert.IsTrue(element().MayBe(element(GoChanDir.Recv)));
        Assert.IsFalse(element(GoChanDir.Send).MayBe(element(GoChanDir.Recv)));
    }

    [TestMethod]
    public void AMapAsksInEachOperationWhatEqualityAsks()
    {
        _ = Declared;

        TypeValue receives = new TypeValue(Recvs).Entered(), sends = new TypeValue(Sends).Entered(), plain = new TypeValue(typeof(slice<channel<nint>>)).Entered();

        // Two named ones have an entry each, and the plain one shares the first of them.
        foreach (TypeValue[] order in (TypeValue[][])[[receives, sends], [sends, receives]])
        {
            map<object, nint> m = new() { [order[0]] = 0, [order[1]] = 1 };

            Assert.AreEqual(0, m[plain]);
            m[plain] = 5;
            Assert.AreEqual(2, m.Count);
            Assert.AreEqual(5, m[order[0]]);
            Assert.AreEqual(1, m[order[1]]);
            Assert.IsTrue(m.Remove(plain) && !m.ContainsKey(order[0]) && m.ContainsKey(order[1]) && m.ContainsKey(plain));
        }

        // The plain one shares its entry with whichever comes first, and the entry keeps its key.
        map<object, nint> shared = new() { [plain] = 1 };

        shared[sends] += 5;
        Assert.AreEqual(1, shared.Count);
        Assert.AreEqual(6, shared[plain]);
        Assert.AreEqual(6, shared[receives]);
        Assert.IsTrue(shared.Remove(receives) && shared.Count == 0);

        // The exact entry comes first where another one is equal too.
        map<object, nint> exact = new() { [receives] = 1, [sends] = 2 };

        Assert.AreEqual(2, exact[sends]);
        Assert.IsTrue(exact.Remove(sends) && exact[receives] == 1);
        Assert.IsFalse(exact.ContainsKey(sends));
    }
}
