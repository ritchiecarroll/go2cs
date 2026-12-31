// HeaderReadersTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using reflect = go.reflect_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// One header pointer read by several goroutines at once, which in Go is several loads of one word:
/// <c>i := (*iface)(unsafe.Pointer(&amp;key))</c> read in each goroutine that hashes the key (xsync's MapOf).
/// </summary>
/// <remarks>
/// Every view here builds its words when it is read, and wrote them again at each read, beside a copy it compares them with to
/// find a store that nothing committed. A second reader met a half written pair and was refused for a store no one had made.
/// Each test has four threads read one view, a view made anew in some rounds and kept in the others, over a variable that
/// changes between the rounds. What stays: a store that nothing commits is refused by name at the next read.
/// </remarks>
[TestClass]
public class HeaderReadersTests
{
    private const int Readers = 4;
    private const int Rounds = 400;
    private const int Reads = 60;

    [ClassInitialize]
    public static void RegisterStandInProvider(TestContext context) => InterfaceHeaderBoxTests.RegisterStandInProvider(context);

    public struct Eface
    {
        public @unsafe.Pointer rtype;
        public @unsafe.Pointer data;
    }

    public struct NumberFirst
    {
        public uintptr typ;
        public @unsafe.Pointer word;
    }

    public struct TypePart
    {
        public nuint size;
    }

    public struct TypedFirst
    {
        public ж<TypePart> typ;
        public @unsafe.Pointer word;
    }

    public struct Itab
    {
        public @unsafe.Pointer ignore;
        public @unsafe.Pointer rtype;
    }

    public struct Iface
    {
        public ж<Itab> itab;
        public @unsafe.Pointer data;
    }

    public struct SliceWords
    {
        public @unsafe.Pointer Data;
        public nint Len;
        public nint Cap;
    }

    public struct SliceNumbers
    {
        public uintptr Data;
        public nint Len;
        public nint Cap;
    }

    public struct StringWords
    {
        public @unsafe.Pointer Data;
        public nint Len;
    }

    public struct StringNumbers
    {
        public uintptr Data;
        public nint Len;
    }

    public struct TypedSlice
    {
        public ж<byte> array;
        public nint len;
        public nint cap;
    }

    private static nuint Number(@unsafe.Pointer word) => word is null || word.IsNull ? 0 : word.Value.Value;

    // before(round) changes the variable and makes the view, alone; then every reader calls read(round) at once.
    private static void Race(Action<int> before, Action<int> read)
    {
        ConcurrentQueue<Exception> failures = new();
        using Barrier barrier = new(Readers, phase =>
        {
            if (phase.CurrentPhaseNumber % 2 == 0 && failures.IsEmpty)
                before((int)(phase.CurrentPhaseNumber / 2));
        });

        Thread[] readers = new Thread[Readers];

        for (int i = 0; i < Readers; i++)
        {
            readers[i] = new Thread(() =>
            {
                for (int round = 0; round < Rounds; round++)
                {
                    barrier.SignalAndWait();

                    try
                    {
                        for (int n = 0; n < Reads && failures.IsEmpty; n++)
                            read(round);
                    }
                    catch (Exception failure)
                    {
                        failures.Enqueue(failure);
                    }

                    barrier.SignalAndWait();
                }
            });

            readers[i].Start();
        }

        foreach (Thread reader in readers)
            reader.Join();

        Assert.IsTrue(failures.IsEmpty, failures.TryPeek(out Exception? first) ? $"{failures.Count} readers failed: {first}" : "");
    }

    // A view of variable, kept for four rounds and then made anew.
    private static void RaceView<T, TView>(ж<T> variable, Func<int, T> valueOf, Action<int, ж<TView>> read)
    {
        ж<TView>? view = null;

        Race(round =>
        {
            variable.ValueSlot = valueOf(round);

            if (round % 4 == 0)
                view = variable.Reinterpret<T, TView>();
        }, round => read(round, view!));
    }

    private static readonly ж<long> s_pointer = new StandardBox<long>(5L);

    private static object? Held(int round) => (round % 5) switch { 0 => (long)round, 1 => (@string)"go", 2 => s_pointer, 3 => null, _ => (double)round };

    private static void SameType(object? held, bool nil)
    {
        if (nil != held is null)
            throw new InvalidOperationException($"the type word is nil: {nil}, over {held ?? "nil"}");
    }

    [TestMethod]
    public void AnInterfaceIsReadAsTwoPointers() => RaceView<object?, Eface>(new StandardBox<object?>(default(object?)!), Held, static (round, view) =>
    {
        SameType(Held(round), Number(view.Value.rtype) == 0);

        if (round % 5 == 0 && @unsafe.Pointer.To<long>(view.Value.data).Value != round)
            throw new InvalidOperationException("another round's value");
    });

    [TestMethod]
    public void AnInterfaceIsReadAsANumberAndAPointer() => RaceView<object?, NumberFirst>(new StandardBox<object?>(default(object?)!), Held, static (round, view) =>
        SameType(Held(round), view.Value.typ.Value == 0));

    [TestMethod]
    public void AnInterfaceIsReadAsATypeAndAPointer() => RaceView<object?, TypedFirst>(new StandardBox<object?>(default(object?)!), Held, static (round, view) =>
        SameType(Held(round), view.Value.typ is null || ((INilPointer)view.Value.typ).IsNilPointer));

    [TestMethod]
    public void AnInterfaceWithMethodsIsReadThroughItsItab()
    {
        InterfaceHeaderBoxTests.Marked marked = new(3);

        RaceView<InterfaceHeaderBoxTests.IMarker?, Iface>(new StandardBox<InterfaceHeaderBoxTests.IMarker?>(default(InterfaceHeaderBoxTests.IMarker?)!), round => round % 2 == 0 ? marked : null, static (round, view) =>
            SameType(round % 2 == 0 ? "marked" : null, view.Value.itab is null || ((INilPointer)view.Value.itab).IsNilPointer));
    }

    [TestMethod]
    public void AnInterfaceIsReadAsAnArrayOfTwoPointers()
    {
        ж<object?> variable = new StandardBox<object?>(default(object?)!);
        ж<array<@unsafe.Pointer>>? view = null;

        Race(round =>
        {
            variable.ValueSlot = Held(round);

            if (round % 4 == 0)
                view = @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(variable));
        }, round => SameType(Held(round), Number(view!.Value[0]) == 0));
    }

    [TestMethod]
    public void AReflectValueIsReadAsItsWords() => RaceView<reflect.Value, Eface>(new StandardBox<reflect.Value>(default(reflect.Value)!), static round => reflect.ValueOf(Held(round)!), static (round, view) =>
        SameType(Held(round), Number(view.Value.rtype) == 0));

    [TestMethod]
    public void AHeaderIsReadAsTheInterfaceItNames()
    {
        ж<object?> number = new StandardBox<object?>(7L), text = new StandardBox<object?>((@string)"go");
        ж<Eface> header = new StandardBox<Eface>(default(Eface)!);
        ж<object?>? view = null;

        Race(round =>
        {
            header.ValueSlot = (round % 2 == 0 ? number : text).Reinterpret<object?, Eface>().Value;

            if (round % 4 == 0)
                view = header.Reinterpret<Eface, object?>();
        }, round =>
        {
            if (round % 2 == 0 ? view!.ValueSlot is not 7L : view!.ValueSlot is not @string)
                throw new InvalidOperationException($"round {round} reads {view.ValueSlot ?? "nil"}");
        });
    }

    private static readonly slice<byte> s_bytes = new(new byte[64]);

    private static slice<byte> Window(int round) => round % 7 == 6 ? default : s_bytes[(round % 5)..(round % 5 + 1 + round % 9)];

    private static void Expect(nint wanted, nint got)
    {
        if (wanted != got)
            throw new InvalidOperationException($"{got} where the variable has {wanted}");
    }

    // The data word is that of the window: equal to the one before it, moved by the distance between them.
    private static readonly nuint s_start = new StandardBox<slice<byte>>(s_bytes).Reinterpret<slice<byte>, SliceNumbers>().Value.Data.Value;
    private static readonly ж<byte> s_pinned = builtin.Ꮡ(s_bytes, 0);
    private static readonly nuint s_pin = ((INilPointer)s_pinned).StableAddress();

    private static void ExpectData(int round, nuint data)
    {
        GC.KeepAlive(s_pinned);
        slice<byte> window = Window(round);
        Expect(window.m_array is null ? 0 : (nint)s_pin + round % 5, (nint)data);
    }

    [TestMethod]
    public void ASliceIsReadAsItsHeader() => RaceView<slice<byte>, SliceWords>(new StandardBox<slice<byte>>(default(slice<byte>)!), Window, static (round, view) =>
    {
        Expect(Window(round).Length, view.Value.Len);
        Expect(Window(round).Capacity, view.Value.Cap);
        ExpectData(round, Number(view.Value.Data));
    });

    [TestMethod]
    public void ASliceIsReadAsReflectsHeader() => RaceView<slice<byte>, SliceNumbers>(new StandardBox<slice<byte>>(default(slice<byte>)!), Window, static (round, view) =>
    {
        Expect(Window(round).Length, view.Value.Len);
        Expect(Window(round).Capacity, view.Value.Cap);
        ExpectData(round, view.Value.Data.Value);
    });

    private static readonly @string s_text = (@string)string.Concat("several goroutines ", Environment.ProcessId.ToString("D9"), " read one header");

    private static @string Text(int round) => round % 7 == 6 ? default : s_text[(round % 5)..(round % 5 + 1 + round % 9)];

    [TestMethod]
    public void AStringIsReadAsItsHeader() => RaceView<@string, StringWords>(new StandardBox<@string>(default(@string)!), Text, static (round, view) =>
    {
        Expect(Text(round).Length, view.Value.Len);

        if (round % 7 != 6)
            Expect(Text(round)[0], view.Value.Data is var data ? @unsafe.Pointer.To<byte>(data).Value : 0);
    });

    [TestMethod]
    public void AStringIsReadAsReflectsHeader()
    {
        nuint start = new StandardBox<@string>(s_text).Reinterpret<@string, StringNumbers>() is var whole ? whole.Value.Data.Value : 0;

        RaceView<@string, StringNumbers>(new StandardBox<@string>(default(@string)!), Text, (round, view) =>
        {
            Expect(Text(round).Length, view.Value.Len);
            Expect(round % 7 == 6 ? 0 : (nint)start + round % 5, (nint)view.Value.Data.Value);
        });

        GC.KeepAlive(whole);
    }

    [TestMethod]
    public void ASliceIsReadAsAStringsHeader() => RaceView<slice<byte>, StringNumbers>(new StandardBox<slice<byte>>(default(slice<byte>)!), Window, static (round, view) =>
    {
        Expect(Window(round).Length, view.Value.Len);
        ExpectData(round, view.Value.Data.Value);
    });

    [TestMethod]
    public void ABytesSliceIsReadAsAString() => RaceView<slice<byte>, @string>(new StandardBox<slice<byte>>(default(slice<byte>)!), Window, static (round, view) =>
        Expect(Window(round).Length, view.Value.Length));

    [TestMethod]
    public void AHeaderIsReadAsTheSliceItNames() => RaceView<TypedSlice, slice<byte>>(new StandardBox<TypedSlice>(default(TypedSlice)!), static round =>
    {
        slice<byte> window = Window(round);
        return new TypedSlice { array = window.m_array is null ? null! : builtin.Ꮡ(window, 0), len = window.Length, cap = window.Capacity };
    }, static (round, view) =>
    {
        Expect(Window(round).Length, view.Value.Length);
        Expect(Window(round).Capacity, view.Value.Capacity);
    });

    [TestMethod]
    public void AHeaderWithAnUnsafePointerIsReadAsTheSliceItNames() => RaceView<SliceWords, slice<byte>>(new StandardBox<SliceWords>(default(SliceWords)!), static round =>
        new StandardBox<slice<byte>>(Window(round)).Reinterpret<slice<byte>, SliceWords>().Value, static (round, view) =>
    {
        Expect(Window(round).Length, view.Value.Length);
        Expect(Window(round).Capacity, view.Value.Capacity);
    });

    [TestMethod]
    public void AVariableThatDoesNotChangeHasOneDataWord()
    {
        ж<object?> variable = new StandardBox<object?>(12L);
        ж<Eface> header = variable.Reinterpret<object?, Eface>();
        ж<array<@unsafe.Pointer>> words = @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(variable));

        // Go loads one word twice. Each read made a copy of the value, so `h.data == h.data` was false.
        Assert.AreSame(header.Value.data, header.Value.data);
        Assert.AreSame(words.Value[1], words.Value[1]);

        @unsafe.Pointer before = header.Value.data;
        variable.ValueSlot = 13L;
        Assert.AreNotSame(before, header.Value.data);
        Assert.AreEqual(13L, @unsafe.Pointer.To<long>(header.Value.data).Value);
    }

    [TestMethod]
    public void AStoreNothingCommitsIsRefusedByEveryReader()
    {
        ж<object?> variable = new StandardBox<object?>(12L);
        ж<Eface> header = variable.Reinterpret<object?, Eface>();
        _ = header.Value;

        // `p := &h.rtype; *p = nil` as a ref to the field gives it: no setter, and nothing that commits.
        header.Value.rtype = null!;

        for (int i = 0; i < 3; i++)
            StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = header.Value).Message, "interface header written through a reinterpretation");

        ж<slice<byte>> slice = new StandardBox<slice<byte>>(s_bytes);
        ж<SliceWords> sliceHeader = slice.Reinterpret<slice<byte>, SliceWords>();
        _ = sliceHeader.Value;
        sliceHeader.Value.Len = 3;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = sliceHeader.Value).Message, "slice header written through a reinterpretation");

        ж<@string> text = new StandardBox<@string>(s_text);
        ж<StringNumbers> textHeader = text.Reinterpret<@string, StringNumbers>();
        _ = textHeader.Value;
        textHeader.Value.Len = 3;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = textHeader.Value).Message, "string header written through a reinterpretation");

        ж<reflect.Value> value = new StandardBox<reflect.Value>(reflect.ValueOf(12L));
        ж<Eface> valueHeader = value.Reinterpret<reflect.Value, Eface>();
        _ = valueHeader.Value;
        valueHeader.Value.rtype = null!;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = valueHeader.Value).Message, "interface header not stored");

        ж<array<@unsafe.Pointer>> words = @unsafe.Pointer.To<array<@unsafe.Pointer>>(@unsafe.Pointer.FromPinnedBox(variable));
        _ = words.Value;
        words.Value[0] = null!;
        StringAssert.Contains(Assert.ThrowsException<PanicException>(() => _ = words.Value).Message, "interface words written through a reinterpretation");
    }
}
