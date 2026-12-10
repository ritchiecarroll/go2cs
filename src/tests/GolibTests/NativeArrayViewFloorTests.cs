using System;
using System.Runtime.InteropServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using @unsafe = go.unsafe_package;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// The SAFETY FLOOR at the uintptr conversion door — <c>docs/phase4/DESIGN-native-array-view.md</c>
/// §4, landed as a PROVENANCE-tested refusal (q100).
/// </summary>
/// <remarks>
/// <para>
/// The fork this guards: <c>array&lt;E&gt;</c> is a MANAGED struct whose first field is an
/// <c>E[]</c> reference, and a native box materializes its value out of the pointed-at bytes — so
/// <c>(ж&lt;array&lt;E&gt;&gt;)(uintptr)addr</c> over genuinely-native memory reinterprets whatever
/// lives there AS A MANAGED REFERENCE and dereferences it. Zeroed memory reads a length of 0, a
/// silent wrong answer; filled memory reads a length off the data bytes and returns a number instead
/// of faulting, by luck.
/// </para>
/// <para>
/// ⚠ THE DISCRIMINATOR IS PROVENANCE, NOT T, and these arms are arranged to say so in both
/// directions. A floor keyed on T alone was ratified and then withdrawn on lane R's measured
/// disproof — 6 of 609 behavioral tests red, because pinned-managed round-trips over Go-legal
/// reinterprets arrive at this same operator. So the admitted arm below is as load-bearing as the
/// refused one: a pinned-managed address must still convert, because it RESOLVES.
/// </para>
/// <para>
/// This file does not duplicate <see cref="ArrayShapeReinterpretTests"/>. That one is the WITNESS
/// for the defect and exercises a pinned-managed address, which is why the floor leaves it
/// untouched — its note says it should be RE-READ rather than deleted if the arc lands, and the
/// reading is that its address has a provenance record and is admitted by design.
/// </para>
/// </remarks>
[TestClass]
public class NativeArrayViewFloorTests
{
    private const int NativeBytes = 64;

    /// <summary>
    /// THE CLASS, refused BY NAME: a genuinely-native address — nothing registered it — converted to
    /// a pointer whose pointee is an <c>array&lt;E&gt;</c>.
    /// </summary>
    [TestMethod]
    public void AGenuinelyNativeAddressAtAnArrayPointeeIsRefusedByName()
    {
        nint block = Marshal.AllocHGlobal(NativeBytes);

        try
        {
            // Filled, not zeroed, deliberately: this is the reading that used to return
            // -1414812757 rather than fault, and it is the one a reader must never see again.
            for (int i = 0; i < NativeBytes; i++)
                Marshal.WriteByte(block, i, 0xAB);

            PanicException panic = Assert.ThrowsException<PanicException>(
                () => _ = (ж<array<byte>>)(uintptr)(nuint)block,
                "a native address with no provenance record must not become an array<byte> view");

            string message = panic.Message ?? "";

            // CONCRETE rather than "it threw": any PanicException would satisfy a bare type
            // assertion, including one from an unrelated fault on the way in.
            StringAssert.Contains(message, "array<Byte>",
                "the refusal must name the SHAPE it refused, so the reader knows which conversion died");
            StringAssert.Contains(message, "no managed element storage",
                "the refusal must name the CAUSE, not merely decline");
            StringAssert.Contains(message, "DESIGN-native-array-view.md",
                "the refusal must point at the document, or the next reader re-derives the fork");
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    /// <summary>
    /// THE SCOPE, in the other direction: the SAME native address at a NON-array pointee is
    /// admitted. The floor refuses a shape, not an address.
    /// </summary>
    /// <remarks>
    /// This arm is also the ANTI-VACUITY guard for the one above: if a native address could not
    /// pass this door at all, "the array form is refused" would prove nothing about the shape test.
    /// </remarks>
    [TestMethod]
    public void TheSameNativeAddressAtANonArrayPointeeIsAdmitted()
    {
        nint block = Marshal.AllocHGlobal(NativeBytes);

        try
        {
            for (int i = 0; i < NativeBytes; i++)
                Marshal.WriteByte(block, i, 0xAB);

            ж<byte> scalar = (ж<byte>)(uintptr)(nuint)block;

            Assert.IsNotNull(scalar, "a native address at a scalar pointee must still convert");
            Assert.AreEqual((nuint)block, scalar.NativeAddress,
                "and it must alias the address it was given, not a copy of what lives there");
            Assert.AreEqual((byte)0xAB, scalar.Value, "the alias must read through to the native bytes");
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }

    /// <summary>
    /// ⚠ THE ARM THE WITHDRAWN FLOOR FAILED: a PINNED-MANAGED address at an array pointee must be
    /// ADMITTED, because <c>ManagedPointerTokens.Resolve</c> answers for it.
    /// </summary>
    /// <remarks>
    /// This is the shape 25 of the corpus's 70 array-typed raw-address sites have (measured 2026-09-16
    /// across linux, windows and darwin): the address comes from a pinned managed box, so it carries a
    /// provenance record and never reaches the refusal. A floor keyed on T would have refused every one
    /// of them, which is precisely how the type-tested form went 6 of 609 red.
    /// </remarks>
    [TestMethod]
    public void APinnedManagedAddressAtAnArrayPointeeIsAdmittedBecauseItResolves()
    {
        array<uint64> buffer = new(8);
        ж<array<uint64>> pinned = new StandardBox<array<uint64>>(buffer);

        // The round trip: taking the uintptr PINS the backing and registers the provenance record,
        // and the reverse conversion resolves it. A DIFFERENT array shape is used on the way back so
        // the recovered box cannot satisfy the operator's first arm — the conversion has to reach the
        // fall-through and be admitted there, which is exactly what the floor must not disturb.
        uintptr address = (uintptr)pinned;

        ж<array<uint32>> view = (ж<array<uint32>>)address;

        Assert.IsNotNull(view,
            "a pinned-managed address must still convert at an array pointee — refusing it is the " +
            "6-of-609 regression the type-tested floor was withdrawn for");

        GC.KeepAlive(pinned);
    }

    /// <summary>
    /// A NIL pointer is not a native address: <c>(*[N]T)(unsafe.Pointer(nil))</c> is a nil pointer in Go.
    /// </summary>
    /// <remarks>
    /// Until 2026-11-14 the floor refused it: the number 0 has no provenance record, which is all the floor
    /// asked. Both doors panicked "cannot view native memory as array&lt;Byte&gt;" for a conversion that touches
    /// no memory. Found while giving the named-array floor (<see cref="NamedArrayViewFloorTests"/>) its nil arm.
    /// </remarks>
    [TestMethod]
    public void ANilPointerAtAnArrayPointeeIsANilPointer()
    {
        ж<array<byte>> fromZero = (ж<array<byte>>)(uintptr)0;
        ж<array<byte>> fromNil = @unsafe.Pointer.To<array<byte>>((@unsafe.Pointer)default(NilType));

        Assert.IsTrue(fromZero == nil, "the number 0 at an array pointee is a nil pointer");
        Assert.IsTrue(fromNil == nil, "the typed door over a nil unsafe.Pointer is a nil pointer");
    }

    /// <summary>
    /// OPEN, and this arm asserts the MEASURED answer, not Go's: a nil <c>*[N]T</c> made by a conversion that is not
    /// handed N carries no length, so reflect refuses its length by name where Go reads N.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go: <c>reflect.TypeOf((*[4]byte)(unsafe.Pointer(nil))).Elem().Len()</c> is 4. Here the pointee type is
    /// <c>array&lt;byte&gt;</c>, which carries its length in the VALUE, and a nil pointer has no value. The
    /// language's own nil, <c>(*[4]byte)(nil)</c>, is emitted as <c>NilBoxOfDims(4)</c> and answers 4 (the control).
    /// A conversion whose only input is the type argument has no N to carry.
    /// </para>
    /// <para>
    /// The BOARD row "a nil array pointer made from a number carries no length" (P5, 2026-11-14) is cured for the
    /// spelling the converter emits for an unnamed array whose element holds no reference: <c>ToArray&lt;E&gt;(p, N)</c>
    /// is handed N (the arm below). What stays here are the spellings that are not: the number cast and
    /// <c>To&lt;array&lt;byte&gt;&gt;</c>, which golib reaches but the converter does not emit for this shape, and the
    /// three the converter DOES emit as <c>To&lt;T&gt;</c>, measured with go2cs at 235de739d3:
    /// <c>(*[4]*int)(p)</c>, <c>(*[2]string)(p)</c> and <c>(*[2][3]int32)(p)</c>. Go reads 4, 2 and 2. docs/KnownIssues.md
    /// discloses those three; a cure passes N to <c>To&lt;T&gt;</c> from the converter, and turns these assertions into Go's.
    /// <c>len(p)</c> is not in this arm: the converter writes the constant N for len of an array pointer whose operand
    /// neither calls nor receives, so converted code already answers N for this pointer.
    /// </para>
    /// <para>
    /// G5 (i9, 2026-12-06, COORD ruling): the silent 0 is now a named refusal.
    /// </para>
    /// </remarks>
    [TestMethod]
    public void ANilArrayPointerFromANumberCarriesNoLengthWhereTheLanguagesNilDoes()
    {
        ж<array<byte>> languageNil = go.ж<array<byte>>.NilBoxOfDims(4);
        ж<array<byte>> fromZero = (ж<array<byte>>)(uintptr)0;
        ж<array<byte>> fromNil = @unsafe.Pointer.To<array<byte>>((@unsafe.Pointer)default(NilType));

        Assert.AreEqual((nint)4, reflect.TypeOf(languageNil).Elem().Len(), "the control: the language's nil carries its length");
        CollectionAssert.AreEqual(new nint[] { 4 }, GoReflect.PointeeArrayDims(languageNil), "the control, at the bridge");

        foreach (ж<array<byte>> pointer in new[] { fromZero, fromNil })
        {
            Assert.IsTrue(pointer == languageNil, "two nil pointers of one Go type are equal");
            AssertTheLengthIsRefused(pointer, "[?]uint8");
        }

        @unsafe.Pointer nilVariable = default;
        AssertTheLengthIsRefused(@unsafe.Pointer.To<array<ж<nint>>>(nilVariable), "[?]*int");
        AssertTheLengthIsRefused(@unsafe.Pointer.To<array<@string>>(nilVariable), "[?]string");
        AssertTheLengthIsRefused(@unsafe.Pointer.To<array<array<int32>>>(nilVariable), "[?][?]int32");
    }

    private static void AssertTheLengthIsRefused<E>(ж<array<E>> pointer, string unknownName)
    {
        Assert.IsTrue(pointer == nil, $"{unknownName}: p == nil");
        Assert.IsTrue(reflect.ValueOf(pointer).IsNil(), $"{unknownName}: reflect.ValueOf(p).IsNil()");
        Assert.AreEqual(reflect.Array, reflect.TypeOf(pointer).Elem().Kind(), $"{unknownName}: reflect.TypeOf(p).Elem().Kind()");

        // MEASURED. Go answers N. No length rides a nil from a conversion that is not handed N, so Len refuses by name.
        PanicException refusal = Assert.ThrowsException<PanicException>(() => reflect.TypeOf(pointer).Elem().Len(), $"MEASURED: {unknownName}: Len answered a length this nil does not carry");
        StringAssert.StartsWith(refusal.Message, "runtime error: ", $"MEASURED: {unknownName}: the refusal is not a runtime error");
        StringAssert.Contains(refusal.Message, unknownName, "MEASURED: the refusal does not name the array type");
        Assert.IsNull(GoReflect.PointeeArrayDims(pointer), $"MEASURED: {unknownName}: the bridge has no dims to read");
    }

    /// <summary>
    /// The cure for the BOARD row: a nil <c>*[N]T</c> made by the conversion the converter emits for
    /// <c>(*[N]T)(unsafe.Pointer(p))</c> carries N, so reflect reads Go's length, as it does for the language's nil.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go: <c>reflect.TypeOf((*[4]byte)(unsafe.Pointer(nil))).Elem().Len()</c> is 4, and so is the same conversion from a
    /// nil <c>unsafe.Pointer</c> variable and from <c>unsafe.Pointer(u)</c> with <c>u</c> zero. For an unnamed array whose
    /// element holds no reference, all three are emitted as <c>@unsafe.Pointer.ToArray&lt;E&gt;(p, N)</c> (keptArrayDoor.go),
    /// which is handed N, so its nil arm answers <c>NilBoxOfDims(N)</c>: the same interned nil the language's own
    /// <c>(*[4]byte)(nil)</c> is emitted as.
    /// </para>
    /// <para>
    /// The forms that reach <c>To&lt;T&gt;</c> instead (a nested array, or an element that holds a reference) are not
    /// handed N; the arm above pins them, and docs/KnownIssues.md discloses them.
    /// </para>
    /// </remarks>
    [TestMethod]
    public void ANilArrayPointerThroughTheArrayDoorCarriesItsLength()
    {
        ж<array<byte>> languageNil = go.ж<array<byte>>.NilBoxOfDims(4);
        @unsafe.Pointer nilVariable = default;
        uintptr zero = 0;

        ж<array<byte>> fromNilLiteral = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)default(NilType), 4);
        ж<array<byte>> fromNilVariable = @unsafe.Pointer.ToArray<byte>(nilVariable, 4);
        ж<array<byte>> fromZero = @unsafe.Pointer.ToArray<byte>((@unsafe.Pointer)zero, 4);

        foreach (ж<array<byte>> pointer in new[] { fromNilLiteral, fromNilVariable, fromZero })
        {
            Assert.IsTrue(pointer == nil, "p == nil");
            Assert.IsTrue(pointer == languageNil, "two nil pointers of one Go type are equal");
            Assert.IsTrue(reflect.ValueOf(pointer).IsNil(), "reflect.ValueOf(p).IsNil()");
            Assert.AreEqual(reflect.Array, reflect.TypeOf(pointer).Elem().Kind(), "reflect.TypeOf(p).Elem().Kind()");
            Assert.AreEqual((nint)4, reflect.TypeOf(pointer).Elem().Len(), "reflect.TypeOf(p).Elem().Len(): Go reads 4");
            Assert.AreEqual("*[4]uint8", reflect.TypeOf(pointer).String().ToString(), "reflect.TypeOf(p).String()");
            CollectionAssert.AreEqual(new nint[] { 4 }, GoReflect.PointeeArrayDims(pointer), "the dims at the bridge");
        }
    }

    /// <summary>
    /// <c>array&lt;T&gt;.AliasPointer</c> over a NATIVE element does not reach the floor: it answers the native
    /// array door at the element's address, a window onto the bytes, as Go's <c>(*[N]T)(unsafe.Pointer(p))</c> is.
    /// </summary>
    /// <remarks>
    /// This arm used to require the refusal: <c>AliasPointer</c>'s raw-metal fallback,
    /// <c>(ж&lt;array&lt;T&gt;&gt;)(uintptr)element</c>, was the only route for an element with no managed storage,
    /// and it funneled through the floor. An element in native memory now takes the native arm ahead of that
    /// fallback (os's createMountPoint, an array pointer over a reparse buffer's PathBuffer), so its address is
    /// viewed, never materialized as a managed array. The floor itself is unchanged and the arms above still
    /// drive it through the operator.
    /// </remarks>
    [TestMethod]
    public void AliasPointerOverANativeElementWindowsItsBytesInsteadOfReachingTheFloor()
    {
        nint block = Marshal.AllocHGlobal(NativeBytes);

        try
        {
            for (int i = 0; i < NativeBytes; i++)
                Marshal.WriteByte(block, i, 0);

            ж<byte> element = (ж<byte>)(uintptr)(nuint)block;
            ж<array<byte>> view = go.array<byte>.AliasPointer(element, 4);

            view.ElementRef(2) = 0x5a;

            Assert.AreEqual((byte)0x5a, Marshal.ReadByte(block, 2), "the view writes the native byte in place");
            Assert.AreEqual((byte)0, Marshal.ReadByte(block, 4), "the view is the four bytes at the element, no more");
            Assert.ThrowsException<PanicException>(() => view.ElementRef(4), "the window is bounded by the length asked for");
        }
        finally
        {
            Marshal.FreeHGlobal(block);
        }
    }
}
