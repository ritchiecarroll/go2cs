using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// builtin.BoolToType<T> and TypeToBool<T>: Go's T(b) and bool(t) with a `~bool` type parameter, for bool itself and for a
// defined bool type through its wrapper.
[TestClass]
public class BoolTypeParamConversionTests
{
    // A defined bool type's go2cs-gen wrapper, as far as the conversions read it.
    private struct Flag : IGoBoolWrapper<Flag>
    {
        public bool Up;

        public Flag FromBool(bool value) => new() { Up = value };

        public bool ToBool(Flag value) => value.Up;
    }

    // A type with no wrapper surface: both conversions refuse it by name.
    private struct Other;

    [TestMethod]
    public void EachBoolConvertsBothWays()
    {
        foreach (bool value in new[] { false, true })
        {
            Assert.AreEqual(value, builtin.BoolToType<bool>(value));
            Assert.AreEqual(value, builtin.TypeToBool(value));
            Assert.AreEqual(value, builtin.BoolToType<Flag>(value).Up);
            Assert.AreEqual(value, builtin.TypeToBool(new Flag { Up = value }));
        }
    }

    [TestMethod]
    public void ATypeWithNoWrapperIsRefusedByName()
    {
        StringAssert.Contains(Assert.ThrowsException<NotSupportedException>(() => builtin.BoolToType<Other>(true)).Message, nameof(Other));
        StringAssert.Contains(Assert.ThrowsException<NotSupportedException>(() => builtin.TypeToBool(default(Other))).Message, nameof(Other));
    }
}
