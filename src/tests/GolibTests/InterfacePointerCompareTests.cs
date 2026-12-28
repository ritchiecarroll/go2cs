using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

// `i == p` converts the pointer to an interface first. A nil pointer there is not the nil interface, and the interface
// that holds a nil pointer is equal to a nil pointer of its type. As a bare null both answers came out the wrong way
// around, and go/types panicked while it initialized under gotypesalias=0.
[TestClass]
public class InterfacePointerCompareTests
{
    private struct Point { public long X; }

    private struct Other { public long X; }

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
}
