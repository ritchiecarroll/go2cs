using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// builtin.ByteSeqToType<T>: Go's T(s) and T(b) into a type parameter of the string-or-bytes union, `T string | []byte`
// (charmbracelet/x/ansi's FirstGraphemeCluster, `return T(cluster)` from a string and from a []byte), which a C# cast
// cannot express (CS0030). Each answer is Go's: a string to []byte copies, a []byte to string copies, a []byte to
// []byte is the same slice, and a defined string or []byte type converts through its wrapper.
[TestClass]
public class ByteSeqTypeParamConversionTests
{
    // A defined string type's go2cs-gen wrapper, as far as the conversion reads it.
    private struct Label : IGoStringWrapper<Label>
    {
        public @string Text;

        public Label FromString(@string value) => new() { Text = value };
    }

    // A defined []byte type's go2cs-gen wrapper, as far as the conversion reads it.
    private struct Raw : IGoByteSliceWrapper<Raw>
    {
        public slice<byte> Bytes;

        public Raw FromBytes(slice<byte> value) => new() { Bytes = value };
    }

    // A type with no wrapper surface: the conversion refuses it by name.
    private struct Bytes;

    [TestMethod]
    public void AStringConvertsToEachUnionMember()
    {
        @string s = "héllo";

        Assert.AreEqual(s, builtin.ByteSeqToType<@string>(s));
        Assert.AreEqual("héllo", (string)(@string)builtin.ByteSeqToType<slice<byte>>(s));
        Assert.AreEqual(s, builtin.ByteSeqToType<Label>(s).Text);
    }

    [TestMethod]
    public void AStringToBytesIsACopy()
    {
        @string s = "abc";
        slice<byte> b = builtin.ByteSeqToType<slice<byte>>(s);

        b[0] = (byte)'z';

        Assert.AreEqual("abc", (string)s);
        Assert.AreEqual("zbc", (string)(@string)b);
    }

    [TestMethod]
    public void BytesToBytesIsTheSameSlice()
    {
        slice<byte> b = new byte[] { 1, 2, 3 }.slice();
        slice<byte> same = builtin.ByteSeqToType<slice<byte>>(b);

        same[1] = 9;

        Assert.AreEqual((byte)9, b[1]);
        Assert.AreEqual(b.Length, same.Length);
    }

    [TestMethod]
    public void BytesToStringIsACopy()
    {
        slice<byte> b = new byte[] { (byte)'x', (byte)'y' }.slice();
        @string s = builtin.ByteSeqToType<@string>(b);

        b[0] = (byte)'q';

        Assert.AreEqual("xy", (string)s);
        Assert.AreEqual("xy", (string)builtin.ByteSeqToType<Label>(new byte[] { (byte)'x', (byte)'y' }.slice()).Text);
    }

    [TestMethod]
    public void AStringToADefinedByteSliceIsACopy()
    {
        @string s = "abc";
        Raw raw = builtin.ByteSeqToType<Raw>(s);

        raw.Bytes[0] = (byte)'z';

        Assert.AreEqual("abc", (string)s);
        Assert.AreEqual("zbc", (string)(@string)raw.Bytes);
    }

    [TestMethod]
    public void BytesToADefinedByteSliceIsTheSameSlice()
    {
        slice<byte> b = new byte[] { 1, 2, 3 }.slice();
        Raw raw = builtin.ByteSeqToType<Raw>(b);

        raw.Bytes[1] = 9;

        Assert.AreEqual((byte)9, b[1]);
        Assert.AreEqual(b.Length, raw.Bytes.Length);
    }

    [TestMethod]
    public void ATypeWithNoWrapperIsRefusedByName()
    {
        NotSupportedException fromString = Assert.ThrowsException<NotSupportedException>(() => builtin.ByteSeqToType<Bytes>((@string)"a"));
        StringAssert.Contains(fromString.Message, "ByteSeqToType");
        StringAssert.Contains(fromString.Message, nameof(Bytes));

        Assert.ThrowsException<NotSupportedException>(() => builtin.ByteSeqToType<Bytes>(new byte[] { 1 }.slice()));
    }
}
