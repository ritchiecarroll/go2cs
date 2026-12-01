using System.Collections;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// IChannel&lt;T&gt;'s two default members, the typed receive and its comma-ok twin, which a type parameter constrained
/// to IChannel&lt;T&gt; reaches (`[C ~chan E]`, ApproxChanConstraint). channel&lt;T&gt; and a generated named-channel
/// wrapper implement both with their own public members, so these tests use an implementer that has neither: every
/// untyped member forwards to a real channel&lt;T&gt;, and the defaults run their fallback through ChanRecv.
/// </summary>
[TestClass]
public class ChannelTypedReceiveDefaultTests
{
    private sealed class Forwarder<T>(channel<T> inner) : IChannel<T>
    {
        private IChannel Untyped => inner;

        public nint Capacity => inner.Capacity;

        public nint Length => inner.Length;

        public void Send(object value) => Untyped.Send(value);

        public object Receive() => Untyped.Receive();

        public bool Sent(object value) => Untyped.Sent(value);

        public bool Received(out object value) => Untyped.Received(out value);

        public void Close() => Untyped.Close();

        public bool ChanRecv(out object value, out bool ok, bool block) => Untyped.ChanRecv(out value, out ok, block);

        public void Send(in T value) => inner.Send(value);

        public bool Sent(in T value) => inner.Sent(value);

        public bool Received(out T value) => inner.Received(out value);

        public IEnumerator GetEnumerator() => ((IEnumerable)inner).GetEnumerator();
    }

    [TestMethod]
    public void TheDefaultTypedReceiveReturnsTheBufferedValuesThenTheZeroValue()
    {
        channel<nint> ch = new(2);
        IChannel<nint> c = new Forwarder<nint>(ch);

        ch.Send(7);
        ch.Send(8);
        ch.Close();

        Assert.AreEqual((nint)7, c.Receive());
        Assert.AreEqual((nint)8, c.Receive());
        Assert.AreEqual((nint)0, c.Receive(), "a closed, drained channel yields the zero value");
    }

    [TestMethod]
    public void TheDefaultCommaOkReceiveReportsFalseOnlyOnceTheClosedChannelIsDrained()
    {
        channel<@string> ch = new(1);
        IChannel<@string> c = new Forwarder<@string>(ch);

        ch.Send("x");
        ch.Close();

        (@string val, bool ok) = c.Receive(builtin.ꟷ);
        Assert.AreEqual((@string)"x", val);
        Assert.IsTrue(ok, "a buffered value on a closed channel is still a delivered send");

        (val, ok) = c.Receive(builtin.ꟷ);
        Assert.AreEqual((@string)"", val, "the zero value of string");
        Assert.IsFalse(ok, "a closed, drained channel reports ok == false");
    }

    [TestMethod]
    public void ChannelAndItsTypedMembersStillAnswerThroughTheInterface()
    {
        channel<nint> ch = new(1);
        IChannel<nint> c = ch;

        ch.Send(5);
        Assert.AreEqual((nint)5, c.Receive(), "channel<T>'s own public Receive() implements the interface member");
        ch.Close();
        (nint val, bool ok) = c.Receive(builtin.ꟷ);
        Assert.AreEqual((nint)0, val);
        Assert.IsFalse(ok);
    }
}
