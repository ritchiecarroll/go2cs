using System;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// The address of an array that starts partway into a slice: Go's <c>(*[N]T)(s[k:])</c>, whose array is a WINDOW on the
/// slice's whole backing (<c>array&lt;T&gt;.Alias</c>). Its number is the address of the backing's element k.
/// </summary>
/// <remarks>
/// The pin answered the pinned object's first byte, so the pointer's number named <c>s[0]</c>: a read through
/// <c>unsafe.Pointer</c> answered another element and a store overwrote it, with no panic, and two windows over one
/// backing registered at one number, so the later one took the earlier one's. The readers of the pin that measure an
/// offset INTO the pinned object (the pointer-word table, the cgo pin) need the object's first byte, not the window's,
/// and are held here apart from the address. The converted forms are the ArrayWindowAddress behavioral row.
/// </remarks>
[TestClass]
public unsafe class ArrayWindowAddressTests
{
    private static slice<nint> Five() => new nint[] { 10, 20, 30, 40, 50 };

    private static nuint Number<T>(ж<T> box) => (nuint)((uintptr)box).Value;

    [TestMethod]
    public void AWindowsNumberIsItsFirstElementsAddress()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s[1..], 2));

        nuint number = Number(w);

        Assert.AreEqual(Number(Ꮡ(s, 1)), number, "the number is &s[1]'s");
        Assert.AreEqual((nuint)(void*)w, number, "both number operators answer it");
        Assert.AreEqual((nint)20, *(nint*)number);

        *(nint*)number = 99;

        Assert.AreEqual((nint)99, s[1], "a store through the number reaches the window's own element");
        Assert.AreEqual((nint)10, s[0], "and not the slice's first");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void AWindowAtTheBackingsStartIsUnchanged()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s, 2));

        Assert.AreEqual(Number(Ꮡ(s, 0)), Number(w));
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void ADefinedArraysWindowAnswersItsOwnStart()
    {
        slice<nint> s = Five();
        ж<DefinedIntArray4> w = Ꮡ(new DefinedIntArray4(go.array<nint>.Alias(s[1..], 4)));

        Assert.AreEqual(Number(Ꮡ(s, 1)), Number(w), "the wrapper names no window, so it is read from its span");
        Assert.AreEqual((nint)1, ((IArray)w.Value).WindowLow);
        Assert.AreEqual((nint)0, ((IArray)new DefinedIntArray4(new array<nint>(4))).WindowLow, "a full array");
        Assert.AreEqual((nint)0, ((IArray)default(DefinedIntArray4)).WindowLow, "a zero value");
        Assert.IsTrue(w.at<nint>(2) == Ꮡ(s, 3), "&w[2] and &s[3] are one element");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void AWindowIsPinnedAtItsOwnAddressAndNoOther()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s[2..], 2));

        nuint number = Number(w);
        INilPointer pointer = w;

        Assert.IsTrue(pointer.IsPinnedAt(number));
        Assert.IsFalse(pointer.IsPinnedAt(number - 2 * (nuint)sizeof(nint)), "the backing's first element is another variable's address");
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void AWindowHoldsItsOwnElementsAndNamesTheObjectTheyAreIn()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s[2..], 2));

        nuint number = Number(w);
        IHeldStorage held = w;
        nuint size = (nuint)sizeof(nint);

        Assert.IsTrue(held.TryHeldExtent(out nuint start, out nuint end));
        Assert.IsTrue(held.TryHeldTarget(out object target, out nuint origin, out nuint last));
        Assert.AreSame(s.m_array, target);
        Assert.AreEqual(number, start, "the extent starts at the window");
        Assert.AreEqual(number + 2 * size, end, "and ends with it, though the backing goes on");
        Assert.AreEqual(number - 2 * size, origin, "an offset into the object is measured from its first byte");
        Assert.AreEqual(number + 3 * size, last, "and the object ends where the backing does");
        Assert.AreEqual(2 * size, held.HeldBytesFrom(number));
        GC.KeepAlive(w);
    }

    [TestMethod]
    public void TwoWindowsOverOneBackingKeepTheirOwnNumbers()
    {
        slice<nint> s = Five();
        ж<array<nint>> first = Ꮡ(go.array<nint>.Alias(s, 4));
        nuint firstNumber = Number(first);
        ж<array<nint>> second = Ꮡ(go.array<nint>.Alias(s[1..], 4));
        nuint secondNumber = Number(second);

        Assert.AreSame(first, ManagedPointerTokens.Resolve(firstNumber), "the later window took the earlier one's number");
        Assert.AreSame(second, ManagedPointerTokens.Resolve(secondNumber));
        GC.KeepAlive(first);
        GC.KeepAlive(second);
    }

    // The pointer-word table is keyed by the pinned object and the word's offset in it, so one word reached through a
    // window and through the whole array is one entry. Measured from the window's start instead, the second read missed it.
    [TestMethod]
    public void APointerWordStoredThroughAWindowIsFoundThroughTheWholeArray()
    {
        slice<uintptr> words = new uintptr[4];
        ж<array<uintptr>> window = Ꮡ(go.array<uintptr>.Alias(words[1..], 2));
        ж<array<uintptr>> whole = Ꮡ(go.array<uintptr>.Alias(words, 4));

        nuint number = Number(window);
        Number(whole);

        object referent = new();
        GoPointerWords.Store(new NativeBox<uintptr>(number, retainedSource: window), 0x1234, referent);

        Assert.AreEqual((nuint)0x1234, GoPointerWords.Load(new NativeBox<uintptr>(number, retainedSource: whole), out object? found));
        Assert.AreSame(referent, found);
        Assert.AreEqual((nuint)0x1234, (nuint)words[1].Value, "the word is the window's first element");
        GC.KeepAlive(window);
        GC.KeepAlive(whole);
    }

    // memclr and memmove drop and carry entries by the pointer they were handed (TryLocateCarried), which measures the
    // window's word from the object's first byte as the load above does. Both tests are the account-A reviewer's.
    [TestMethod]
    public void AClearThroughAWindowDropsTheWindowsWordAndNoOther()
    {
        slice<uintptr> words = new uintptr[4];
        ж<array<uintptr>> window = Ꮡ(go.array<uintptr>.Alias(words[2..], 2));
        ж<array<uintptr>> whole = Ꮡ(go.array<uintptr>.Alias(words, 4));
        nuint number = Number(window);
        nuint first = Number(whole);
        object a = new(), b = new();

        GoPointerWords.Store(new NativeBox<uintptr>(first, retainedSource: whole), 0x1111, a);
        GoPointerWords.Store(new NativeBox<uintptr>(number, retainedSource: window), 0x2222, b);

        GoPointerWords.ClearEntries(window, number, (nuint)sizeof(nuint));

        GoPointerWords.Load(new NativeBox<uintptr>(first, retainedSource: whole), out object? kept);
        GoPointerWords.Load(new NativeBox<uintptr>(number, retainedSource: whole), out object? dropped);

        Assert.AreSame(a, kept, "the word at the backing's first element was not in the cleared range");
        Assert.IsNull(dropped, "the window's own word was cleared and still has its entry");
        GC.KeepAlive(window);
        GC.KeepAlive(whole);
    }

    [TestMethod]
    public void ACopyOutOfAWindowCarriesTheWindowsWord()
    {
        slice<uintptr> words = new uintptr[4];
        slice<uintptr> copy = new uintptr[2];
        ж<array<uintptr>> window = Ꮡ(go.array<uintptr>.Alias(words[2..], 2));
        ж<array<uintptr>> target = Ꮡ(go.array<uintptr>.Alias(copy, 2));
        nuint number = Number(window);
        nuint to = Number(target);
        object b = new();

        GoPointerWords.Store(new NativeBox<uintptr>(number, retainedSource: window), 0x2222, b);
        *(nuint*)to = *(nuint*)number;
        GoPointerWords.CopyEntries(target, to, window, number, (nuint)sizeof(nuint));

        Assert.AreEqual((nuint)0x2222, GoPointerWords.Load(new NativeBox<uintptr>(to, retainedSource: target), out object? found));
        Assert.AreSame(b, found, "the copied word lost its referent");
        GC.KeepAlive(window);
        GC.KeepAlive(target);
    }

    // Go lets a slice made over a window's address reach past the window into the slice it was cut from. A pointer word there
    // is a word of the same object: the copy below dropped its referent, so nothing kept what it pointed at alive.
    [TestMethod]
    public void APointerWordPastAWindowIsAWordOfItsBacking()
    {
        slice<ulong> words = new ulong[4];
        ж<array<ulong>> window = Ꮡ(go.array<ulong>.Alias(words, 1));
        slice<ulong> wide = @unsafe.Slice(window.Reinterpret<array<ulong>, byte>().Reinterpret<byte, ulong>(), 4);
        ж<uintptr> second = @unsafe.Pointer.To<uintptr>(@unsafe.Pointer.FromPinnedBox(Ꮡ(wide, 1)));
        nuint number = Number(window);
        nuint size = (nuint)sizeof(nuint);
        NativeBox<uintptr> source = new(number + size, retainedSource: window);
        NativeBox<uintptr> target = new(number + 3 * size, retainedSource: window);
        object referent = new();

        Assert.AreEqual(number + size, Number(second), "premise: &wide[1] is past the window");
        Assert.AreEqual(GoPointerWords.SlotKind.GoMemory, GoPointerWords.Classify(source));

        GoPointerWords.Store(source, 0x1234, referent);
        *(nuint*)(number + 3 * size) = *(nuint*)(number + size);
        GoPointerWords.CopyEntries(window, number + 3 * size, window, number + size, size);

        Assert.AreEqual((nuint)0x1234, GoPointerWords.Load(target, out object? found));
        Assert.AreSame(referent, found, "the copied word lost its referent");

        GoPointerWords.ClearEntries(window, number + 3 * size, size);
        GoPointerWords.Load(target, out found);
        Assert.IsNull(found, "the cleared word kept its entry");

        Assert.AreEqual(GoPointerWords.SlotKind.Unheld, GoPointerWords.Classify(new NativeBox<uintptr>(number + 4 * size, retainedSource: window)), "past the backing is no word of it");
        GC.KeepAlive(window);
    }

    // Go's zero-capacity re-slice keeps the operand's pointer, so `(*[0]int)(s[5:])` over five elements is &s[0].
    [TestMethod]
    public void AnEmptyWindowAtTheEndIsNotTheAddressPastIt()
    {
        slice<nint> s = Five();

        Assert.AreEqual((nint)0, ((IArray)go.array<nint>.Alias(s[5..], 0)).WindowLow);
        Assert.AreEqual((nint)4, ((IArray)go.array<nint>.Alias(s[4..], 0)).WindowLow, "inside the backing it is its own");

        // A defined array type names no window, so its start is measured from its span, by an arm of its own.
        Assert.AreEqual((nint)0, ((IArray)new DefinedIntArray0(go.array<nint>.Alias(s[5..], 0))).WindowLow, "a defined type");
        Assert.AreEqual((nint)4, ((IArray)new DefinedIntArray0(go.array<nint>.Alias(s[4..], 0))).WindowLow, "a defined type inside the backing");
    }

    // What C receives for a window's pointer: the pinned object and the window's byte offset in it.
    [TestMethod]
    public void ACgoPinOfAWindowHasTheWindowsOffset()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s[3..], 2));

        GoCgoPin pin = GoCgoArgs.PinVoidPointer(@unsafe.Pointer.FromPinnedBox(w), "f");

        Assert.AreSame(s.m_array, pin.Storage);

        fixed (byte* root = pin)
            Assert.AreEqual((nint)40, *(nint*)pin.Address(root));

        GC.KeepAlive(w);
    }

    // And for a pointer moved past the window: C may read on into the slice the window was cut from, as Go's own pointer
    // could. A pointer past the slice names no storage to hold, and is refused.
    [TestMethod]
    public void ACgoPinPastAWindowIsInTheWindowsBacking()
    {
        slice<nint> s = Five();
        ж<array<nint>> w = Ꮡ(go.array<nint>.Alias(s[1..], 2));
        @unsafe.Pointer first = @unsafe.Pointer.FromPinnedBox(w);

        GoCgoPin pin = GoCgoArgs.PinVoidPointer(@unsafe.Add(first, 3 * sizeof(nint)), "f");

        Assert.AreSame(s.m_array, pin.Storage);

        fixed (byte* root = pin)
            Assert.AreEqual((nint)50, *(nint*)pin.Address(root));

        Assert.ThrowsException<PanicException>(() => GoCgoArgs.PinVoidPointer(@unsafe.Add(first, 4 * sizeof(nint)), "f"));
        GC.KeepAlive(w);
    }

    // Both kinds of a window's pin: the one a process with a pin-extent index makes (this one), and the one any other makes.
    [TestMethod]
    public void BothWindowPinsAnswerTheWindowAndTheObject()
    {
        nint[] backing = [1, 2, 3, 4];

        using PinnedBuffer plain = new WindowPinnedBuffer(backing, 2, 2);
        using PinnedBuffer indexed = new IndexedWindowPinnedBuffer(backing, 2, 2);

        foreach (PinnedBuffer pin in new[] { plain, indexed })
        {
            Assert.AreEqual((nint)3, *(nint*)pin.WindowPointer);
            Assert.AreEqual((nint)1, *(nint*)pin.Pointer);
        }

        Assert.IsInstanceOfType(PinnedBuffer.OfWindow(backing, 2, 2), typeof(IndexedWindowPinnedBuffer), "GolibTests is a cgo process: the index is on");
        Assert.AreEqual(0, PinnedBuffer.OfWindow(backing, 0, 4).WindowLow, "a full array takes the plain kind");
    }
}
