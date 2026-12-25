using go.@internal;
using System;
using System.Collections;
using System.Collections.Generic;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;
using static go.@internal.abi_package;
using reflect = go.reflect_package;

namespace GolibTests;

// A DEFINED array type (`type A [4]int`) emits as a go2cs-gen wrapper struct whose backing array<T>
// carries its length in the INSTANCE. Its [GoType("[4]nint")] marker is the one place the TYPE spells
// the length, and the reflection bridge did not read it: a descriptor built from the type alone
// (abi.TypeFor[A](), a pointer's Elem()) had no dims, so Size_ read 0 and ArrayType() read nil.
// unique.Make took its zero-size arm for such a T (every value one zerobase handle, "v0.Value not
// unique.testIntArray{7, 77, 777, 7777}") and makeCloneSeq dereferenced the nil ArrayType.
//
// The second half is the pointer conversion the canonMap hashes a key through
// (unsafe.Pointer(&key)): its fixed-array arm pins the array's data, and GCHandle refuses an array
// whose element holds a managed reference ("Object contains references"), so a `[3]string` key
// threw before it was ever hashed.
//
// The wrappers below are hand-written in the shape go2cs-gen emits (an IArray<T> struct over a
// lazily allocated array<T>, beside its [GoType] marker), because this project runs no generator.
[TestClass]
public class DefinedArrayDescriptorTests
{
    [TestMethod]
    public void TypeForADefinedArrayCarriesItsDeclaredLength()
    {
        ж<abi.Type> descriptor = abi.TypeFor<DefinedIntArray4>();

        Assert.AreEqual(abi.Array, descriptor.Value.Kind(), "abi.TypeFor[A]() is not an array descriptor");
        Assert.AreEqual((uintptr)(4 * IntPtr.Size), descriptor.Value.Size_, "abi.TypeFor[A]().Size_ for type A [4]int");

        ж<abi.ArrayType> array = descriptor.ArrayType();

        Assert.IsNotNull(array, "ArrayType() of a defined array descriptor answered nil");
        Assert.AreEqual((uintptr)4, array.Value.Len, "ArrayType().Len for type A [4]int");

        reflect.Type t = reflect.TypeFor<DefinedIntArray4>();

        Assert.AreEqual(reflect.Array, t.Kind(), "reflect.TypeFor[A]().Kind()");
        Assert.AreEqual((nint)4, t.Len(), "reflect.TypeFor[A]().Len() with no value in hand");
        Assert.AreEqual((uintptr)(4 * IntPtr.Size), t.Size(), "reflect.TypeFor[A]().Size() with no value in hand");
    }

    [TestMethod]
    public void ANestedNamedElementAnswersItsOwnLength()
    {
        // type E [3]int; type N [2]E -- N's own length is 2, and E answers its 3 from its own marker.
        ж<abi.Type> descriptor = abi.TypeFor<DefinedNestedArray2>();
        ж<abi.ArrayType> array = descriptor.ArrayType();

        Assert.IsNotNull(array, "ArrayType() of type N [2]E answered nil");
        Assert.AreEqual((uintptr)2, array.Value.Len, "N's own length");
        Assert.AreEqual((uintptr)(2 * 3 * IntPtr.Size), descriptor.Value.Size_, "N's size is 2 x 3 x sizeof(int)");

        ж<abi.ArrayType> element = array.Value.Elem.ArrayType();

        Assert.IsNotNull(element, "ArrayType() of N's element E answered nil");
        Assert.AreEqual((uintptr)3, element.Value.Len, "E's own length, read from E");

        // A carried chain that reaches into the named element agrees on dims[0], which is all the
        // declared length decides; the element's 3 comes from E itself either way.
        ж<abi.ArrayType> carried = abi.synthType(typeof(DefinedNestedArray2), new nint[] { 2, 3 }).ArrayType();

        Assert.IsNotNull(carried, "a carried [2,3] chain for N was refused");
        Assert.AreEqual((uintptr)2, carried.Value.Len, "N's length under a carried [2,3] chain");

        // A carried length that contradicts the declaration is refused by name, as a stamp's is.
        PanicException refused = Assert.ThrowsException<PanicException>(() => abi.synthType(typeof(DefinedNestedArray2), new nint[] { 5 }));
        StringAssert.Contains(refused.Message, "disagrees with its declared length");
    }

    [TestMethod]
    public void AMultiDimensionalMarkerDeclaresItsWholeChain()
    {
        // type M [2][3]int -- the inner array is UNNAMED, so its 3 has no type of its own to answer from:
        // the marker's whole leading [2][3] chain is M's declaration.
        ж<abi.Type> descriptor = abi.TypeFor<DefinedIntMatrix2x3>();
        ж<abi.ArrayType> array = descriptor.ArrayType();

        Assert.IsNotNull(array, "ArrayType() of type M [2][3]int answered nil");
        Assert.AreEqual((uintptr)2, array.Value.Len, "M's own length");
        Assert.AreEqual((uintptr)(2 * 3 * IntPtr.Size), descriptor.Value.Size_, "M's size is 2 x 3 x sizeof(int)");

        ж<abi.ArrayType> element = array.Value.Elem.ArrayType();

        Assert.IsNotNull(element, "ArrayType() of M's unnamed element [3]int answered nil");
        Assert.AreEqual((uintptr)3, element.Value.Len, "M's element length, read from M's marker");

        reflect.Type t = reflect.TypeFor<DefinedIntMatrix2x3>();

        Assert.AreEqual((nint)2, t.Len(), "reflect.TypeFor[M]().Len()");
        Assert.AreEqual((uintptr)(2 * 3 * IntPtr.Size), t.Size(), "reflect.TypeFor[M]().Size()");
        Assert.AreEqual((nint)3, t.Elem().Len(), "reflect.TypeFor[M]().Elem().Len()");

        // The converter's own spelling of the same declaration -- a [GoArrayDims(2, 3)] stamp beside a
        // marker that keeps only the outer [2] -- answers identically.
        reflect.Type stamped = reflect.TypeFor<StampedIntMatrix2x3>();

        Assert.AreEqual((nint)2, stamped.Len(), "the stamped spelling's Len()");
        Assert.AreEqual((uintptr)(2 * 3 * IntPtr.Size), stamped.Size(), "the stamped spelling's Size()");
        Assert.AreEqual((nint)3, stamped.Elem().Len(), "the stamped spelling's Elem().Len()");

        // Carried cargo is compared on every position the marker declares: [2,3] agrees, and a carried
        // inner length that contradicts the declared 3 is refused by name.
        ж<abi.ArrayType> carried = abi.synthType(typeof(DefinedIntMatrix2x3), new nint[] { 2, 3 }).ArrayType();

        Assert.IsNotNull(carried, "a carried [2,3] chain for M was refused");
        Assert.AreEqual((uintptr)2, carried.Value.Len, "M's length under a carried [2,3] chain");

        PanicException refused = Assert.ThrowsException<PanicException>(() => abi.synthType(typeof(DefinedIntMatrix2x3), new nint[] { 2, 4 }));
        StringAssert.Contains(refused.Message, "disagrees with its declared length");
    }

    [TestMethod]
    public void AStringElementArrayConvertsToAPointerWithoutPinning()
    {
        // unique's canonMap hashes a [3]string key through unsafe.Pointer(&key).
        ж<DefinedStringArray3> named = new StandardBox<DefinedStringArray3>(new DefinedStringArray3(new @string[] { "a", "b", "c" }.array()));
        uintptr namedAddress = named;

        Assert.AreNotEqual((uintptr)0, namedAddress, "a [3]string wrapper's pointer converted to 0");
        Assert.AreSame(named, (ж<DefinedStringArray3>)namedAddress, "a [3]string wrapper's pointer does not resolve back to its box");

        ж<array<@string>> bare = new StandardBox<array<@string>>(new @string[] { "x", "y" }.array());
        uintptr bareAddress = bare;

        Assert.AreSame(bare, (ж<array<@string>>)bareAddress, "a [2]string pointer does not resolve back to its box");

        // The data-pin arm still serves a reference-free element: the address is element 0's, so a
        // write through it lands in the array.
        array<long> values = new long[] { 1, 2, 3 }.array();
        ж<array<long>> pinned = new StandardBox<array<long>>(values);
        uintptr dataAddress = pinned;

        unsafe
        {
            *(long*)(nuint)dataAddress = 42;
        }

        Assert.AreEqual(42L, pinned.Value[0], "the fixed-array data arm no longer addresses element 0");
    }

    [TestMethod]
    public void AnInterfaceBoxHoldingAStringArrayConvertsWithoutPinning()
    {
        // unique.Make[any]([2]string{...}) hashes its key through unsafe.Pointer(&key) with T = any, so the
        // box's static T says nothing about the array it holds: the gate reads the held array itself.
        ж<object> held = new StandardBox<object>(new @string[] { "a", "b" }.array());
        uintptr heldAddress = held;

        Assert.AreNotEqual((uintptr)0, heldAddress, "an any box holding a [2]string converted to 0");
        Assert.AreSame(held, (ж<object>)heldAddress, "an any box holding a [2]string does not resolve back to its box");

        // An any box holding a reference-free array keeps the data-pin arm: the address is element 0's.
        array<long> values = new long[] { 1, 2, 3 }.array();
        ж<object> pinned = new StandardBox<object>(values);
        uintptr dataAddress = pinned;

        unsafe
        {
            *(long*)(nuint)dataAddress = 42;
        }

        Assert.AreEqual(42L, values[0], "an any box's fixed-array data arm no longer addresses element 0");
    }

    // `type E2 E` over `type E [3]int`: its marker is the name of E, and its length is E's.
    [TestMethod]
    public void ATypeOverANamedArrayHasThatArraysLength()
    {
        CollectionAssert.AreEqual(new nint[] { 3 }, GoReflect.DefinedArrayDims(typeof(DefinedOverArray3)));
        CollectionAssert.AreEqual(new nint[] { 2 }, GoReflect.OwnArrayDims(typeof(slice<array<DefinedOverArray3>>), [2, 3]), "the 3 is the element's own");
        Assert.IsNull(GoReflect.ElementArrayDims(typeof(DefinedOverArray3), [3]));
    }

    // [0][2]int has no element to read the 2 from; its own length, 0, is known all the same.
    [TestMethod]
    public void AnEmptyArrayOfArraysKnowsItsOwnLength()
    {
        array<array<nint>> empty = new(0);

        CollectionAssert.AreEqual(new nint[] { 0 }, GoReflect.ArrayDimsOfValue(empty));
        CollectionAssert.AreEqual(new nint[] { 2, 0 }, GoReflect.ArrayDimsOfValue(new array<array<array<nint>>>([empty, empty])));
    }
}

[GoType("DefinedIntArray3")]
public readonly struct DefinedOverArray3(DefinedIntArray3 value) : IArray<nint>
{
    private readonly DefinedIntArray3 m_value = value;
    public nint[] Source => m_value.Source;
    Array? IArray.Source => m_value.Source;
    public nint Length => m_value.Length;
    public ref nint this[nint index] => ref m_value[index];
    object? IArray.this[nint index] { get => m_value[index]; set => m_value[index] = (nint)value!; }
    public Span<nint> ꓸꓸꓸ => m_value.ꓸꓸꓸ;
    public Span<nint> ToSpan() => m_value.ToSpan();
    public object Clone() => new DefinedOverArray3((DefinedIntArray3)m_value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)m_value).GetEnumerator();
    IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)m_value).GetEnumerator();
}

// The go2cs-gen shape of `type A [N]E`: an IArray<E> struct over a lazily allocated array<E>.
internal static class DefinedArrayBacking
{
    internal static array<T> Of<T>(array<T> value, nint length) => value.Source is null ? new array<T>(length) : value;
}

[GoType("[4]nint")]
public readonly struct DefinedIntArray4(array<nint> value) : IArray<nint>
{
    private array<nint> Value => DefinedArrayBacking.Of(value, 4);
    public nint[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref nint this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (nint)value!; }
    public Span<nint> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<nint> ToSpan() => Value.ToSpan();
    public object Clone() => new DefinedIntArray4((array<nint>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)Value).GetEnumerator();
}

public readonly struct DefinedIntArray0(array<nint> value) : IArray<nint>
{
    public nint[] Source => value.Source;
    Array? IArray.Source => value.Source;
    public nint Length => value.Length;
    public ref nint this[nint index] => ref value[index];
    object? IArray.this[nint index] { get => this[index]; set => throw new NotSupportedException(); }
    public Span<nint> ꓸꓸꓸ => value.ꓸꓸꓸ;
    public Span<nint> ToSpan() => value.ToSpan();
    public object Clone() => new DefinedIntArray0((array<nint>)value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)value).GetEnumerator();
    IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)value).GetEnumerator();
}

[GoType("[3]nint")]
public readonly struct DefinedIntArray3(array<nint> value) : IArray<nint>
{
    private array<nint> Value => DefinedArrayBacking.Of(value, 3);
    public nint[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref nint this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (nint)value!; }
    public Span<nint> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<nint> ToSpan() => Value.ToSpan();
    public object Clone() => new DefinedIntArray3((array<nint>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<nint> IEnumerable<nint>.GetEnumerator() => ((IEnumerable<nint>)Value).GetEnumerator();
}

[GoType("[2]DefinedIntArray3")]
public readonly struct DefinedNestedArray2(array<DefinedIntArray3> value) : IArray<DefinedIntArray3>
{
    private array<DefinedIntArray3> Value => DefinedArrayBacking.Of(value, 2);
    public DefinedIntArray3[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref DefinedIntArray3 this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (DefinedIntArray3)value!; }
    public Span<DefinedIntArray3> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<DefinedIntArray3> ToSpan() => Value.ToSpan();
    public object Clone() => new DefinedNestedArray2((array<DefinedIntArray3>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<DefinedIntArray3> IEnumerable<DefinedIntArray3>.GetEnumerator() => ((IEnumerable<DefinedIntArray3>)Value).GetEnumerator();
}

[GoType("[3]@string")]
public readonly struct DefinedStringArray3(array<@string> value) : IArray<@string>
{
    private array<@string> Value => DefinedArrayBacking.Of(value, 3);
    public @string[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref @string this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (@string)value!; }
    public Span<@string> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<@string> ToSpan() => Value.ToSpan();
    public object Clone() => new DefinedStringArray3((array<@string>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<@string> IEnumerable<@string>.GetEnumerator() => ((IEnumerable<@string>)Value).GetEnumerator();
}

[GoType("[2][3]nint")]
public readonly struct DefinedIntMatrix2x3(array<array<nint>> value) : IArray<array<nint>>
{
    private array<array<nint>> Value => DefinedArrayBacking.Of(value, 2);
    public array<nint>[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref array<nint> this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (array<nint>)value!; }
    public Span<array<nint>> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<array<nint>> ToSpan() => Value.ToSpan();
    public object Clone() => new DefinedIntMatrix2x3((array<array<nint>>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<array<nint>> IEnumerable<array<nint>>.GetEnumerator() => ((IEnumerable<array<nint>>)Value).GetEnumerator();
}

[GoType("[2]array<nint>"), GoArrayDims(2, 3)]
public readonly struct StampedIntMatrix2x3(array<array<nint>> value) : IArray<array<nint>>
{
    private array<array<nint>> Value => DefinedArrayBacking.Of(value, 2);
    public array<nint>[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref array<nint> this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (array<nint>)value!; }
    public Span<array<nint>> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<array<nint>> ToSpan() => Value.ToSpan();
    public object Clone() => new StampedIntMatrix2x3((array<array<nint>>)Value.Clone());
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<array<nint>> IEnumerable<array<nint>>.GetEnumerator() => ((IEnumerable<array<nint>>)Value).GetEnumerator();
}
