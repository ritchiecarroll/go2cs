// HashCode.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;

namespace go.golib;

/// <summary>
/// Provides a helper class for generating hash codes.
/// </summary>
[EditorBrowsable(EditorBrowsableState.Never)] public class HashCode
{
    // Typed overloads for one to eight values, which a generated struct's GetHashCode binds ahead of the
    // params form: no object[] and no box per field. System.HashCode.Combine<T> hashes value?.GetHashCode(),
    // exactly what the params form computes from the boxed value.
    //
    // An INTERFACE-typed field is the key's interface part, and Go's hash follows its dynamic value: a struct key
    // whose `any` field holds a slice panics ("hash of unhashable type []int"). Such a field hashes through
    // GoEqualityComparer.InterfacePartHash, which unwraps the value's adapters (so it hashes as AreEqual compares) and
    // refuses an unhashable dynamic type. Whether any field is one is a JIT-time constant per instantiation, so a
    // struct with no interface field pays nothing. go2cs-gen nests these calls for a struct of more than eight fields,
    // so every field keeps its static type; the params form past eight is a hand-written caller's and hashes plainly.
    public static int Combine<T1>(T1 value1) =>
        Any<T1>() ? System.HashCode.Combine(Part(value1)) : System.HashCode.Combine(value1);

    public static int Combine<T1, T2>(T1 value1, T2 value2) =>
        Any<T1>() || Any<T2>() ? System.HashCode.Combine(Part(value1), Part(value2)) : System.HashCode.Combine(value1, value2);

    public static int Combine<T1, T2, T3>(T1 value1, T2 value2, T3 value3) =>
        Any<T1>() || Any<T2>() || Any<T3>() ? System.HashCode.Combine(Part(value1), Part(value2), Part(value3)) :
        System.HashCode.Combine(value1, value2, value3);

    public static int Combine<T1, T2, T3, T4>(T1 value1, T2 value2, T3 value3, T4 value4) =>
        Any<T1>() || Any<T2>() || Any<T3>() || Any<T4>() ? System.HashCode.Combine(Part(value1), Part(value2), Part(value3), Part(value4)) :
        System.HashCode.Combine(value1, value2, value3, value4);

    public static int Combine<T1, T2, T3, T4, T5>(T1 value1, T2 value2, T3 value3, T4 value4, T5 value5) =>
        Any<T1>() || Any<T2>() || Any<T3>() || Any<T4>() || Any<T5>() ?
            System.HashCode.Combine(Part(value1), Part(value2), Part(value3), Part(value4), Part(value5)) :
            System.HashCode.Combine(value1, value2, value3, value4, value5);

    public static int Combine<T1, T2, T3, T4, T5, T6>(T1 value1, T2 value2, T3 value3, T4 value4, T5 value5, T6 value6) =>
        Any<T1>() || Any<T2>() || Any<T3>() || Any<T4>() || Any<T5>() || Any<T6>() ?
            System.HashCode.Combine(Part(value1), Part(value2), Part(value3), Part(value4), Part(value5), Part(value6)) :
            System.HashCode.Combine(value1, value2, value3, value4, value5, value6);

    public static int Combine<T1, T2, T3, T4, T5, T6, T7>(T1 value1, T2 value2, T3 value3, T4 value4, T5 value5, T6 value6, T7 value7) =>
        Any<T1>() || Any<T2>() || Any<T3>() || Any<T4>() || Any<T5>() || Any<T6>() || Any<T7>() ?
            System.HashCode.Combine(Part(value1), Part(value2), Part(value3), Part(value4), Part(value5), Part(value6), Part(value7)) :
            System.HashCode.Combine(value1, value2, value3, value4, value5, value6, value7);

    public static int Combine<T1, T2, T3, T4, T5, T6, T7, T8>(T1 value1, T2 value2, T3 value3, T4 value4, T5 value5, T6 value6, T7 value7, T8 value8) =>
        Any<T1>() || Any<T2>() || Any<T3>() || Any<T4>() || Any<T5>() || Any<T6>() || Any<T7>() || Any<T8>() ?
            System.HashCode.Combine(Part(value1), Part(value2), Part(value3), Part(value4), Part(value5), Part(value6), Part(value7), Part(value8)) :
            System.HashCode.Combine(value1, value2, value3, value4, value5, value6, value7, value8);

    // Whether T's own hash is not Go's: an interface type (a Go interface, or `any`), or a float or a complex, whose NaN has
    // one hash in .NET (Of), or a defined string, bool or channel (DefinedEquality). A JIT-time constant for a value-type T.
    private static bool Any<T>() =>
        typeof(T).IsInterface || typeof(T) == typeof(object) || GoEqualityComparer.HoldsNaN<T>() || DefinedEquality.Applies<T>();

    // One field's hash: an interface part through Go's interface hash, a float's through Of, any other with its own.
    private static int Part<T>(T value) =>
        typeof(T).IsInterface || typeof(T) == typeof(object) ? GoEqualityComparer.InterfacePartHash(value) : Of(value);

    /// <summary>
    /// The hash of one value that is no interface: its own, but for a float or a complex that is a NaN. Go gives each NaN
    /// a random one (runtime.f64hash), since it equals no key: with .NET's one hash for all of them a map's NaN keys share
    /// a chain, and storing n takes time in n squared. A generated defined float hashes through here.
    /// </summary>
    public static int Of<T>(T value)
    {
        if (GoEqualityComparer.HoldsNaN<T>() && GoEqualityComparer.IsNaN(value))
            return GoEqualityComparer.NaNHash();

        if (DefinedEquality.Applies<T>())
            return DefinedEquality.Hash(value);

        return value is null ? 0 : EqualityComparer<T>.Default.GetHashCode(value);
    }

    /// <summary>
    /// Combines all values into a single hash code.
    /// </summary>
    /// <param name="objects">Source objects.</param>
    /// <returns>Combined hash code.</returns>
    /// <remarks>
    /// System hash code combine function combines up to 8 objects, this function works with
    /// any number by combing the first 8 then combining the remainder in groups of 8.
    /// </remarks>
    public static int Combine(params object[] objects)
    {
        switch (objects.Length)
        {
            case 0:
                return 0;
            case <= 8:
                // Use the built-in HashCode.Combine for 1-8 objects for optimal performance
                // With eight values or fewer this form binds only when every field is `any`: C# prefers the non-generic
                // params form over Combine<object>, and any other field type binds a typed overload above by a better
                // conversion. So each value is an interface part, and hashes as one (see the typed overloads).
                return objects.Length switch
                {
                    1 => System.HashCode.Combine(Part(objects[0])),
                    2 => System.HashCode.Combine(Part(objects[0]), Part(objects[1])),
                    3 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2])),
                    4 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2]), Part(objects[3])),
                    5 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2]), Part(objects[3]), Part(objects[4])),
                    6 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2]), Part(objects[3]), Part(objects[4]), Part(objects[5])),
                    7 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2]), Part(objects[3]), Part(objects[4]), Part(objects[5]), Part(objects[6])),
                    8 => System.HashCode.Combine(Part(objects[0]), Part(objects[1]), Part(objects[2]), Part(objects[3]), Part(objects[4]), Part(objects[5]), Part(objects[6]), Part(objects[7])),
                    _ => 0 // Won't reach here due to the condition
                };
        }

        // More than eight values: go2cs-gen never writes this (a struct of nine or more compared fields hashes through
        // nested typed calls, StructTypeTemplate.HashCode), so it is a hand-written caller's, whose field types this
        // form cannot see. Each value hashes as itself: a slice field is not an interface part, and refusing it here
        // would throw from the GetHashCode of a struct Go never hashes.
        System.HashCode hash = default;

        foreach (object value in objects)
            hash.Add(value);

        return hash.ToHashCode();
    }
}
