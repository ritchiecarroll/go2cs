// FirstFieldDefinitionViewTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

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
