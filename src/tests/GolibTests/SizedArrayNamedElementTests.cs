// SizedArrayNamedElementTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

// GoReflect.MakeSizedArray builds an array from a dims vector one level at a time. A NAMED array element (`type quad
// [4]int32`, held in a `[2]quad`) is its own type: its length comes from its declaration, and the go2cs-gen wrapper
// allocates its own storage. The dims vector still carries that length ([2, 4]), so a walk that does not stop at the
// named element asks the wrapper for an (nint) constructor it does not have and dies with a MissingMethodException,
// which Go's recover() cannot see (reflect.New and reflect.Zero of [2]quad, ArrayOf(2, quad), a [][2]quad's Elem()).
//
// The wrapper below is hand-written in the shape go2cs-gen emits for a named array (an IArray<T> struct over a
// StrongBox it fills in place on first read), because this project runs no generator.
[TestClass]
public class SizedArrayNamedElementTests
{
    [TestMethod]
    public void TheWalkStopsAtANamedElement()
    {
        // [2]quad: the cargo is [2, 4], and the 4 is quad's own.
        array<GenQuad> outer = (array<GenQuad>)GoReflect.MakeSizedArray(typeof(array<GenQuad>), [2, 4], 0);

        Assert.AreEqual((nint)2, outer.Length, "the outer, unnamed length comes from the dims");

        for (int i = 0; i < 2; i++)
            Assert.AreEqual((nint)4, outer[i].Length, $"element {i} answers quad's declared length");

        outer[1][3] = 7;
        Assert.AreEqual(7, outer[1][3], "a write to an element lands in that element");
        Assert.AreEqual(0, outer[0][3], "each element has its own storage");
    }

    [TestMethod]
    public void TheWalkStopsAtANamedElementBelowAnUnnamedLevel()
    {
        // [3][2]quad: two unnamed levels from the dims, then quad from its declaration.
        array<array<GenQuad>> outer = (array<array<GenQuad>>)GoReflect.MakeSizedArray(typeof(array<array<GenQuad>>), [3, 2, 4], 0);

        Assert.AreEqual((nint)3, outer.Length);
        Assert.AreEqual((nint)2, outer[2].Length, "the inner unnamed level is built at its dims length");
        Assert.AreEqual((nint)4, outer[2][1].Length, "the named element answers its declared length");
    }

    [TestMethod]
    public void AZeroOfAnArrayOfANamedArrayIsBuilt()
    {
        array<GenQuad> zero = (array<GenQuad>)GoReflect.ZeroValueOf(typeof(array<GenQuad>), [2, 4])!;

        Assert.AreEqual((nint)2, zero.Length);
        Assert.AreEqual((nint)4, zero[0].Length);
        Assert.AreEqual((nint)4, zero[1].Length);
    }

    [TestMethod]
    public void NewAndZeroOfArrayOfANamedArrayAnswer()
    {
        // reflect.ArrayOf(2, TypeFor[quad]) carries [2, 4]: the 2 from the call, the 4 from quad's marker.
        reflect.Type t = reflect.ArrayOf(2, reflect.TypeFor<GenQuad>());

        Assert.AreEqual((nint)2, t.Len());
        Assert.AreEqual((nint)4, t.Elem().Len());

        reflect.Value made = reflect.New(t).Elem();
        Assert.AreEqual((nint)2, made.Len(), "New(ArrayOf(2, quad)).Elem().Len()");
        Assert.AreEqual((nint)4, made.Index(1).Len(), "New(ArrayOf(2, quad)).Elem().Index(1).Len()");

        reflect.Value zero = reflect.Zero(t);
        Assert.AreEqual((nint)2, zero.Len(), "Zero(ArrayOf(2, quad)).Len()");
        Assert.AreEqual((nint)4, zero.Index(0).Len(), "Zero(ArrayOf(2, quad)).Index(0).Len()");
    }
}

// The go2cs-gen shape of `type quad [4]int32`: no constructor takes a length, and a zero value fills its own StrongBox
// with a new array<int32>(4) the first time it is read, in place.
[GoType("[4]int32")]
public struct GenQuad : IArray<int>
{
    private StrongBox<array<int>>? m_value;

    public array<int> Value => m_value is { } value ? value.Value : materializeValue();

    private array<int> materializeValue()
    {
        StrongBox<array<int>> created = new(new array<int>(4));
        return (Interlocked.CompareExchange(ref m_value, created, null) ?? created).Value;
    }

    public int[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref int this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (int)value!; }
    public Span<int> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<int> ToSpan() => Value.ToSpan();
    public object Clone() => new GenQuad { m_value = new StrongBox<array<int>>((array<int>)Value.Clone()) };
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<int> IEnumerable<int>.GetEnumerator() => ((IEnumerable<int>)Value).GetEnumerator();
}
