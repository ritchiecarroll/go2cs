// InterfaceWordNumberTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;
using Eface = GolibTests.InterfaceHeaderBoxTests.Eface;

namespace GolibTests;

/// <summary>
/// The NUMBERS of an interface's two words. reflect2 and goccy/go-json key their type caches on <c>uintptr(type word)</c>,
/// so a type's word keeps one number for the life of the process, whatever the collector moves. The Data word of a value
/// that is itself one pointer in Go is that pointer's number: what <c>unsafe.Pointer(p)</c> answers for a pointer, and for
/// a map, channel or func what <c>*(*unsafe.Pointer)(unsafe.Pointer(&amp;x))</c> loads from the variable.
/// </summary>
/// <remarks>Before this every word had its box's transient slot address, which changes after a collection.</remarks>
[TestClass]
public class InterfaceWordNumberTests
{
    private struct Holder
    {
        public @string S;
        public nint N;
    }

    private static Eface Header(object? value)
    {
        heap(value, out ж<object?> box);
        return box.Reinterpret<object?, Eface>().Value;
    }

    private static array<@unsafe.Pointer> Words(object? value)
    {
        heap(value, out ж<object?> box);
        return @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(box)).Value;
    }

    private static nuint Number(@unsafe.Pointer? word) => ((uintptr)word!).Value;

    // Garbage between live objects, then a compacting collection: what moves the boxes the old numbers named.
    private static void Move()
    {
        for (int i = 0; i < 3; i++)
        {
            object[] churn = [.. Enumerable.Range(0, 20_000).Select(static n => (object)new byte[n % 200])];
            GC.KeepAlive(churn);
            GC.Collect(GC.MaxGeneration, GCCollectionMode.Forced, blocking: true, compacting: true);
        }
    }

    [TestMethod]
    public void ATypeWordKeepsItsNumberAcrossACollection()
    {
        object[] values = [(@string)"", (nint)1, new Holder(), default(slice<nint>), new map<@string, nint>()];
        nuint[] before = [.. values.Select(static value => Number(Header(value).rtype))];

        Move();

        for (int i = 0; i < values.Length; i++)
        {
            Assert.AreEqual(before[i], Number(Header(values[i]).rtype), $"{values[i].GetType().Name}: the header struct's type word");
            Assert.AreEqual(before[i], Number(Words(values[i])[0]), $"{values[i].GetType().Name}: word 0 of [2]unsafe.Pointer");
        }
    }

    [TestMethod]
    public void APointersDataWordIsTheNumberUnsafePointerAnswers()
    {
        heap(new Holder { S = "s" }, out ж<Holder> bearing);
        heap((nint)7, out ж<nint> plain);

        Assert.AreEqual(Number(@unsafe.Pointer.FromPinnedBox(bearing)), Number(Header(bearing).data), "*struct with a string");
        Assert.AreEqual(Number(@unsafe.Pointer.FromPinnedBox(plain)), Number(Header(plain).data), "*int");
        Assert.AreEqual((nuint)0, Number(Header(go.ж<nint>.NilBox).data), "(*int)(nil)");
    }

    // The three ways a Go program reads a map's or channel's one word: from the variable, from an interface, through reflect.
    private static void OneNumber(string name, object value, object sameAgain)
    {
        nuint loaded = Number(@unsafe.Pointer.OfWordValue(value));

        Assert.AreNotEqual((nuint)0, loaded, name);
        Assert.AreEqual(loaded, Number(@unsafe.Pointer.OfWordValue(sameAgain)), $"{name}: two loads");
        Assert.AreEqual(loaded, Number(Header(value).data), $"{name}: the Data word");
        Assert.AreEqual(loaded, Number(Words(value)[1]), $"{name}: word 1 of [2]unsafe.Pointer");
        Assert.AreEqual(loaded, reflect.ValueOf(value).Pointer().Value, $"{name}: reflect.Value.Pointer");
        Assert.IsTrue(@unsafe.Pointer.OfWordValue(value).Equals(Header(sameAgain).data), $"{name}: ==");

        Move();

        Assert.AreEqual(loaded, Number(@unsafe.Pointer.OfWordValue(sameAgain)), $"{name}: a load after a collection");
        Assert.AreEqual(loaded, Number(Header(value).data), $"{name}: the Data word after a collection");
    }

    [TestMethod]
    public void AMapHasOneNumber()
    {
        map<@string, nint> m = new() { ["a"] = 1 };
        map<@string, nint> other = new() { ["a"] = 1 };

        OneNumber("map[string]int", m, m);
        Assert.AreNotEqual(Number(Header(m).data), Number(Header(other).data), "two maps");
    }

    [TestMethod]
    public void AChannelHasOneNumber()
    {
        channel<nint> c = new(1);

        OneNumber("chan int", c, c);
        Assert.AreNotEqual(Number(Header(c).data), Number(Header(new channel<nint>(1)).data), "two channels");
    }

    [TestMethod]
    public void ANilMapOrChannelIsZero()
    {
        foreach (object value in new object[] { default(map<@string, nint>), default(channel<nint>) })
        {
            Assert.AreEqual((nuint)0, Number(Header(value).data), value.GetType().Name);
            Assert.IsTrue(Header(value).data == nil, value.GetType().Name);
            Assert.AreEqual((nuint)0, Number(@unsafe.Pointer.OfWordValue(value)), value.GetType().Name);
        }
    }

    [TestMethod]
    public void AFuncsDataWordIsTheWordOfTheFunc()
    {
        nint captured = 1;
        Func<nint> fn = () => captured++;

        Assert.AreEqual(Number(@unsafe.Pointer.OfFunc(fn)), Number(Header(fn).data));
        Assert.IsTrue(Header(fn).data.Equals(Header(fn).data), "two reads of one func's word");
    }

    [TestMethod]
    public void AFuncLoadedThroughAPointerIsItsDataWord()
    {
        nint captured = 1;
        Func<nint> fn = () => captured++;
        @unsafe.Pointer loaded = @unsafe.Pointer.OfWordValue(fn), data = Header(fn).data;

        Assert.AreEqual(Number(data), Number(loaded), "one number");
        Assert.IsTrue(loaded.Equals(data) && data.Equals(loaded), "==");
        Assert.AreEqual(data.GetHashCode(), loaded.GetHashCode(), "one map key");
        Assert.IsTrue(loaded.Equals(@unsafe.Pointer.OfFunc(fn)), "the word the converter reads from &f");
    }

    [TestMethod]
    public void AFuncsWordIsStoredAndLoadedAsTheSameWord()
    {
        nint captured = 1;
        Func<nint> fn = () => captured++;

        foreach (@unsafe.Pointer word in new[] { @unsafe.Pointer.OfWordValue(fn), Header(fn).data })
        {
            // Go's var w uintptr; *(*unsafe.Pointer)(unsafe.Pointer(&w)) = word
            heap(default(nuint), out ж<nuint> w);
            ж<@unsafe.Pointer> slot = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(w));
            @unsafe.Pointer.StoreWord(slot, word);

            Assert.AreEqual(GoFuncCookie.Of(fn), w.ValueSlot, "the number in memory is the func's word");
            Assert.AreEqual(GoFuncCookie.Of(fn), Number(@unsafe.Pointer.LoadWord(slot)), "the load answers it back");
            Assert.AreEqual(GoFuncCookie.Of(fn), Number(@unsafe.Add(word, (uintptr)(nuint)0)), "unsafe.Add(word, 0)");
        }
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static void ReadTypeWordsOfClosures(int count)
    {
        for (int i = 0; i < count; i++)
        {
            nint captured = i;
            Func<nint> fn = () => captured;
            Assert.AreNotEqual((nuint)0, Number(Header(fn).rtype));
        }
    }

    [TestMethod]
    public void ACollectedClosureLeavesNoFuncWordRow()
    {
        const int Closures = 5_000;
        int before = GoFuncCookie.ClosureRows;

        ReadTypeWordsOfClosures(Closures);
        Assert.IsTrue(GoFuncCookie.ClosureRows > before, "a header read mints a func's word, or this arm measures nothing");

        Move();
        GC.WaitForPendingFinalizers();

        Assert.IsTrue(GoFuncCookie.ClosureRows - before < Closures / 10, $"{GoFuncCookie.ClosureRows - before} of {Closures} rows left after the closures were collected");
    }

    [TestMethod]
    public void AnUnsafePointerIsItsOwnDataWord()
    {
        heap(new Holder { S = "s" }, out ж<Holder> box);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(box);

        Assert.IsTrue(Header(p).data.Equals(p), "==");
        Assert.AreEqual(Number(p), Number(Header(p).data), "uintptr");
        Assert.AreEqual(Number(p), Number(Words(p)[1]), "word 1 of [2]unsafe.Pointer");
        Assert.IsTrue(Header(@unsafe.Pointer.Nil).data == nil, "nil");

        foreach (@unsafe.Pointer value in new[] { p, @unsafe.Pointer.Nil })
        {
            heap<object?>(value, out ж<object?> source);
            heap<object?>(null, out ж<object?> target);
            HeaderStore.Store(target.Reinterpret<object?, Eface>(), source.Reinterpret<object?, Eface>().Value);

            Assert.IsInstanceOfType(target.ValueSlot, typeof(@unsafe.Pointer), "the round trip keeps the type, nil or not");
            Assert.IsTrue(((@unsafe.Pointer)target.ValueSlot!).Equals(value), "the round trip keeps the pointer");
        }
    }

    // go2cs-gen's two shapes over one unsafe.Pointer, with the same one-argument constructor: `type UP unsafe.Pointer`, whose
    // value IS the pointer, and `type SU struct{ U unsafe.Pointer }`, whose value is a struct (protobuf's `type pointer
    // struct{ p unsafe.Pointer }`). Only the definition the marker names tells them apart.
    [GoType("global::go.unsafe_package.Pointer")]
    private readonly struct NamedWord(@unsafe.Pointer value)
    {
        private readonly @unsafe.Pointer m_value = value;

        public @unsafe.Pointer Value => m_value;
    }

    [GoType]
    private struct WordHolder(@unsafe.Pointer U = default!)
    {
        public @unsafe.Pointer U = U;
    }

    [GoType]
    private struct WordAndNumber(@unsafe.Pointer U = default!, nint N = default)
    {
        public @unsafe.Pointer U = U;
        public nint N = N;
    }

    private static T RoundTrip<T>(T value, object? over = null)
    {
        heap<object?>(value, out ж<object?> source);
        heap(over, out ж<object?> target);
        HeaderStore.Store(target.Reinterpret<object?, Eface>(), source.Reinterpret<object?, Eface>().Value);
        Assert.IsInstanceOfType(target.ValueSlot, typeof(T));
        return (T)target.ValueSlot!;
    }

    [TestMethod]
    public void AStructHoldingAnUnsafePointerIsNotADefinedPointer()
    {
        heap(new Holder { S = "s" }, out ж<Holder> box);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(box);

        Assert.IsFalse(Header(new WordHolder(p)).data == nil, "a live pointer in a struct is not a nil word");
        Assert.IsTrue(RoundTrip(new WordHolder(p)).U.Equals(p), "the struct keeps its pointer");
        Assert.IsFalse(Header(new WordAndNumber(p, 2)).data == nil, "two fields");
        Assert.IsTrue(RoundTrip(new WordAndNumber(p, 2)) is { N: 2 } both && both.U.Equals(p), "two fields keep both");

        Assert.IsTrue(Header(default(WordHolder)).data == nil, "Go stores a one-pointer struct directly, so a nil one is a nil word");
        Assert.IsTrue(RoundTrip(default(WordHolder), over: new WordHolder(p)).U == nil, "a nil one over a live one");

        Assert.AreEqual(Number(p), Number(Header(new NamedWord(p)).data), "a defined pointer is the pointer it holds");
        Assert.IsTrue(RoundTrip(new NamedWord(p)).Value.Equals(p), "a defined pointer keeps its pointer");
        Assert.IsTrue(Header(default(NamedWord)).data == nil, "a nil defined pointer");
    }

    [TestMethod]
    public void AWordThatIsNotItsMapsNumberNamesNoMap()
    {
        map<@string, nint> m = new() { ["a"] = 1 };
        @unsafe.Pointer moved = @unsafe.Add(@unsafe.Pointer.OfWordValue(m), (uintptr)(nuint)1);

        Assert.AreEqual((nint)1, ((map<@string, nint>)Pack(Header(m).rtype, @unsafe.Pointer.OfWordValue(m))!)["a"], "the map's own word");
        Assert.ThrowsException<PanicException>(() => Pack(Header(m).rtype, moved), "a word moved off the map");
        Assert.IsNull(InterfaceHeaders.OneWordValueOf(new map<@string, nint>(), Number(@unsafe.Pointer.OfWordValue(m))), "a map carried beside another map's number");
    }

    private delegate nint OtherFunc();

    private static object? Pack(@unsafe.Pointer rtype, @unsafe.Pointer data)
    {
        heap<object?>(null, out ж<object?> target);
        HeaderStore.Store(target.Reinterpret<object?, Eface>(), new Eface { rtype = rtype, data = data });
        return target.ValueSlot;
    }

    [TestMethod]
    public void AWordLoadedFromAVariableIsPackedAsItsDataWordIs()
    {
        nint captured = 42;
        Func<nint> fn = () => captured;
        map<@string, nint> m = new() { ["a"] = 1 };
        channel<nint> c = new(1);

        Assert.AreSame(fn, Pack(Header(fn).rtype, @unsafe.Pointer.OfWordValue(fn)), "func, loaded through a pointer");
        Assert.AreSame(fn, Pack(Header(fn).rtype, @unsafe.Pointer.OfFunc(fn)), "func, the number alone");
        Assert.IsTrue(Pack(Header(c).rtype, @unsafe.Pointer.OfWordValue(c)) is channel<nint> back && back == c, "chan");

        map<@string, nint> packed = (map<@string, nint>)Pack(Header(m).rtype, @unsafe.Pointer.OfWordValue(m))!;
        packed["z"] = 9;
        Assert.AreEqual((nint)9, m["z"], "the packed map is the map, not a copy");
    }

    [TestMethod]
    public void AFuncWordIsPackedAsAnotherFuncType()
    {
        nint captured = 42;
        Func<nint> fn = () => captured;
        OtherFunc other = () => 0;

        foreach (@unsafe.Pointer word in new[] { Header(fn).data, @unsafe.Pointer.OfWordValue(fn), @unsafe.Pointer.OfFunc(fn) })
            Assert.AreEqual((nint)42, ((OtherFunc)Pack(Header(other).rtype, word)!)());
    }

    [TestMethod]
    public void AWordMovedOffAFuncIsStillRefused()
    {
        nint captured = 42;
        Func<nint> fn = () => captured;
        @unsafe.Pointer moved = @unsafe.Add(@unsafe.Pointer.OfWordValue(fn), (uintptr)1);

        Assert.ThrowsException<PanicException>(() => Pack(Header(fn).rtype, moved));
    }

    [TestMethod]
    public void AFuncReboundAsAnotherFuncTypeKeepsItsWord()
    {
        nint captured = 42;
        Func<nint> fn = () => captured;
        OtherFunc rebound = GoFuncCookie.Func<OtherFunc>(GoFuncCookie.Of(fn));

        Assert.AreEqual((nint)42, rebound());
        Assert.AreEqual(GoFuncCookie.Of(fn), GoFuncCookie.Of(rebound), "one funcval under two func types");
        Assert.AreSame(fn, GoFuncCookie.Func<Func<nint>>(GoFuncCookie.Of(rebound)), "and back");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static OtherFunc ReboundOverAFuncNobodyHolds()
    {
        nint captured = 42;
        Func<nint> fn = () => captured;
        return GoFuncCookie.Func<OtherFunc>(GoFuncCookie.Of(fn));
    }

    [TestMethod]
    public void AReboundFuncsWordResolvesAfterItsFirstFuncIsDropped()
    {
        OtherFunc rebound = ReboundOverAFuncNobodyHolds();
        nuint word = GoFuncCookie.Of(rebound);

        Move();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        Assert.AreEqual((nint)42, GoFuncCookie.Func<Func<nint>>(word)());
        GC.KeepAlive(rebound);
    }

    private static void Put<T>(ж<T> variable, @unsafe.Pointer? word) =>
        @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(variable)), word);

    [TestMethod]
    public void ANilDataWordIsTheZeroOfAOneWordType()
    {
        map<@string, nint> m = new() { ["a"] = 1 };
        channel<nint> c = new(1);
        @unsafe.Pointer nilMapWord = Header(default(map<@string, nint>)).data;

        Assert.IsTrue(((map<@string, nint>)Pack(Header(m).rtype, null!)!) == nil, "map");
        Assert.IsTrue(((channel<nint>)Pack(Header(c).rtype, null!)!) == nil, "chan");
        Assert.IsTrue(((channel<nint>)Pack(Header(c).rtype, nilMapWord)!) == nil, "a nil map's word under a chan type");
        Assert.IsTrue((ж<nint>)Pack(Header(Ꮡ((nint)1)).rtype, nilMapWord)! == nil, "a nil map's word under *int");
    }

    [TestMethod]
    public void AOneWordVariableTakesNilAndAnothersWord()
    {
        map<@string, nint> m = new() { ["a"] = 1 };
        heap(m, out ж<map<@string, nint>> map);
        Put(map, null);
        Assert.IsTrue(map.ValueSlot == nil, "nil into a map variable");
        Put(map, Header(m).data);
        Assert.AreEqual((nint)1, map.ValueSlot["a"], "a map's Data word");

        channel<nint> c = new(1);
        heap(c, out ж<channel<nint>> chan);
        Put(chan, null);
        Assert.IsTrue(chan.ValueSlot == nil, "nil into a chan variable");
        Put(chan, Header(c).data);
        Assert.IsTrue(chan.ValueSlot == c, "a chan's Data word");

        nint captured = 42;
        Func<nint> fn = () => captured;
        heap<OtherFunc>(null!, out ж<OtherFunc> other);
        Put(other, @unsafe.Pointer.OfWordValue(fn));
        Assert.AreEqual((nint)42, other.ValueSlot(), "a func's word into a variable of another func type");
        Put(other, null);
        Assert.IsNull(other.ValueSlot, "nil into a func variable");
    }

    [TestMethod]
    public void AMapIsStillReadThroughItsDataWord()
    {
        // go2cs's own door, no Go program's: the word also names the box that holds the map (KnownIssues, limit 3).
        map<@string, nint> m = new() { ["a"] = 1 };

        Assert.AreEqual((nint)1, @unsafe.Pointer.To<map<@string, nint>>(Header(m).data).ValueSlot["a"]);
    }

    [TestMethod]
    public void AMapOrChannelSurvivesTheHeaderRoundTrip()
    {
        map<@string, nint> m = new() { ["a"] = 1 };

        foreach (object value in new object[] { m, default(map<@string, nint>), new channel<nint>(1), default(channel<nint>) })
        {
            heap(value, out ж<object?> source);
            heap<object?>(null, out ж<object?> target);
            HeaderStore.Store(target.Reinterpret<object?, Eface>(), source.Reinterpret<object?, Eface>().Value);

            Assert.IsInstanceOfType(target.ValueSlot, value.GetType());
            Assert.AreEqual(Number(@unsafe.Pointer.OfWordValue(value)), Number(@unsafe.Pointer.OfWordValue(target.ValueSlot)), value.GetType().Name);
        }
    }
}
