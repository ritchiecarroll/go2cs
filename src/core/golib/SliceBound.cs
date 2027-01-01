// SliceBound.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using go.golib;

namespace go
{
    namespace golib
    {
        /// <summary>
        /// A bound of a Go slice expression in which some bound is a <c>uint</c>, a <c>uint64</c> or a <c>uintptr</c>:
        /// <c>s[:n]</c> with <c>n uint64</c> is <c>s.slice(0, n)</c>, and each bound converts to this by itself.
        /// </summary>
        /// <remarks>
        /// <para>
        /// Go checks a bound at its full value and names it in the panic as the value it is. A bound the methods over
        /// <c>nint</c> take has lost its sign: 1&lt;&lt;63 + 5 read <c>[:-9223372036854775803]</c> where Go says
        /// <c>[:9223372036854775813] with capacity 3</c>. Only a bound at or above 2^63 needs more than its <c>nint</c>,
        /// and it is out of range over every value, so <see cref="PastInt"/> is all that is kept beside it.
        /// </para>
        /// <para>
        /// The conversions are one for each C# type a bound is written as, so that every bound of a mixed expression has
        /// exactly one: a <c>byte</c> takes the <c>ushort</c> one, a <c>nuint</c> the <c>ulong</c> one.
        /// </para>
        /// </remarks>
        [EditorBrowsable(EditorBrowsableState.Never)]
        public readonly struct SliceBound
        {
            private SliceBound(nint value, bool pastInt)
            {
                Value = value;
                PastInt = pastInt;
            }

            /// <summary>The bound as Go's <c>int</c>, wrapped where <see cref="PastInt"/> is set.</summary>
            public nint Value { get; }

            /// <summary>Whether the bound is an unsigned value above the largest <c>int</c>.</summary>
            public bool PastInt { get; }

            /// <summary>
            /// The bound a value of an integer type parameter is: unsigned where its type argument is.
            /// </summary>
            public static SliceBound Of<T>(T value) where T : new()
            {
                ulong bits = builtin.ConvertToUInt64(value);

                // Only a value with the top bit set differs, and its sign is the type argument's.
                return new SliceBound(unchecked((nint)bits), (long)bits < 0 && builtin.ConvertToFloat64(value) > 0);
            }

            // The nint of an index above the largest int, from Index to the panic of the indexer it is given to.
            [ThreadStatic]
            private static nint t_indexPastInt;

            /// <summary>
            /// The index a value of an integer type parameter is, <c>s[i]</c> over <c>I ~int | ~uint64</c>. An unsigned value
            /// above the largest <c>int</c> is a negative <c>nint</c>, which every indexer refuses.
            /// <see cref="TakeIndexPastInt"/> tells the panic that it was unsigned.
            /// </summary>
            public static nint Index<T>(T value) where T : new()
            {
                SliceBound bound = Of(value);

                if (bound.Value < 0)
                    t_indexPastInt = bound.PastInt ? bound.Value : 0;

                return bound.Value;
            }

            /// <summary>Whether a negative index that is refused is the unsigned one <see cref="Index"/> handed out last.</summary>
            internal static bool TakeIndexPastInt(long index)
            {
                bool past = t_indexPastInt == index;

                t_indexPastInt = 0;

                return past;
            }

            public static implicit operator SliceBound(ulong value) => new(unchecked((nint)value), (long)value < 0);

            public static implicit operator SliceBound(uintptr value) => value.Value;

            public static implicit operator SliceBound(nint value) => new(value, false);

            public static implicit operator SliceBound(long value) => new((nint)value, false);

            public static implicit operator SliceBound(int value) => new(value, false);

            public static implicit operator SliceBound(uint value) => new((nint)value, false);

            public static implicit operator SliceBound(ushort value) => new(value, false);
        }
    }

    // The slice methods of slice.cs once more, for an expression with an unsigned bound. Each one only sorts out a bound no value
    // has; the checks and the slice are the nint method's. There is none over IEnumerable<T>: that one copies, so a type
    // that lacks its own method would share nothing with the slice taken of it.
    public static partial class SliceExtensions
    {
        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this in slice<T> source, SliceBound low)
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, source.Length, source.Capacity);

            return source.slice(low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this in slice<T> source, SliceBound low, SliceBound high)
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, source.Capacity);

            return source.slice(low.Value, high.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this in slice<T> source, SliceBound low, SliceBound high, SliceBound max)
        {
            if (low.PastInt | high.PastInt | max.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, max, source.Capacity);

            return source.slice(low.Value, high.Value, max.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this T[] source, SliceBound low)
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, source.Length, source.Length);

            return source.slice(low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this T[] source, SliceBound low, SliceBound high)
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, source.Length);

            return source.slice(low.Value, high.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this T[] source, SliceBound low, SliceBound high, SliceBound max)
        {
            if (low.PastInt | high.PastInt | max.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, max, source.Length);

            return source.slice(low.Value, high.Value, max.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this array<T> source, SliceBound low)
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, source.Length, source.Length);

            return source.slice(low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this array<T> source, SliceBound low, SliceBound high)
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, source.Length);

            return source.slice(low.Value, high.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this array<T> source, SliceBound low, SliceBound high, SliceBound max)
        {
            if (low.PastInt | high.PastInt | max.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, max, source.Length);

            return source.slice(low.Value, high.Value, max.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this ж<array<T>> pointer, SliceBound low)
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, ArrayLength(pointer), ArrayLength(pointer));

            return pointer.slice(low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this ж<array<T>> pointer, SliceBound low, SliceBound high)
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, ArrayLength(pointer));

            return pointer.slice(low.Value, high.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static slice<T> slice<T>(this ж<array<T>> pointer, SliceBound low, SliceBound high, SliceBound max)
        {
            if (low.PastInt | high.PastInt | max.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, max, ArrayLength(pointer));

            return pointer.slice(low.Value, high.Value, max.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static ReadOnlySpan<byte> slice(this ReadOnlySpan<byte> source, SliceBound low)
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, source.Length, source.Length);

            return source.slice(low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static ReadOnlySpan<byte> slice(this ReadOnlySpan<byte> source, SliceBound low, SliceBound high)
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.LengthSliceBoundsOutOfRangeU(low, high, source.Length);

            return source.slice(low.Value, high.Value);
        }

        // The length of the array a pointer points to, native or not; the dereference's panic for a nil pointer.
        private static nint ArrayLength<T>(ж<array<T>> pointer)
        {
            return tryNativeArrayView(pointer, out slice<T> view, out INativeWordArray<T>? words) ? words?.Length ?? view.Length : (~pointer).Length;
        }
    }

    // The three over a constrained slice type parameter (`S ~[]E`), which keep its type.
    public static partial class builtin
    {
        [EditorBrowsable(EditorBrowsableState.Never)]
        public static S subslice<S, T>(S s, SliceBound low) where S : ISlice<T>, ISliceWrap<S, T>
        {
            if (low.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, s.Length, s.Capacity);

            return subslice<S, T>(s, low.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static S subslice<S, T>(S s, SliceBound low, SliceBound high) where S : ISlice<T>, ISliceWrap<S, T>
        {
            if (low.PastInt | high.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, s.Capacity);

            return subslice<S, T>(s, low.Value, high.Value);
        }

        [EditorBrowsable(EditorBrowsableState.Never)]
        public static S subslice3<S, T>(S s, SliceBound low, SliceBound high, SliceBound max) where S : ISlice<T>, ISliceWrap<S, T>
        {
            if (low.PastInt | high.PastInt | max.PastInt)
                throw RuntimeErrorPanic.SliceBoundsOutOfRangeU(low, high, max, s.Capacity);

            return subslice3<S, T>(s, low.Value, high.Value, max.Value);
        }
    }
}
