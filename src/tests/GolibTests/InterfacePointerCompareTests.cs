using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using @unsafe = go.unsafe_package;

namespace GolibTests;

// `i == p` converts the pointer to an interface first. A nil pointer there is not the nil interface, and the interface
// that holds a nil pointer is equal to a nil pointer of its type. As a bare null both answers came out the wrong way
// around, and go/types panicked while it initialized under gotypesalias=0.
[TestClass]
public class InterfacePointerCompareTests
{
    private struct Point { public long X; }

    private struct Other { public long X; }

    // The shapes of the wrappers that go2cs-gen makes: a pointer as an interface, and an interface as another one.
    private sealed class PointerAsInterface(object box) : IжAdapter
    {
        public object? Box => box;
    }

    private sealed class InterfaceAsInterface(object value) : IInterfaceAdapter
    {
        public object? Value => value;
    }

    private static readonly ж<Point>? s_nil = null;

    [TestMethod]
    public void TheNilInterfaceIsNotANilPointer()
    {
        object? nothing = null;

        Assert.IsFalse(AreEqual(nothing, s_nil), "a nil interface equals a nil pointer");
        Assert.IsFalse(AreEqual(s_nil, nothing), "a nil pointer equals a nil interface");
    }

    [TestMethod]
    public void AnInterfaceHoldingANilPointerEqualsANilPointerOfItsType()
    {
        object held = s_nil.OrTypedNil();
        ж<Other>? other = null;

        Assert.IsTrue(AreEqual(held, s_nil), "the held nil pointer is not equal to a nil pointer");
        Assert.IsTrue(AreEqual(s_nil, held), "a nil pointer is not equal to the held one");
        Assert.IsFalse(AreEqual(held, other), "a nil pointer of another type is equal");
    }

    [TestMethod]
    public void ALivePointerKeepsItsIdentity()
    {
        ж<Point> point = Ꮡ(new Point { X = 1 }), same = point, copy = Ꮡ(new Point { X = 1 });
        object held = point;

        Assert.IsTrue(AreEqual(held, same), "the pointer is not equal to itself");
        Assert.IsFalse(AreEqual(held, copy), "two pointers to equal values are equal");
        Assert.IsFalse(AreEqual(held, s_nil), "a live pointer is equal to nil");
    }

    [TestMethod]
    public void TwoPointersStillCompareAsPointers()
    {
        // Inside a generic body both operands have the pointer's own type, where the nil literal and a zero are one nil.
        Assert.IsTrue(AreEqual(s_nil, s_nil.OrTypedNil()), "two nil pointers are not equal");
    }

    [TestMethod]
    public void PointersOfTwoTypesAreNotEqual()
    {
        ж<Other>? other = null;

        Assert.IsFalse(AreEqual(s_nil, other), "nil pointers of two types are equal");
        Assert.IsFalse(AreEqual(Ꮡ(new Point()), Ꮡ(new Other())), "pointers of two types are equal");
    }

    [TestMethod]
    public void OnePointerTypeInTwoBoxClassesIsOnePointer()
    {
        // The box of a slice element is not of the class that the box of a variable has.
        slice<Point> points = new(new Point[2]);
        ж<Point> first = Ꮡ(points, 0), again = Ꮡ(points, 0), second = Ꮡ(points, 1), alone = Ꮡ(new Point());

        Assert.AreNotEqual(first.GetType(), alone.GetType(), "the test has only one class of box");
        Assert.IsTrue(AreEqual((object)first, again), "a pointer to an element is not equal to itself");
        Assert.IsTrue(AreEqual(first, (object)again), "a pointer to an element is not equal to itself, other way around");
        Assert.IsFalse(AreEqual((object)first, second), "pointers to two elements are equal");
        Assert.IsFalse(AreEqual((object)first, alone), "pointers in two classes of box are equal");
        Assert.IsFalse(AreEqual((object)first, s_nil), "a pointer to an element is equal to nil");
    }

    [TestMethod]
    public void AWrappedPointerComparesAsThePointer()
    {
        ж<Point> point = Ꮡ(new Point());
        ж<Other>? other = null;
        object adapter = new PointerAsInterface(point), nilAdapter = new PointerAsInterface(s_nil.OrTypedNil());

        foreach (Func<object, object> wrap in new Func<object, object>[] { value => value, value => new InterfaceAsInterface(value) })
        {
            Assert.IsTrue(AreEqual(wrap(adapter), point), "the held pointer is not equal to the pointer");
            Assert.IsTrue(AreEqual(point, wrap(adapter)), "the pointer is not equal to the held one");
            Assert.IsFalse(AreEqual(wrap(adapter), s_nil), "a held live pointer is equal to nil");
            Assert.IsTrue(AreEqual(wrap(nilAdapter), s_nil), "the held nil pointer is not equal to a nil pointer");
            Assert.IsFalse(AreEqual(wrap(nilAdapter), other), "a held nil pointer is equal to one of another type");
            Assert.IsFalse(AreEqual(wrap(adapter), Ꮡ(new Other())), "a held pointer is equal to one of another type");
        }
    }

    [TestMethod]
    public void AValueIsNotAPointer()
    {
        Assert.IsFalse(AreEqual((object)(nint)0, s_nil), "zero equals a nil pointer");
        Assert.IsFalse(AreEqual((object)new Point(), Ꮡ(new Point())), "a struct equals a pointer to an equal one");
        Assert.IsFalse(AreEqual((object)(@string)"", s_nil), "a string equals a nil pointer");
    }

    [TestMethod]
    public void APointerIsNotAnUnsafePointer()
    {
        // unsafe.Pointer is a box of uintptr too, and no *uintptr.
        ж<uintptr>? word = null;
        object held = new @unsafe.Pointer(0);

        Assert.IsFalse(AreEqual(held, word), "a nil unsafe.Pointer equals a nil *uintptr");
        Assert.IsFalse(AreEqual(held, s_nil), "a nil unsafe.Pointer equals a nil pointer");
    }
}
