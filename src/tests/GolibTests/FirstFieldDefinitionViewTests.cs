// FirstFieldDefinitionViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Go's PREFIX UPCAST through a defined type: protobuf's <c>(*messageState)(unsafe.Pointer(m))</c> on every
/// <c>ProtoReflect()</c>, where <c>m</c>'s first field is a <c>MessageState</c> and <c>type messageState MessageState</c>.
/// </summary>
/// <remarks>
/// The keying is RULED (COORD, 2026-12-06): Go type identity of the underlying structs, read off go2cs-gen's defined-type
/// wrapper (<c>[GoType("U")]</c> over a single <c>m_value</c>). Criteria: the upcast aliases the first field, both ways;
/// the reverse cast answers the ORIGINAL box; a struct merely layout-identical to the first field, or a plain one-field
/// struct over it, is NOT related and keeps today's refusal at the dereference.
/// </remarks>
[TestClass]
public class FirstFieldDefinitionViewTests
{
    public struct Info
    {
        internal long id;
    }

    // MessageState: reference-bearing, so the address route cannot serve a view of it.
    public struct State
    {
        internal ж<Info>? mi;
        internal long tag;
    }

    // `type messageState MessageState`, as go2cs-gen writes a defined type over a struct.
    [GoType("State")]
    public struct StateView
    {
        private State m_value;

        [UnscopedRef] internal ref ж<Info>? mi => ref m_value.mi;

        [UnscopedRef] internal ref long tag => ref m_value.tag;
    }

    // `type stateChain StateView`: a chain of definitions over the same struct.
    [GoType("StateView")]
    public struct StateChain
    {
        private StateView m_value;

        [UnscopedRef] internal ref long tag => ref m_value.tag;
    }

    // A generated message: the state first, with its field-box table.
    public struct Msg : IGoFieldBoxSource
    {
        internal State st;
        internal long size;

        internal static ref State Ꮡst(ref Msg instance) => ref instance.st;

        internal static ref long Ꮡsize(ref Msg instance) => ref instance.size;

        object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "st" => ((ж<Msg>)parentBox).of(Ꮡst),
            "size" => ((ж<Msg>)parentBox).of(Ꮡsize),
            _ => null
        };
    }

    // Layout-identical to State, but no definition relates them.
    public struct Lookalike
    {
        internal ж<Info>? mi;
        internal long tag;
    }

    // A plain one-field struct over State: the same layout, not a defined type.
    public struct Holder
    {
        internal State s;
    }

    // reflect's `type rtype struct { t abi.Type }`: a one-field record over a reference-bearing struct, with its
    // field-box table, whose view over a State box names the same storage under the same order token.
    public struct StateRecord : IGoFieldBoxSource
    {
        internal State st;

        internal static ref State Ꮡst(ref StateRecord instance) => ref instance.st;

        object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "st" => ((ж<StateRecord>)parentBox).of(Ꮡst),
            _ => null
        };
    }

    [TestMethod]
    public void AnUpcastToTheFirstFieldsDefinedTypeAliasesIt_BothWays()
    {
        builtin.heap(new Msg { st = new State { tag = 1 }, size = 5 }, out ж<Msg> msg);
        ж<StateView> view = msg.Reinterpret<Msg, StateView>();

        ж<Info> info = new StandardBox<Info>(new Info { id = 7 });
        view.Value.mi = info;
        Assert.AreSame(info, msg.Value.st.mi, "a write through the defined-type view is the message's first field");

        msg.Value.st.tag = 9;
        Assert.AreEqual(9L, view.Value.tag, "and a write to the field is seen through the view");
        Assert.AreEqual(5L, msg.Value.size, "the rest of the message is untouched");
    }

    [TestMethod]
    public void TheReverseCastReturnsTheOriginalBox()
    {
        builtin.heap(new Msg { size = 3 }, out ж<Msg> msg);
        ж<StateView> view = msg.Reinterpret<Msg, StateView>();

        Assert.AreSame(msg, view.Reinterpret<StateView, Msg>(), "(*Msg)(unsafe.Pointer(ms)) is the message itself");
    }

    [TestMethod]
    public void AChainOfDefinitionsIsTheSameStruct()
    {
        builtin.heap(new Msg { st = new State { tag = 4 } }, out ж<Msg> msg);
        ж<StateChain> chain = msg.Reinterpret<Msg, StateChain>();

        Assert.AreEqual(4L, chain.Value.tag);
        chain.Value.tag = 8;
        Assert.AreEqual(8L, msg.Value.st.tag);
        Assert.AreSame(msg, chain.Reinterpret<StateChain, Msg>());
    }

    [TestMethod]
    public void ALayoutIdenticalUnrelatedStructIsRefused()
    {
        builtin.heap(new Msg(), out ж<Msg> msg);

        AssertRefusedAtDereference(msg.Reinterpret<Msg, Lookalike>(), "a struct with State's fields but no definition relating them");
        AssertRefusedAtDereference(msg.Reinterpret<Msg, Holder>(), "a plain one-field struct over State is not a defined type");
    }

    [TestMethod]
    public void TheDefinitionRelationIsGoTypeIdentityNotLayout()
    {
        Assert.IsTrue(DefinitionIdentity.Same(typeof(State), typeof(StateView)));
        Assert.IsTrue(DefinitionIdentity.Same(typeof(StateView), typeof(State)), "either direction");
        Assert.IsTrue(DefinitionIdentity.Same(typeof(StateChain), typeof(State)), "through a chain");
        Assert.IsFalse(DefinitionIdentity.Same(typeof(State), typeof(State)), "the same type is no definition hop");
        Assert.IsFalse(DefinitionIdentity.Same(typeof(State), typeof(Lookalike)), "layout alone relates nothing");
        Assert.IsFalse(DefinitionIdentity.Same(typeof(State), typeof(Holder)), "nor does a one-field struct");
    }

    // ---- The same upcast from an unsafe.Pointer VALUE: unsafe.Pointer.To<T> (W10) ----
    //
    // impl's MessageStateOf is `(*messageState)(unsafe.Pointer(p))` with p a protoimpl.Pointer, so the converter emits
    // To<messageState>(p), which knows only T. Msg's State holds a reference, so p is the message's ORDER TOKEN; the
    // reference-free message below is the address form of the same pointer.

    // A reference-free state and message: the pointer is a pinned address, not a token.
    public struct FlatState
    {
        internal long tag;
    }

    [GoType("FlatState")]
    public struct FlatStateView
    {
        private FlatState m_value;

        [UnscopedRef] internal ref long tag => ref m_value.tag;
    }

    public struct FlatMsg : IGoFieldBoxSource
    {
        internal FlatState st;
        internal long size;

        internal static ref FlatState Ꮡst(ref FlatMsg instance) => ref instance.st;

        internal static ref long Ꮡsize(ref FlatMsg instance) => ref instance.size;

        object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "st" => ((ж<FlatMsg>)parentBox).of(Ꮡst),
            "size" => ((ж<FlatMsg>)parentBox).of(Ꮡsize),
            _ => null
        };
    }

    // The state as the SECOND field: not at offset 0, so no upcast reaches it.
    public struct SecondMsg : IGoFieldBoxSource
    {
        internal long size;
        internal State st;

        internal static ref long Ꮡsize(ref SecondMsg instance) => ref instance.size;

        internal static ref State Ꮡst(ref SecondMsg instance) => ref instance.st;

        object? IGoFieldBoxSource.FieldBox(string field, object parentBox) => field switch
        {
            "size" => ((ж<SecondMsg>)parentBox).of(Ꮡsize),
            "st" => ((ж<SecondMsg>)parentBox).of(Ꮡst),
            _ => null
        };
    }

    [TestMethod]
    public void ToOverAMessagesTokenTakesTheFirstFieldsDefinedTypeView_BothWays()
    {
        builtin.heap(new Msg { st = new State { tag = 1 }, size = 5 }, out ж<Msg> msg);
        ж<StateView> view = @unsafe.Pointer.To<StateView>(@unsafe.Pointer.FromPinnedBox(msg));

        ж<Info> info = new StandardBox<Info>(new Info { id = 7 });
        view.Value.mi = info;
        Assert.AreSame(info, msg.Value.st.mi, "a write through To's view is the message's first field");

        msg.Value.st.tag = 9;
        Assert.AreEqual(9L, view.Value.tag, "and a write to the field is seen through the view");
        Assert.AreEqual(5L, msg.Value.size, "the rest of the message is untouched");
    }

    [TestMethod]
    public void ToAndReinterpretNameOnePointer()
    {
        builtin.heap(new Msg(), out ж<Msg> msg);
        ж<StateView> fromTo = @unsafe.Pointer.To<StateView>(@unsafe.Pointer.FromPinnedBox(msg));
        ж<StateView> again = @unsafe.Pointer.To<StateView>(@unsafe.Pointer.FromPinnedBox(msg));
        ж<StateView> fromReinterpret = msg.Reinterpret<Msg, StateView>();

        Assert.IsTrue(fromTo == again, "two ProtoReflect calls answer one *messageState");
        Assert.IsTrue(fromTo == fromReinterpret, "(*messageState)(p) is one pointer however p was formed");
        Assert.AreSame(msg, fromTo.Reinterpret<StateView, Msg>(), "and the reverse cast returns the message");
    }

    [TestMethod]
    public void ToOverAReferenceFreeMessagesAddressTakesTheSameView()
    {
        builtin.heap(new FlatMsg { st = new FlatState { tag = 2 }, size = 6 }, out ж<FlatMsg> msg);
        ж<FlatStateView> view = @unsafe.Pointer.To<FlatStateView>(@unsafe.Pointer.FromPinnedBox(msg));

        Assert.IsInstanceOfType(view, typeof(FieldRefBox<FlatStateView>), "the field's managed view, as Reinterpret answers");
        view.Value.tag = 3;
        Assert.AreEqual(3L, msg.Value.st.tag);
        Assert.AreEqual(6L, msg.Value.size);
    }

    [TestMethod]
    public void ToKeepsTodaysAnswerWhereTheFirstFieldIsNotTheTargetByDefinition()
    {
        builtin.heap(new Msg(), out ж<Msg> msg);
        AssertRefusedAtDereference(@unsafe.Pointer.To<Lookalike>(@unsafe.Pointer.FromPinnedBox(msg)), "a struct with State's fields but no definition relating them");

        builtin.heap(new SecondMsg(), out ж<SecondMsg> second);
        AssertRefusedAtDereference(@unsafe.Pointer.To<StateView>(@unsafe.Pointer.FromPinnedBox(second)), "State as the second field is not at offset 0");
    }

    // reflect's typeOff over W11's receiver mint (ReflectOffsetResolutionTests): a pointer to a box answers that box,
    // even after a view of the same storage was pinned and so became its root's current box.
    [TestMethod]
    public void ToOverATokenAnswersTheBoxThePointerCarriesNotTheRootsLastPinnedView()
    {
        builtin.heap(new State { tag = 8 }, out ж<State> state);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(state);

        ж<StateRecord> record = state.Reinterpret<State, StateRecord>();
        @unsafe.Pointer viaRecord = @unsafe.Pointer.FromPinnedBox(record);

        Assert.AreEqual((uintptr)p, (uintptr)viaRecord, "the record's view does not share the state's order token: the shape is not reflect's");
        Assert.AreSame(state, @unsafe.Pointer.To<State>(p), "(*State)(p) is not the box p carries once a view of its storage was pinned");
    }

    private static void AssertRefusedAtDereference<T>(ж<T> derived, string what)
    {
        try
        {
            _ = derived.Value;
        }
        catch (PanicException)
        {
            return;
        }

        Assert.Fail($"{what} must keep today's refusal at the dereference");
    }
}
