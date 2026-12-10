// GenericNamedArrayZeroTests.cs - Gbtc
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

// A GENERIC named array (`type pair[T any] [2]T`) is a go2cs-gen wrapper struct like any named array, and its marker
// declares its own length ([2]). GoReflect.ZeroValueOf sized an array whenever the type was generic and dims were
// known, which is true of the wrapper too, so it asked pair<int32> for an (nint) constructor the wrapper does not have
// and died with a MissingMethodException that Go's recover() cannot see (reflect.Zero and reflect.New of pair[int32]).
// A named array allocates its declared length itself on first read, so its zero is its default.
//
// GenPair is hand-written in the shape go2cs-gen emits, because this project runs no generator.
[TestClass]
public class GenericNamedArrayZeroTests
{
    [TestMethod]
    public void TheZeroOfAGenericNamedArrayIsItsDefault()
    {
        GenPair<int> zero = (GenPair<int>)GoReflect.ZeroValueOf(typeof(GenPair<int>), [2])!;

        Assert.AreEqual((nint)2, zero.Length, "pair[int32]'s zero answers its declared length");
        Assert.AreEqual(0, zero[1]);
    }

    [TestMethod]
    public void ASizedNamedArrayIsBuiltWithoutALengthConstructor()
    {
        GenPair<int> made = (GenPair<int>)GoReflect.MakeSizedArray(typeof(GenPair<int>), [2], 0);

        Assert.AreEqual((nint)2, made.Length, "MakeSizedArray of pair[int32] at level 0");
    }

    [TestMethod]
    public void ReflectZeroAndNewOfAGenericNamedArrayAnswer()
    {
        reflect.Type t = reflect.TypeFor<GenPair<int>>();

        Assert.AreEqual((nint)2, reflect.Zero(t).Len(), "reflect.Zero(pair[int32]).Len()");

        reflect.Value made = reflect.New(t).Elem();
        made.Index(1).SetInt(7);
        Assert.AreEqual((nint)2, made.Len(), "reflect.New(pair[int32]).Elem().Len()");
        Assert.AreEqual(7L, made.Index(1).Int(), "a write through reflect lands");
    }
}

// The go2cs-gen shape of `type pair[T any] [2]T`: no constructor takes a length, and a zero value fills its own
// StrongBox with a new array<T>(2) the first time it is read, in place.
[GoType("[2]T")]
public struct GenPair<T> : IArray<T>
{
    private StrongBox<array<T>>? m_value;

    public array<T> Value => m_value is { } value ? value.Value : materializeValue();

    private array<T> materializeValue()
    {
        StrongBox<array<T>> created = new(new array<T>(2));
        return (Interlocked.CompareExchange(ref m_value, created, null) ?? created).Value;
    }

    public T[] Source => Value.Source;
    Array? IArray.Source => Value.Source;
    public nint Length => Value.Length;
    public ref T this[nint index] => ref Value[index];
    object? IArray.this[nint index] { get => Value[index]; set => Value[index] = (T)value!; }
    public Span<T> ꓸꓸꓸ => Value.ꓸꓸꓸ;
    public Span<T> ToSpan() => Value.ToSpan();
    public object Clone() => new GenPair<T> { m_value = new StrongBox<array<T>>((array<T>)Value.Clone()) };
    IEnumerator IEnumerable.GetEnumerator() => ((IEnumerable)Value).GetEnumerator();
    IEnumerator<T> IEnumerable<T>.GetEnumerator() => ((IEnumerable<T>)Value).GetEnumerator();
}
