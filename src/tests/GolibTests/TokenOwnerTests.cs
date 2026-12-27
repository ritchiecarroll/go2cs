// TokenOwnerTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Runtime.CompilerServices;
using System.Threading;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// A field found by its offset in a struct that holds a reference: the number is the struct's token plus the offset, and the
/// table that names the struct for a token holds it weakly, under its latest pointer. A pointer to another view of the same
/// struct may be that latest one, and garbage: the struct's own box, or the box the pointer carries, answers then.
/// </summary>
/// <remarks>
/// Before, the read was a nil dereference (protobuf's TestParallelMarshalMixed: one goroutine's view died while another read
/// a field of the message).
/// </remarks>
[TestClass]
public class TokenOwnerTests
{
    // In Go: first at 0, two words; name at 16; count at 32.
    private struct message
    {
        internal object first;
        internal @string name;
        internal ж<int> count;

        internal static ref object Ꮡfirst(ref message instance) => ref instance.first;
        internal static ref @string Ꮡname(ref message instance) => ref instance.name;
    }

    private struct twin
    {
        internal object first;
        internal @string name;
        internal ж<int> count;
    }

    private static ж<message> New() => new StandardBox<message>(new message { name = "ab", count = new StandardBox<int>(3) });

    // The number of a view that nothing keeps.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static nuint Passing(ж<message> m) => (nuint)(uintptr)m.Reinterpret<message, twin>();

    private static void Collect()
    {
        for (int i = 0; i < 3; i++)
        {
            GC.Collect();
            GC.WaitForPendingFinalizers();
        }
    }

    [TestMethod]
    public void AfterALaterViewDiedTheNumberStillNamesTheStruct()
    {
        ж<message> m = New();
        nuint token = (nuint)(uintptr)m;

        Assert.AreEqual(token, Passing(m), "the premise: a view of the struct has its number");
        Collect();
        Assert.IsTrue(ManagedPointerTokens.IsTokenArithmetic(token + 16));
        Assert.AreEqual((@string)"ab", @unsafe.Pointer.To<@string>((uintptr)(token + 16)).Value);

        Passing(m);
        Collect();
        @unsafe.Pointer count = @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(m), 32)));
        Assert.AreEqual(3, @unsafe.Pointer.To<int>(count).Value);
        GC.KeepAlive(m);
    }

    // The struct's own box was never made a number: the table knows the view alone, whose type is only a part of the struct.
    [TestMethod]
    public void ThePointerItselfAnswersForTheStructItCarries()
    {
        ж<message> m = New();
        ж<object> first = m.of(message.Ꮡfirst);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(first);

        Assert.AreEqual((@string)"ab", @unsafe.Pointer.To<@string>(@unsafe.Add(p, 16)).Value);
        Assert.AreEqual(3, @unsafe.Pointer.To<int>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Add(p, 32)))).Value);
        Assert.IsTrue(@unsafe.Pointer.To<@string>(@unsafe.Add(p, 16)) == m.of(message.Ꮡname));

        // Not past the struct, and not for a number of another one.
        Assert.ThrowsException<PanicException>(() => @unsafe.Pointer.To<@string>(@unsafe.Add(p, 64)).Value);
        Assert.IsNull(ManagedPointerTokens.CarriedAt(first, (nuint)(uintptr)New() + 8, out _));
        GC.KeepAlive(m);
    }

    // reflect.NewAt asks the same: a pointer to a field moved to another field of the struct, where no pointer to the
    // struct was ever a number. It answered a zero, so protobuf's reflection read a message held by value as empty.
    [TestMethod]
    public void NewAtAsksThePointerToo()
    {
        ж<message> m = New();
        ж<object> first = m.of(message.Ꮡfirst);
        nuint name = (nuint)(uintptr)first + 16;

        Assert.IsTrue(GoReflect.ResolveNewAtPointee(name, typeof(@string)) as ж<@string> == m.of(message.Ꮡname), "a field's number remembers its struct (FieldPlaces.cs)");

        ж<@string>? found = GoReflect.ResolveNewAtCarried(first, name, typeof(@string)) as ж<@string>;
        Assert.IsTrue(found == m.of(message.Ꮡname));
        found!.ValueSlot = "cd";
        Assert.AreEqual((@string)"cd", m.Value.name);

        // Exact only: another type, the inside of a field, past the struct, another struct, no pointer.
        Assert.IsNull(GoReflect.ResolveNewAtCarried(first, name, typeof(long)));
        Assert.IsNull(GoReflect.ResolveNewAtCarried(first, name + 4, typeof(@string)));
        Assert.IsNull(GoReflect.ResolveNewAtCarried(first, name + 48, typeof(@string)));
        Assert.IsNull(GoReflect.ResolveNewAtCarried(first, (nuint)(uintptr)New() + 16, typeof(@string)));
        Assert.IsNull(GoReflect.ResolveNewAtCarried(null, name, typeof(@string)));
        GC.KeepAlive(m);
    }

    [TestMethod]
    public void ReadersAndPassingViewsUnderCollection()
    {
        ж<message> m = New();
        nuint token = (nuint)(uintptr)m;
        bool done = false;
        int failed = 0;

        Thread collector = new(() => { while (!Volatile.Read(ref done)) GC.Collect(0); });
        Thread[] readers = new Thread[6];

        for (int t = 0; t < readers.Length; t++)
        {
            readers[t] = new Thread(() =>
            {
                for (int i = 0; i < 3000; i++)
                {
                    Passing(m);

                    try
                    {
                        // A bare number: only the table can answer.
                        if (@unsafe.Pointer.To<@string>((uintptr)(token + 16)).Value != "ab")
                            Interlocked.Increment(ref failed);
                    }
                    catch (PanicException)
                    {
                        Interlocked.Increment(ref failed);
                    }
                }
            });
        }

        collector.Start();
        Array.ForEach(readers, static t => t.Start());
        Array.ForEach(readers, static t => t.Join());
        Volatile.Write(ref done, true);
        collector.Join();
        Assert.AreEqual(0, failed);
        GC.KeepAlive(m);
    }
}
