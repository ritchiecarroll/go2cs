// CgoPointersInMemoryTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// <c>p := (**C.char)(C.malloc(n))</c>, and a C struct that is one pointer, at every door a cgo call asks: the memory C is
/// handed is the words themselves, whatever box reads a word there as a pointer.
/// </summary>
[TestClass]
public unsafe class CgoPointersInMemoryTests
{
    // A C struct { char *name; }.
    [GoCgoStruct]
    public struct One
    {
        public ж<sbyte> Name;

        public static ref ж<sbyte> ᏑName(ref One s) => ref s.Name;
    }

    private const string StoredIntoC = "storing a Go pointer into C memory is refused";

    private static void WithWords(int count, Action<nuint> test)
    {
        nuint words = (nuint)NativeMemory.AllocZeroed((nuint)count, (nuint)sizeof(nuint));

        try
        {
            test(words);
        }
        finally
        {
            NativeMemory.Free((void*)words);
        }
    }

    private static ref nuint Word(nuint words, int index = 0) => ref ((nuint*)words)[index];

    private static ж<T> Converted<T>(nuint memory) => @unsafe.Pointer.To<T>(new @unsafe.Pointer((uintptr)memory));

    private static void AssertPanics(Action action, string text) =>
        StringAssert.Contains(Assert.ThrowsException<PanicException>(action).Message, text);

    [TestMethod]
    public void AVoidPointerToThemIsCsOwn() => WithWords(3, words =>
    {
        ж<ж<sbyte>> p = Converted<ж<sbyte>>(words);
        @unsafe.Pointer pointer = @unsafe.Pointer.FromBox(p);

        Assert.AreEqual((nint)words, GoCgoArgs.PinVoidPointer(pointer, "free").Address(null), "C.free(unsafe.Pointer(p))");
        Assert.AreEqual(words, GoCgoArgs.VoidPointer(pointer, "free"));
        Assert.AreEqual(words, GoCgoArgs.VoidPointerMember(pointer), "a void * member");
        Assert.AreEqual(words, GoCgoArgs.HelperVoidPointer(pointer, "GoBytes"));
        Assert.AreEqual(words + 8, (nuint)GoCgoArgs.PinVoidPointer(@unsafe.Add(pointer, 8), "free").Address(null), "the pointer moved to the second word");
        Assert.AreEqual(words, GoCgoArgs.HelperPointer(@unsafe.Pointer.To<sbyte>(pointer), "GoString"), "the words read as a char *");
        Assert.AreEqual(8, GoCgoArgs.GoBytesOf(pointer, 8, "GoBytes").Length);
    });

    [TestMethod]
    public void TheTypedPointerToThemIsCsOwnAndNotOneWordOfIt() => WithWords(3, words =>
    {
        ж<ж<sbyte>> p = Converted<ж<sbyte>>(words);

        Assert.AreEqual(GoCgoStructPointer.Native, GoCgoArgs.OutParameter(p, "fill", out nuint address, out _));
        Assert.AreEqual(words, address);

        Assert.AreEqual(GoCgoStructPointer.Native, GoCgoArgs.OutParameter(p, "fill", out address, out _, out GoCgoPin pin, out GoCgoWordMirror? mirror));
        Assert.AreEqual(words, address);
        Assert.IsFalse(pin.IsGoMemory);
        Assert.IsNull(mirror);

        Assert.AreEqual(words, GoCgoArgs.PointerMember(p), "a member of a C struct");
    });

    [TestMethod]
    public void AStoreThroughThePointerReachesC() => WithWords(3, words =>
    {
        ж<ж<sbyte>> p = Converted<ж<sbyte>>(words);
        ж<sbyte> text = new NativeBox<sbyte>(words + 16);

        Assert.IsNull(GoCgoArgs.LoadPointer(p));

        GoCgoArgs.StorePointer(p, text);
        Assert.AreEqual(words + 16, Word(words));
        Assert.IsTrue(GoCgoArgs.LoadPointer(p) == text);

        Word(words) = words + 8;
        Assert.AreEqual(words + 8, GoCgoArgs.PointerMember(GoCgoArgs.LoadPointer(p)), "what C wrote there is read");

        AssertPanics(() => GoCgoArgs.StorePointer(p, new StandardBox<sbyte>(1)), StoredIntoC);
        Assert.AreEqual(words + 8, Word(words));

        // The pointer itself, stored into C's memory.
        ж<@unsafe.Pointer> slot = Converted<@unsafe.Pointer>(words);
        @unsafe.Pointer.StoreWord(slot, @unsafe.Pointer.FromBox(Converted<ж<sbyte>>(words + 8)));
        Assert.AreEqual(words + 8, Word(words));
    });

    [TestMethod]
    public void AStructOfOnePointerIsCsOwn() => WithWords(3, words =>
    {
        ж<One> one = Converted<One>(words);
        ж<sbyte> text = new NativeBox<sbyte>(words + 16);
        GoCgoImages images = default;

        Assert.AreEqual(GoCgoStructPointer.Native, GoCgoArgs.StructPointer(one, "init", ref images, out nuint address, out _));
        Assert.AreEqual(words, address);
        Assert.AreEqual(words, GoCgoArgs.VoidPointer(@unsafe.Pointer.FromBox(one), "free"));

        // `o.name = text`, which the converter follows with the commit of a store through o.
        Assert.IsNull(one.Value.Name);
        one.cgoPointerField(One.ᏑName, text);
        HeaderStore.Commit(one);
        Assert.AreEqual(words + 16, Word(words));
        Assert.IsTrue(one.cgoPointerField(One.ᏑName) == text);
        AssertPanics(() => one.cgoPointerField(One.ᏑName, new StandardBox<sbyte>(1)), StoredIntoC);

        Assert.AreEqual(GoCgoStructPointer.Native, GoCgoArgs.OutParameter(one.of(One.ᏑName), "fill", out address, out _), "&one.name");
        Assert.AreEqual(words, address);
        Assert.AreEqual(words, GoCgoArgs.VoidPointer(@unsafe.Pointer.FromBox(one.of(One.ᏑName)), "fill"));
    });

    // `(*[4]*C.char)(unsafe.Pointer(p))[1]`.
    [TestMethod]
    public void AnArrayOverThemReadsTheWords() => WithWords(4, words =>
    {
        NativeArrayOpeners.RegisterPointerArray<sbyte>(); // as the program's own module does
        Word(words, 1) = words + 16;
        ж<array<ж<sbyte>>> all = go.array<ж<sbyte>>.AliasPointer(Converted<ж<sbyte>>(words), 4);

        Assert.AreEqual(words + 16, GoCgoArgs.PointerMember(all.at<ж<sbyte>>(1).Value));
    });

    // `uintptr(unsafe.Pointer(p))` says nothing of a Go variable that holds a pointer: p is C's memory after it as before.
    [TestMethod]
    public void TheirNumberLeavesThemCsOwn() => WithWords(2, words =>
    {
        ж<ж<sbyte>> p = Converted<ж<sbyte>>(words);
        @unsafe.Pointer pointer = @unsafe.Pointer.FromBox(p);

        Assert.AreEqual(words, (nuint)((uintptr)pointer).Value);
        Assert.AreEqual(words, (nuint)(void*)pointer);

        Word(words) = words + 8;
        Assert.AreEqual(words + 8, GoCgoArgs.PointerMember(GoCgoArgs.LoadPointer(p)));
    });

    public struct Other
    {
        public ж<int> Number;
    }

    // `fmt.Printf("%p", a)` registers a's number. The memory stays C's: another struct laid over it is stored through as before,
    // and a slice or an array over it is made as before.
    [TestMethod]
    public void TheirAddressPrintedLeavesThemCsOwn() => WithWords(4, words =>
    {
        ж<One> printed = Converted<One>(words);
        ManagedPointerTokens.Register(words, printed);

        ж<Other> other = Converted<Other>(words);
        other.Value.Number = new NativeBox<int>(words + 16);
        HeaderStore.Commit(other);
        Assert.AreEqual(words + 16, Word(words), "a store through another struct of one pointer");
        Assert.AreEqual(words + 16, GoCgoArgs.PointerMember(printed.Value.Name));

        ж<long> number = Converted<long>(words);
        ManagedPointerTokens.Register(words, number);
        @unsafe.Slice(number, 2)[1] = 5;
        Assert.AreEqual((nuint)5, Word(words, 1), "unsafe.Slice((*int64)(p), 2)");
        Assert.IsFalse(GoPointerWords.NamesGoMemory(words));

        // A slice of pointers is a copy of the words: a store into it would be lost, so it is refused.
        AssertPanics(() => @unsafe.Slice(Converted<ж<long>>(words), 2), "elements that hold references are viewed only in a Go slice or array");

        System.GC.KeepAlive((printed, number));
    });

    public struct Pair
    {
        public ж<long> First;

        public static ref ж<long> ᏑFirst(ref Pair p) => ref p.First;
    }

    public struct Outer
    {
        public Pair In;
        public long Count;

        public static ref Pair ᏑIn(ref Outer o) => ref o.In;
    }

    // `&o.in.first`, o a struct laid over memory whose number another pointer registered: the address of the memory, and equal to
    // the same address converted to its type.
    [TestMethod]
    public void AFieldOverMemoryThatAnotherPointerRegisteredIsTheMemory() => WithWords(4, words =>
    {
        object[] registered = [Converted<@unsafe.Pointer>(words), Converted<Outer>(words), Converted<long>(words)];

        foreach (object pointer in registered)
        {
            ManagedPointerTokens.Register(words, pointer);

            ж<ж<long>> field = Converted<Outer>(words).of(Outer.ᏑIn).of(Pair.ᏑFirst);
            @unsafe.Pointer address = @unsafe.Pointer.FromBox(field);
            Assert.AreEqual(words, (nuint)((uintptr)address).Value, $"the number of &o.in.first after a {pointer.GetType()}");
            Assert.IsTrue(@unsafe.Pointer.To<ж<long>>(address) == field, $"(**int64)(unsafe.Pointer(&o.in.first)) after a {pointer.GetType()}");

            ж<Pair> pair = Converted<Pair>(words);
            Assert.AreEqual(words, (nuint)((uintptr)@unsafe.Pointer.FromBox(pair.of(Pair.ᏑFirst))).Value, $"the number of &p.first after a {pointer.GetType()}");
        }

        System.GC.KeepAlive(registered);
    });

    // `*(*unsafe.Pointer)(unsafe.Pointer(p)) = C.word(1)`: a store that no call announces.
    [TestMethod]
    public void AStoreThatNothingAnnouncesIsThereWhenCIsCalled() => WithWords(4, words =>
    {
        ref ж<sbyte> slot = ref Converted<ж<sbyte>>(words).ValueSlot;
        _ = GoCgoArgs.Word(1, "word");
        slot = new NativeBox<sbyte>(words + 16);

        _ = GoCgoArgs.Word(1, "show");
        Assert.AreEqual(words + 16, Word(words), "before a call with a number");

        Converted<ж<sbyte>>(words).ValueSlot = new NativeBox<sbyte>(words + 24);
        Assert.IsTrue(GoCgoArgs.LoadPointer(Converted<ж<sbyte>>(words)) == new NativeBox<sbyte>(words + 24), "before the word is read as a pointer");

        Converted<ж<sbyte>>(words).ValueSlot = new NativeBox<sbyte>(words + 16);
        _ = GoCgoArgs.PinVoidPointer(new @unsafe.Pointer((uintptr)(words + 8)), "show");
        Assert.AreEqual(words + 16, Word(words), "before a call with an unsafe.Pointer");

        // C stored there first: the later store is not written over, and the refusal is said once.
        ref ж<sbyte> late = ref Converted<ж<sbyte>>(words).ValueSlot;
        Word(words) = 5;
        late = new NativeBox<sbyte>(words + 24);
        AssertPanics(() => GoCgoArgs.Word(1, "show"), "was changed before the store could reach it");
        Assert.AreEqual((nuint)5, Word(words));
        _ = GoCgoArgs.Word(1, "show");

        // More views than are remembered, each with a store.
        for (int i = 0; i < 100; i++)
            Converted<ж<sbyte>>(words + (nuint)(i % 4 * 8)).ValueSlot = new NativeBox<sbyte>(words + (nuint)i);

        _ = GoCgoArgs.Word(1, "show");

        for (int i = 0; i < 4; i++)
            Assert.AreEqual(words + (nuint)(96 + i), Word(words, i));
    });

    // The goroutine that stored ends, and no call to C came after the store.
    [TestMethod]
    public void AStoreThatNothingAnnouncesIsThereWhenTheGoroutineHasEnded() => WithWords(2, words =>
    {
        System.Threading.Thread thread = new(() =>
        {
            Converted<ж<sbyte>>(words).ValueSlot = new NativeBox<sbyte>(words + 8);

            // C stored into this one since. Its store stays, and the end of a goroutine refuses nothing.
            ref ж<sbyte> late = ref Converted<ж<sbyte>>(words + 8).ValueSlot;
            Word(words, 1) = 5;
            late = new NativeBox<sbyte>(words);

            GoroutineThreadState.ResetForReuse();
        });

        thread.Start();
        thread.Join();

        Assert.AreEqual(words + 8, Word(words));
        Assert.AreEqual((nuint)5, Word(words, 1));
    });

    // `C.open((**C.char)(unsafe.Pointer(&v)))`, v a uintptr or a pointer of another type: one word, which is v's after the call.
    [TestMethod]
    public void AVariableOfAnotherTypeTakesWhatCWroteIntoIt() => WithWords(1, words =>
    {
        ж<uintptr> number = new StandardBox<uintptr>((uintptr)0);
        ж<@unsafe.Pointer> pointer = new StandardBox<@unsafe.Pointer>((@unsafe.Pointer)null!);

        CWrites(@unsafe.Pointer.To<ж<sbyte>>(@unsafe.Pointer.FromBox(number)), words);
        Assert.AreEqual(words, (nuint)number.ValueSlot.Value);

        CWrites(@unsafe.Pointer.To<ж<sbyte>>(@unsafe.Pointer.FromBox(pointer)), words);
        Assert.AreEqual(words, (nuint)pointer.ValueSlot.Value.Value);

        // Code converted before the door took a mirror writes the word back into the slot, which such a variable would not see.
        AssertPanics(() => GoCgoArgs.OutParameter(@unsafe.Pointer.To<ж<sbyte>>(@unsafe.Pointer.FromBox(number)), "open", out _, out _), "convert the package again");

        static void CWrites(ж<ж<sbyte>> slot, nuint word)
        {
            Assert.AreEqual(GoCgoStructPointer.Pinned, GoCgoArgs.OutParameter(slot, "open", out _, out _, out GoCgoPin pin, out GoCgoWordMirror? mirror));

            fixed (byte* pinned = pin)
                *(nuint*)pin.Address(pinned) = word;

            mirror!.CopyBack(default, "open");
        }
    });
}
