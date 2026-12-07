using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// The address of a Go fixed array whose box holds an <c>array&lt;E&gt;</c> with NO storage: a zero value built as
/// <c>default</c> rather than as its Go zero (a length-0 array where Go holds <c>[N]E</c>). The pointer conversion pins
/// the array's data, and a null backing has none, so <c>GCHandle</c> threw an <c>InvalidOperationException</c> ("Handle
/// is not initialized"). Go's <c>recover</c> cannot catch that, so it ended the process. Go never reaches this state,
/// so golib refuses it BY NAME as a go2cs limitation: a <see cref="PanicException"/> a recovering handler can catch.
/// </summary>
/// <remarks>
/// The red reading is the behavioral row <c>ReflectMakeSliceElementZero</c> before the refusal existed: reflect's
/// Grow left a <c>[4]bool</c> element at <c>default</c>, and taking its address died in
/// <c>PinnedBuffer.Pointer</c> through <c>ж&lt;T&gt;.pinnedArrayData</c> with that exception. The refusal is the
/// WIRING this file pays for: remove it and the assertion below reads an <c>InvalidOperationException</c>, which is
/// not the exact type it asks for.
/// </remarks>
[TestClass]
public class PinnedArrayNoStorageTests
{
    [TestMethod]
    public void TheAddressOfAnArrayWithNoStoragePanicsByName()
    {
        heap(default(array<byte>), out ж<array<byte>> Ꮡempty);

        PanicException panic = Assert.ThrowsException<PanicException>(() => (uintptr)Ꮡempty,
            "a storage-less array's address must refuse by name, not throw a CLR exception recover cannot catch");
        StringAssert.Contains(panic.Message, "address of a fixed-size array with no storage");
    }

    [TestMethod]
    public void TheAddressOfAnArrayWithStorageIsItsData()
    {
        ref array<byte> buf = ref heap(new array<byte>(4), out ж<array<byte>> Ꮡbuf);
        buf[2] = 0x5a;

        uintptr data = (uintptr)Ꮡbuf;

        Assert.AreNotEqual((uintptr)0, data, "an array with storage pins its data");
        unsafe
        {
            Assert.AreEqual((byte)0x5a, ((byte*)(nuint)data)[2], "the address is element 0 of the array's own backing");
        }
    }
}
