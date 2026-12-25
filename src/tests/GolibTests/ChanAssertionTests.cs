using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// A channel's direction in a type assertion and in interface equality: Go's <c>chan T</c>, <c>&lt;-chan T</c> and
/// <c>chan&lt;- T</c> are one <see cref="channel{T}"/>, so golib has to test the direction the value carries.
/// </summary>
[TestClass]
public class ChanAssertionTests
{
    [TestMethod]
    public void AnAssertionMatchesOnlyTheDirectionTheValueCarries()
    {
        channel<nint> c = new(1);
        GoChanDir[] directions = [GoChanDir.Both, GoChanDir.Recv, GoChanDir.Send];
        object[] values = [c, c.AsRecvOnly(), c.AsSendOnly()];

        for (int i = 0; i < values.Length; i++)
        {
            for (int j = 0; j < directions.Length; j++)
            {
                (channel<nint> got, bool ok) = values[i]._ᶜʰ<channel<nint>>(true, directions[j]);

                Assert.AreEqual(i == j, ok, $"a {directions[i]} value asserted to {directions[j]}");
                Assert.AreEqual(ok, got == c, "a match yields the channel, a miss the nil channel");
            }
        }
    }

    [TestMethod]
    public void ANestedChannelComparesTheWholeChain()
    {
        channel<channel<nint>> plain = new(0);
        channel<channel<nint>> ofRecv = new(0, ChanCargo.Of([GoChanDir.Both, GoChanDir.Recv], null));

        Assert.IsTrue(((object)plain)._ᶜʰ<channel<channel<nint>>>(true, GoChanDir.Both, GoChanDir.Both).Item2);
        Assert.IsFalse(((object)plain)._ᶜʰ<channel<channel<nint>>>(true, GoChanDir.Both, GoChanDir.Recv).Item2);
        Assert.IsTrue(((object)ofRecv)._ᶜʰ<channel<channel<nint>>>(true, GoChanDir.Both, GoChanDir.Recv).Item2);
        Assert.IsFalse(((object)ofRecv)._ᶜʰ<channel<channel<nint>>>(true, GoChanDir.Both, GoChanDir.Both).Item2);
    }

    [TestMethod]
    public void ANarrowingReplacesOnlyTheOutermostDirection()
    {
        channel<channel<nint>> ofRecv = new(0, ChanCargo.Of([GoChanDir.Both, GoChanDir.Recv], null));
        ChanCargo narrowed = ofRecv.AsSendOnly().Cargo!;

        CollectionAssert.AreEqual(new[] { GoChanDir.Send, GoChanDir.Recv }, narrowed.DirChain);
        Assert.AreEqual(GoChanDir.Both, ofRecv.Cargo!.DirChain![0], "the source keeps its own chain");

        nint[] dims = [3];
        channel<array<nint>> ofArray = new(0, ChanCargo.Of((GoChanDir[]?)null, dims));
        Assert.AreSame(dims, ofArray.AsRecvOnly().Cargo!.ElemDims, "an array element keeps its length");
        Assert.AreEqual(GoChanDir.Recv, ofArray.AsRecvOnly().Direction);

        Assert.AreSame(ChanCargo.Of(GoChanDir.Recv), new channel<nint>(0).AsSendOnly().AsRecvOnly().Cargo, "a scalar direction stays interned");
    }

    [TestMethod]
    public void AFailedAssertionPanicsAndANilInterfaceMatchesNothing()
    {
        object recv = new channel<nint>(0).AsRecvOnly();

        Assert.ThrowsException<PanicException>(() => recv._ᶜʰ<channel<nint>>(GoChanDir.Both));
        Assert.ThrowsException<PanicException>(() => ((object)null!)._ᶜʰ<channel<nint>>(GoChanDir.Both));
        Assert.IsFalse(((object)null!)._ᶜʰ<channel<nint>>(true, GoChanDir.Both).Item2);
        Assert.IsFalse(((object)(nint)1)._ᶜʰ<channel<nint>>(true, GoChanDir.Both).Item2);
    }

    [TestMethod]
    public void ANilChannelFromATypeParameterAnswersToEveryDirection()
    {
        // Inside a generic function the managed type is all there is: a nil channel<nint> may be any of the three Go types.
        object fromT = default(channel<nint>).OrTypedNilOf()!;
        object both = default(channel<nint>);
        object recv = default(channel<nint>).AsRecvOnly();
        object send = default(channel<nint>).AsSendOnly();

        foreach (GoChanDir direction in new[] { GoChanDir.Both, GoChanDir.Recv, GoChanDir.Send })
        {
            Assert.IsTrue(fromT._ᶜʰ<channel<nint>>(true, direction).Item2, $"a T's nil: {direction}");
            Assert.AreEqual(direction == GoChanDir.Both, both._ᶜʰ<channel<nint>>(true, direction).Item2, $"nil chan: {direction}");
            Assert.AreEqual(direction == GoChanDir.Recv, recv.OrTypedNilOf()!._ᶜʰ<channel<nint>>(true, direction).Item2, $"nil <-chan: {direction}");
        }

        foreach (object known in new[] { both, recv, send })
            Assert.IsTrue(AreEqual(fromT, known) && AreEqual(known, fromT));

        Assert.IsFalse(AreEqual(both, recv) || AreEqual(recv, send), "a nil channel that names its direction, or is known to be two-way");

        // One that says what it is, and a live one, cross as they are.
        channel<nint> live = new(1);
        Assert.IsFalse(AreEqual(default(channel<nint>).AsRecvOnly().OrTypedNilOf(), send));
        Assert.IsFalse(AreEqual(live.OrTypedNilOf(), live.AsRecvOnly()));
        Assert.IsTrue(AreEqual(live.OrTypedNilOf(), live));
    }

    [TestMethod]
    public void AnArrayElementsLengthAndTheDirectionBothDecide()
    {
        channel<array<nint>> c = new(0, ChanCargo.Of(null, [2]));
        object recv = c.AsRecvOnly();

        Assert.IsTrue(recv._ᶜʰ<channel<array<nint>>>(true, [GoChanDir.Recv], dims: [2]).Item2);
        Assert.IsFalse(recv._ᶜʰ<channel<array<nint>>>(true, [GoChanDir.Both], dims: [2]).Item2, "the length alone does not match");
        Assert.IsFalse(recv._ᶜʰ<channel<array<nint>>>(true, [GoChanDir.Recv], dims: [3]).Item2, "the direction alone does not match");
        Assert.IsTrue(c.HasDirections([GoChanDir.Both], dims: [2]));
        Assert.IsFalse(c.HasDirections([GoChanDir.Both], dims: [3]));

        PanicException wrong = Assert.ThrowsException<PanicException>(() => recv._ᶜʰ<channel<array<nint>>>([GoChanDir.Both], dims: [3]));
        StringAssert.Contains(wrong.Message, "<-chan [2]int, not chan [3]int");
    }

    [TestMethod]
    public void InterfaceEqualityComparesTheDirectionAndTheTypedOperatorDoesNot()
    {
        channel<nint> c = new(0);
        object both = c;
        object recv = c.AsRecvOnly();

        // Boxed operands: two typed ones bind AreEqual<T>, the comparison of one static type.
        Assert.IsTrue(AreEqual(both, (object)c));
        Assert.IsTrue(AreEqual(recv, (object)c.AsRecvOnly()));
        Assert.IsFalse(AreEqual(both, recv));
        Assert.IsFalse(AreEqual((object)c.AsSendOnly(), recv));
        Assert.IsTrue(c == c.AsRecvOnly(), "Go's typed comparison is identity alone");
    }
}
