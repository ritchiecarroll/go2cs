using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests;

// C45-INTERIOR-REACH (owner ruling 2026-12-10, train 34). Two arms of the unsafe.Pointer-to-*T conversion
// (ж<T>.FromNumber), each pinned with the refusals that must remain.
//
// (a) THE ELEMENT STRIDE (ж.ElementStorage.cs). go-toml/v2's internal/danger.Stride moves between siblings of one
//     []Node by `unsafe.Pointer(uintptr(p) + uintptr(int(size)*k))`. An element of a REFERENCE-BEARING type has no
//     address, so the number is the element's order token (allocation base + index * Go stride) moved by k Go
//     strides. The interior walk goes down one element and never across, so the forward stride refused by the
//     arithmetic name and the backward one (onto element 0, the base itself, which nothing registered) panicked
//     on nil. The token's allocation id now maps back to the backing array and the stride's element answers.
//
// (b) THE SIZE-EQUAL PUN (GoReflect.InteriorAlias.cs header). json-iterator's reflect2 reads a field of a defined
//     integer type (`type MyInt int64`) through *int64. The walk stops on exact type only and refused it; the
//     scalar node it refused at offset 0 is now answered through the reinterpret view the direct conversion
//     builds, where neither side holds a reference and the sizes are equal.
[TestClass]
public class InteriorReachStrideAndPunTests
{
    // go-toml's Node shape, smaller: a slice field makes the element reference-bearing, so its pointer is a token.
    private struct Node
    {
        internal nint Kind;
        internal slice<byte> Data;
        internal nint Next;
    }

    // `type MyInt int64`, in the shape go2cs-gen emits for a defined basic type.
    [GoType("num:int64")]
    private readonly struct MyInt(long value)
    {
        private readonly long m_value = value;

        public static implicit operator MyInt(long value) => new(value);

        public static implicit operator long(MyInt value) => value.m_value;
    }

    // json-iterator's W1 fixture shape: an int, a string (so the struct is reference-bearing), a defined int64,
    // a uint64, a narrower int32 and a pointer slot.
    private struct Rec
    {
        internal nint N;
        internal @string S;
        internal MyInt M;
        internal ulong U;
        internal int Narrow;
        internal ж<long> P;
    }

    private static readonly nuint s_nodeStride = goSize<Node>();

    private static nuint goSize<T>()
    {
        Assert.IsTrue(GoReflect.TryGoSizeOf(typeof(T), null, out nuint size) && size != 0, "the premise: a known Go stride");
        return size;
    }

    private static nuint tokenOf<T>(ж<T> box) => (nuint)(uintptr)box;

    private static ж<T> at<T>(nuint number) => (ж<T>)(uintptr)number;

    private static slice<Node> nodes(int length)
    {
        slice<Node> s = make<slice<Node>>(length);

        for (int i = 0; i < length; i++)
            s[i] = new Node { Kind = 10 + i, Data = new slice<byte>(new byte[] { (byte)('a' + i) }), Next = 1 };

        return s;
    }

    private static nuint goOffsetOf<T>(string field)
    {
        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(typeof(T));

        for (int i = 0; i < fields.Length; i++)
        {
            if (fields[i].Name == field)
                return (nuint)GoReflect.GoFieldOffsets(typeof(T))![i];
        }

        throw new InvalidOperationException(field);
    }

    [TestMethod]
    public void Stride_ForwardLandsOnTheNextElementAndWritesLand()
    {
        slice<Node> s = nodes(4);
        ж<Node> first = Ꮡ(s, 1);
        Assert.AreEqual(PointerStorage.None, first.StorageKind, "the premise: a reference-bearing element is an order token");

        ж<Node> next = at<Node>(tokenOf(first) + s_nodeStride);

        Assert.AreEqual((nint)12, next.Value.Kind, "one stride forward is element 2");
        Assert.IsTrue(next == Ꮡ(s, 2), "and it is the same pointer as &s[2]");

        at<Node>(tokenOf(first) + 2 * s_nodeStride).ValueSlot.Kind = 99;
        Assert.AreEqual((nint)99, s[3].Kind, "a write through two strides lands in s[3]");
    }

    [TestMethod]
    public void Stride_BackwardOntoElementZeroWhichNothingRegistered()
    {
        slice<Node> s = nodes(3);
        ж<Node> back = at<Node>(tokenOf(Ꮡ(s, 2)) - 2 * s_nodeStride);

        Assert.AreEqual((nint)10, back.Value.Kind, "two strides back is element 0, the allocation base itself");
        Assert.IsTrue(back == Ꮡ(s, 0));
    }

    [TestMethod]
    public void Stride_ReachesTheBackingPastAReslice()
    {
        slice<Node> s = nodes(4);
        slice<Node> sub = s[1..2];

        ж<Node> past = at<Node>(tokenOf(Ꮡ(sub, 0)) + 2 * s_nodeStride);

        Assert.AreEqual((nint)13, past.Value.Kind, "Go's stride walks the backing array, not the slice's length");
    }

    [TestMethod]
    public void Stride_RemainderWalksIntoAFieldOfTheKthElement()
    {
        slice<Node> s = nodes(3);
        nuint next = goOffsetOf<Node>(nameof(Node.Next));

        at<nint>(tokenOf(Ꮡ(s, 0)) + 2 * s_nodeStride + next).ValueSlot = 7;

        Assert.AreEqual((nint)7, s[2].Next, "base + 2 strides + the field's Go offset is &s[2].Next");
        Assert.AreEqual((nint)1, s[1].Next, "and no neighbour moved");
    }

    [TestMethod]
    public void Stride_PastTheBackingArrayIsRefused()
    {
        slice<Node> s = nodes(2);
        ж<Node> zero = Ꮡ(s, 0);

        PanicException caught = Assert.ThrowsException<PanicException>(
            () => _ = at<Node>(tokenOf(zero) + 2 * s_nodeStride), "one element past the backing array names no element");

        StringAssert.Contains(caught.Message, "unsafe pointer arithmetic", "by the arithmetic refusal's own name");
        GC.KeepAlive(zero);
    }

    [TestMethod]
    public void Stride_ACollectedBackingAnswersNothing()
    {
        nuint token = collectedElementToken();

        GC.Collect();
        GC.WaitForPendingFinalizers();
        GC.Collect();

        Assert.IsNull(ElementStorages.Element(token + s_nodeStride, out _), "the table holds its backing weakly and never resurrects it");
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint collectedElementToken() => tokenOf(Ꮡ(nodes(3), 0));

    [TestMethod]
    public void Pun_DefinedIntAndUnsignedThroughInt64AtFieldOffsets()
    {
        ж<Rec> box = Ꮡ(new Rec { N = 7, S = "s", M = 8, U = 9 });
        Assert.AreEqual(PointerStorage.None, box.StorageKind, "the premise: a string-bearing struct is an order token");
        nuint token = tokenOf(box);

        Assert.AreEqual(7L, at<long>(token).Value, "int (a CLR nint) read as int64 at offset 0");
        Assert.AreEqual(8L, at<long>(token + goOffsetOf<Rec>(nameof(Rec.M))).Value, "MyInt read as int64");
        Assert.AreEqual(9L, at<long>(token + goOffsetOf<Rec>(nameof(Rec.U))).Value, "uint64 read as int64");

        at<long>(token + goOffsetOf<Rec>(nameof(Rec.M))).ValueSlot = 80;
        Assert.AreEqual(80L, (long)box.Value.M, "a write through the pun lands in the field");
    }

    // json-iterator's W1 at offset 0: the defined field is the struct's first, so the number is the box's own token.
    private struct DefinedFirst
    {
        internal MyInt M;
        internal @string S;
    }

    [TestMethod]
    public void Pun_DefinedIntAtOffsetZeroOfAReferenceBearingStruct()
    {
        ж<DefinedFirst> box = Ꮡ(new DefinedFirst { M = 5, S = "t" });
        ж<long> pun = at<long>(tokenOf(box));

        Assert.AreEqual(5L, pun.Value, "MyInt at offset 0 read as int64, through the walk's terminal and not the flagged carrier");
        Assert.IsFalse(pun.IsNative, "a managed alias, not a native number");
    }

    [TestMethod]
    public void Pun_Int32AskedAsInt64IsRefused()
    {
        ж<Rec> box = Ꮡ(new Rec { S = "s", Narrow = 3 });

        Assert.ThrowsException<PanicException>(
            () => _ = at<long>(tokenOf(box) + goOffsetOf<Rec>(nameof(Rec.Narrow))).Value,
            "an int32 node is narrower than int64: a size mismatch keeps the refusal");
    }

    [TestMethod]
    public void Pun_APointerSlotAskedAsInt64IsRefused()
    {
        ж<Rec> box = Ꮡ(new Rec { S = "s", P = Ꮡ(4L) });

        Assert.ThrowsException<PanicException>(
            () => _ = at<long>(tokenOf(box) + goOffsetOf<Rec>(nameof(Rec.P))).Value,
            "a pointer slot holds a reference: the pun never reads one as an integer");
    }
}
