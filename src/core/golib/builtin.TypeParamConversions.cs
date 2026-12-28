// builtin.TypeParamConversions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;
using go.golib;

namespace go;

// ---------------------------------------------------------------------------------------------
// TYPE-PARAMETER INTEGER CONVERSIONS — `ConvertToType<T>` / `ConvertToUInt64`, plus the
// named-numeric fallback behind them (`IGoNumericWrapper<T>`, implemented by go2cs-gen).
//
// WHY THIS EXISTS
//   Go lets a generic function convert through a constrained type parameter: `T(x)` where
//   `T ~int | ~uint64 | …`. C# cannot express that — a cast to or from an unconstrained type
//   parameter is CS0030 — so the converter emits a call here instead, and the conversion is
//   decided at run time from `typeof(T)`.
//
// WHY IT IS NOT SLOW (do not "simplify" this into a switch on a Type variable)
//   The `typeof(T) == typeof(int)` chain looks like a linear scan but is not: for a value-type T
//   the JIT specializes the method per instantiation, each comparison folds to a compile-time
//   constant, and everything but the one matching branch is dropped. What is left is the single
//   `unchecked` cast the Go source asked for. Rewriting the chain as a runtime `Type` switch or a
//   dictionary lookup would defeat that folding and turn a free conversion into a hash probe on a
//   path the numeric corpus hits constantly.
//
//   The `(T)(object)` round trip does box on paths the JIT cannot fold (a reference-typed or
//   unconstrained T), which is why the ladder is ordered with the common integer kinds first and
//   the named-numeric fallback sits at the end.
//
// NAMED NUMERIC TYPES (`type Celsius float64`, `type stringID uint64`)
//   A named numeric type is a generated struct wrapper over one BCL kind, so no rung of the ladder
//   matches it. The wrapper knows its own kind, and go2cs-gen implements IGoNumericWrapper<T> on it:
//   each member converts through this same ladder for that kind and wraps or unwraps the result
//   (go2cs-gen's NumericTypeTemplate). Reaching it through an interface is what keeps these
//   conversions free of reflection. They were reflective once, through Value and a one-argument
//   constructor, and that made every type parameter flowing in here carry a DynamicallyAccessedMembers
//   annotation the converter never writes: 37 of the 42 IL2091 warnings across 10 behavioral projects
//   at 4a56f17a3a, one per converted generic call site, and a trimmed program could lose the members
//   the reflection read. A defined complex type implements IGoComplexWrapper<T> instead: only a constant
//   reaches it, since Go converts no integer or float VALUE to a complex type.
//
// SEMANTICS
//   Signed kinds sign-extend and unsigned kinds zero-extend, matching Go integer conversion
//   exactly; every cast is `unchecked`, because Go conversion truncates and never panics. A FLOAT
//   source truncates toward zero, and out of range takes gc's answer for this process's
//   architecture: amd64's "integer indefinite", or arm64's saturation (the `double` overload says how).
//
// WHY IT LIVES IN ITS OWN FILE
//   It sat inside the `func<TRef…>` region in builtin.cs purely by accident of where it was
//   added — it has nothing to do with execution contexts.
// ---------------------------------------------------------------------------------------------
public static partial class builtin
{
    #region Type parameter integer conversions

    // Go type-parameter conversions: `T(x)` / `uint64(n)` where a constrained type parameter is
    // involved cannot be a C# cast (CS0030 - no conversion to/from a type parameter). Runtime-typed
    // dispatch; the typeof checks JIT-fold to a single branch per instantiation. Signed kinds
    // sign-extend, unsigned kinds zero-extend - exactly Go integer conversion semantics. A float kind
    // converts the integer as Go's float64(x) does, so the SOURCE's signedness decides it: the two
    // public overloads share one ladder and say which they were given.
    public static T ConvertToType<T>(ulong value) where T : new() => IntegerToType<T>(value, signed: false);

    public static T ConvertToType<T>(long value) where T : new() => IntegerToType<T>(unchecked((ulong)value), signed: true);

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static T IntegerToType<T>(ulong value, bool signed) where T : new()
    {
        if (typeof(T) == typeof(nint)) return (T)(object)unchecked((nint)value);
        if (typeof(T) == typeof(long)) return (T)(object)unchecked((long)value);
        if (typeof(T) == typeof(int)) return (T)(object)unchecked((int)value);
        if (typeof(T) == typeof(short)) return (T)(object)unchecked((short)value);
        if (typeof(T) == typeof(sbyte)) return (T)(object)unchecked((sbyte)value);
        if (typeof(T) == typeof(nuint)) return (T)(object)unchecked((nuint)value);
        if (typeof(T) == typeof(ulong)) return (T)(object)value;
        if (typeof(T) == typeof(uint)) return (T)(object)unchecked((uint)value);
        if (typeof(T) == typeof(ushort)) return (T)(object)unchecked((ushort)value);
        if (typeof(T) == typeof(byte)) return (T)(object)unchecked((byte)value);
        if (typeof(T) == typeof(uintptr)) return (T)(object)new uintptr(unchecked((nuint)value));
        if (typeof(T) == typeof(double)) return (T)(object)(signed ? (double)unchecked((long)value) : (double)value);
        if (typeof(T) == typeof(float)) return (T)(object)(signed ? (float)unchecked((long)value) : (float)value);

        if (IsComplexKind<T>())
            return ComplexToType<T>(signed ? (double)unchecked((long)value) : (double)value, signed ? (float)unchecked((long)value) : (float)value);

        IGoNumericWrapper<T> wrapper = NumericWrapper<T>("ConvertToType");
        return signed ? wrapper.FromInt64(unchecked((long)value)) : wrapper.FromUInt64(value);
    }

    /// <summary>
    /// Go's <c>T(f)</c> of a float into an integer-constrained type parameter, <c>T(value.(float64))</c> with
    /// <c>T ~int32</c>. An in-range value truncates toward zero, as Go's float-to-integer conversion does. A value out
    /// of range (or NaN) is implementation-defined in Go, and gc's answer differs by GOARCH, so the answer here is the
    /// one gc gives on the architecture this process runs on (both measured with go1.26.10, through a type parameter,
    /// over every integer kind):
    /// <list type="bullet">
    /// <item><b>amd64</b> (and any other architecture): the 64-bit kinds take CVTTSD2SQ, whose NaN or out-of-range
    /// result is the "integer indefinite" value, <c>long.MinValue</c>; int32 takes CVTTSD2SL, likewise
    /// <c>int.MinValue</c>; and the unsigned 64-bit kinds take gc's split at 2^63.</item>
    /// <item><b>arm64</b>: FCVTZS and FCVTZU saturate, and NaN reads 0. int64 and int32 clamp to their range, and the
    /// unsigned 64-bit kinds clamp to [0, MaxUint64].</item>
    /// </list>
    /// On both, the 8- and 16-bit kinds keep the low bits of the int32 result and uint32 the low bits of the int64 one,
    /// because gc converts them through those widths. A C# cast cannot stand in for the amd64 answers, and the arm64 ones
    /// are written out rather than left to the runtime's cast. A float32 argument widens to double exactly, so it
    /// converts the same.
    /// </summary>
    public static T ConvertToType<T>(double value) where T : new()
    {
        if (typeof(T) == typeof(nint)) return (T)(object)(nint)FloatToInt64(value, s_floatConversionSaturates);
        if (typeof(T) == typeof(long)) return (T)(object)FloatToInt64(value, s_floatConversionSaturates);
        if (typeof(T) == typeof(int)) return (T)(object)FloatToInt32(value, s_floatConversionSaturates);
        if (typeof(T) == typeof(short)) return (T)(object)unchecked((short)FloatToInt32(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(sbyte)) return (T)(object)unchecked((sbyte)FloatToInt32(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(nuint)) return (T)(object)(nuint)FloatToUInt64(value, s_floatConversionSaturates);
        if (typeof(T) == typeof(ulong)) return (T)(object)FloatToUInt64(value, s_floatConversionSaturates);
        if (typeof(T) == typeof(uint)) return (T)(object)unchecked((uint)FloatToInt64(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(ushort)) return (T)(object)unchecked((ushort)FloatToInt32(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(byte)) return (T)(object)unchecked((byte)FloatToInt32(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(uintptr)) return (T)(object)new uintptr((nuint)FloatToUInt64(value, s_floatConversionSaturates));
        if (typeof(T) == typeof(double)) return (T)(object)value;
        if (typeof(T) == typeof(float)) return (T)(object)(float)value;

        if (IsComplexKind<T>()) return ComplexToType<T>(value, (float)value);

        return NumericWrapper<T>("ConvertToType").FromFloat64(value);
    }

    /// <summary>
    /// Go's constant materialized as a type parameter whose type set holds only complex types (<c>v == 2i</c> with
    /// <c>T ~complex64 | ~complex128</c>): <c>complex128</c> takes <paramref name="value"/>, <c>complex64</c> each part
    /// rounded to float32, and a defined complex type the one its kind takes. A real constant goes through the integer
    /// and float overloads, which build the same types with a zero imaginary part.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static T ConvertToType<T>(complex128 value) where T : new() => ComplexToType<T>(value, (complex64)value);

    /// <summary>
    /// The two-value form for a complex constant whose complex64 value, each exact part rounded once, differs from the
    /// rounding of its complex128 value, as <see cref="ConvertToType{T}(double, float)"/> is for a real one.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static T ConvertToType<T>(complex128 value, complex64 complex64Value) where T : new() => ComplexToType<T>(value, complex64Value);

    /// <summary>
    /// Go's constant materialized as a type parameter whose type set holds a float32 kind, emitted only where the
    /// constant's float32 value (the exact constant rounded once) differs from the float32 rounding of its double
    /// (<paramref name="value"/>): 1 + 2^-24 + 2^-60 is the float32 tie 1 + 2^-24 as a double, which rounds to 1, where
    /// Go gives 1 + 2^-23. A float32-kind <typeparamref name="T"/> takes <paramref name="float32Value"/>; any other kind
    /// converts <paramref name="value"/> as <see cref="ConvertToType{T}(double)"/> does.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static T ConvertToType<T>(double value, float float32Value) where T : new() =>
        IsFloat32Kind<T>() ? Float32ToType<T>(float32Value) :
        IsComplexKind<T>() ? ComplexToType<T>(value, float32Value) : ConvertToType<T>(value);

    /// <summary>
    /// The two-value form for an INTEGER constant (a type set mixing an integer kind with float32): a float32-kind
    /// <typeparamref name="T"/> takes <paramref name="float32Value"/>, and an integer kind the exact
    /// <paramref name="value"/>, as <see cref="ConvertToType{T}(long)"/> converts it, never through a double.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static T ConvertToType<T>(long value, float float32Value) where T : new() =>
        IsFloat32Kind<T>() ? Float32ToType<T>(float32Value) :
        IsComplexKind<T>() ? ComplexToType<T>((double)value, float32Value) : ConvertToType<T>(value);

    /// <summary>The unsigned twin of <see cref="ConvertToType{T}(long, float)"/>, as <see cref="ConvertToType{T}(ulong)"/>.</summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static T ConvertToType<T>(ulong value, float float32Value) where T : new() =>
        IsFloat32Kind<T>() ? Float32ToType<T>(float32Value) :
        IsComplexKind<T>() ? ComplexToType<T>((double)value, float32Value) : ConvertToType<T>(value);

    private static bool IsFloat32Kind<T>() => typeof(T) == typeof(float) || Float32KindOf<T>.Value;

    private static T Float32ToType<T>(float value) where T : new() =>
        typeof(T) == typeof(float) ? (T)(object)value : NumericWrapper<T>("ConvertToType").FromFloat64(value);

    private static bool IsComplexKind<T>() =>
        typeof(T) == typeof(complex128) || typeof(T) == typeof(complex64) || ComplexWrapperOf<T>.Instance is not null;

    // A complex value as T, given at both precisions: complex128 takes one and complex64 the other, so neither is
    // rounded twice, and a defined complex type picks by its kind through its go2cs-gen wrapper (IGoComplexWrapper).
    private static T ComplexToType<T>(complex128 value, complex64 complex64Value) where T : new()
    {
        if (typeof(T) == typeof(complex128)) return (T)(object)value;
        if (typeof(T) == typeof(complex64)) return (T)(object)complex64Value;

        IGoComplexWrapper<T> wrapper = ComplexWrapperOf<T>.Instance ??
            throw new PanicException($"go2cs: ConvertToType: no complex wrapper surface on {typeof(T)}");

        return wrapper.FromComplex(value, complex64Value);
    }

    /// <summary>
    /// Go's <c>complex128(v)</c> of a type-parameter value whose type set holds only COMPLEX members
    /// (<c>T ~complex64 | ~complex128</c>). A <c>complex64</c> widens exactly, so <c>complex64(v)</c> and a conversion to
    /// another complex type parameter go through it too. A defined complex type is a struct whose one field is the value.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static complex128 ConvertToComplex128<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(complex128)) return (complex128)(object)value!;
        if (typeof(T) == typeof(complex64)) return (complex64)(object)value!;

        if (ComplexWrapperOf<T>.Instance is null)
            throw new PanicException($"go2cs: ConvertToComplex128: no complex wrapper surface on {typeof(T)}");

        return Unsafe.SizeOf<T>() == Unsafe.SizeOf<complex64>() ? Unsafe.As<T, complex64>(ref value) : Unsafe.As<T, complex128>(ref value);
    }

    private static class ComplexWrapperOf<T>
    {
        internal static readonly IGoComplexWrapper<T>? Instance = default(T) as IGoComplexWrapper<T>;
    }

    // Whether T is a type defined over float32 (go2cs-gen's numeric wrapper), told by what its conversion keeps: a
    // float32 keeps 0.5 and drops the low bits of 1 + 2^-30, a float64 keeps both, and an integer drops 0.5.
    private static class Float32KindOf<T>
    {
        internal static readonly bool Value = Detect();

        private static bool Detect()
        {
            if (NumericWrapperOf<T>.Instance is not { } wrapper)
                return false;

            const double half = 0.5;
            const double fine = 1.0 + 1.0 / (1L << 30);

            return wrapper.ToFloat64(wrapper.FromFloat64(half)) == half && wrapper.ToFloat64(wrapper.FromFloat64(fine)) != fine;
        }
    }

    // Whether this process takes gc's arm64 answers. A static readonly flag folds to a constant in optimized code.
    private static readonly bool s_floatConversionSaturates = RuntimeInformation.ProcessArchitecture == Architecture.Arm64;

    // The three conversions every kind is built from. Each range test is written so that NaN fails it.
    //   amd64, CVTTSD2SQ: NaN and every value outside [-2^63, 2^63) read long.MinValue.
    //   arm64, FCVTZS: clamp to [long.MinValue, long.MaxValue], NaN 0.
    internal static long FloatToInt64(double value, bool arm64)
    {
        if (value >= -9223372036854775808.0 && value < 9223372036854775808.0)
            return (long)value;

        if (!arm64)
            return long.MinValue;

        return double.IsNaN(value) ? 0 : value > 0 ? long.MaxValue : long.MinValue;
    }

    //   amd64, CVTTSD2SL: the int32 twin. Anything above -2^31 - 1 truncates to at least int.MinValue, so the lower bound
    //   is open. arm64, FCVTZS to a W register: clamp, NaN 0.
    internal static int FloatToInt32(double value, bool arm64)
    {
        if (value > -2147483649.0 && value < 2147483648.0)
            return (int)value;

        if (!arm64)
            return int.MinValue;

        return double.IsNaN(value) ? 0 : value > 0 ? int.MaxValue : int.MinValue;
    }

    //   amd64: below 2^63, the signed conversion reinterpreted; otherwise the signed conversion of value - 2^63 with the
    //   top bit set. NaN takes the second arm and reads 2^63, as gc's does.
    //   arm64, FCVTZU: clamp to [0, MaxUint64], NaN 0. Anything above -1 truncates to at least 0.
    internal static ulong FloatToUInt64(double value, bool arm64)
    {
        if (!arm64)
        {
            return value < 9223372036854775808.0
                ? unchecked((ulong)FloatToInt64(value, arm64: false))
                : unchecked((ulong)FloatToInt64(value - 9223372036854775808.0, arm64: false)) | 0x8000000000000000UL;
        }

        if (value > -1.0 && value < 18446744073709551616.0)
            return (ulong)value;

        return value > 0 ? ulong.MaxValue : 0;
    }

    // The same conversions keyed by a runtime type, for tests of either architecture's table on any host. Each arm boxes
    // its own kind: without the (object) casts the chain's natural type is double, and every arm would box a double.
    internal static object FloatToKind(double value, Type kind, bool arm64) =>
        kind == typeof(nint) ? (object)(nint)FloatToInt64(value, arm64) :
        kind == typeof(long) ? (object)FloatToInt64(value, arm64) :
        kind == typeof(int) ? (object)FloatToInt32(value, arm64) :
        kind == typeof(short) ? (object)unchecked((short)FloatToInt32(value, arm64)) :
        kind == typeof(sbyte) ? (object)unchecked((sbyte)FloatToInt32(value, arm64)) :
        kind == typeof(nuint) ? (object)(nuint)FloatToUInt64(value, arm64) :
        kind == typeof(ulong) ? (object)FloatToUInt64(value, arm64) :
        kind == typeof(uint) ? (object)unchecked((uint)FloatToInt64(value, arm64)) :
        kind == typeof(ushort) ? (object)unchecked((ushort)FloatToInt32(value, arm64)) :
        kind == typeof(byte) ? (object)unchecked((byte)FloatToInt32(value, arm64)) :
        kind == typeof(uintptr) ? (object)new uintptr((nuint)FloatToUInt64(value, arm64)) :
        kind == typeof(double) ? (object)value :
        kind == typeof(float) ? (object)(float)value :
        throw new PanicException($"go2cs: ConvertToType: no float conversion to a wrapper over {kind}");

    /// <summary>
    /// Go's conversion of a float to an integer type, <c>int64(f)</c>, written <c>trunc&lt;int64&gt;(f)</c>: the fraction
    /// is discarded. Out of range and for NaN it is the value gc gives on this architecture, as
    /// <see cref="ConvertToType{T}(double)"/> describes, where a C# cast saturates.
    /// </summary>
    /// <remarks>
    /// The processor's own conversion instruction is the one gc uses, so this is no slower than the cast, which adds the
    /// saturation. A float32 argument widens to double exactly and converts the same.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T trunc<T>(double value) where T : unmanaged
    {
        if (typeof(T) == typeof(nint)) return Unsafe.BitCast<nint, T>((nint)double.ConvertToIntegerNative<long>(value));
        if (typeof(T) == typeof(long)) return Unsafe.BitCast<long, T>(double.ConvertToIntegerNative<long>(value));
        if (typeof(T) == typeof(int)) return Unsafe.BitCast<int, T>(double.ConvertToIntegerNative<int>(value));
        if (typeof(T) == typeof(short)) return Unsafe.BitCast<short, T>(unchecked((short)double.ConvertToIntegerNative<int>(value)));
        if (typeof(T) == typeof(sbyte)) return Unsafe.BitCast<sbyte, T>(unchecked((sbyte)double.ConvertToIntegerNative<int>(value)));
        if (typeof(T) == typeof(nuint)) return Unsafe.BitCast<nuint, T>((nuint)TruncUInt64(value));
        if (typeof(T) == typeof(ulong)) return Unsafe.BitCast<ulong, T>(TruncUInt64(value));
        if (typeof(T) == typeof(uint)) return Unsafe.BitCast<uint, T>(unchecked((uint)double.ConvertToIntegerNative<long>(value)));
        if (typeof(T) == typeof(ushort)) return Unsafe.BitCast<ushort, T>(unchecked((ushort)double.ConvertToIntegerNative<int>(value)));
        if (typeof(T) == typeof(byte)) return Unsafe.BitCast<byte, T>(unchecked((byte)double.ConvertToIntegerNative<int>(value)));
        if (typeof(T) == typeof(uintptr)) return Unsafe.BitCast<uintptr, T>(new uintptr((nuint)TruncUInt64(value)));

        throw new PanicException($"go2cs: trunc: {typeof(T)} is not an integer type");
    }

    // FloatToUInt64 on this architecture: gc's split at 2^63, or arm64's FCVTZU.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static ulong TruncUInt64(double value)
    {
        if (s_floatConversionSaturates)
            return double.ConvertToIntegerNative<ulong>(value);

        return value < 9223372036854775808.0
            ? unchecked((ulong)double.ConvertToIntegerNative<long>(value))
            : unchecked((ulong)double.ConvertToIntegerNative<long>(value - 9223372036854775808.0)) | 0x8000000000000000UL;
    }

    public static ulong ConvertToUInt64<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(nint)) return unchecked((ulong)(nint)(object)value!);
        if (typeof(T) == typeof(long)) return unchecked((ulong)(long)(object)value!);
        if (typeof(T) == typeof(int)) return unchecked((ulong)(int)(object)value!);
        if (typeof(T) == typeof(short)) return unchecked((ulong)(short)(object)value!);
        if (typeof(T) == typeof(sbyte)) return unchecked((ulong)(sbyte)(object)value!);
        if (typeof(T) == typeof(nuint)) return (nuint)(object)value!;
        if (typeof(T) == typeof(ulong)) return (ulong)(object)value!;
        if (typeof(T) == typeof(uint)) return (uint)(object)value!;
        if (typeof(T) == typeof(ushort)) return (ushort)(object)value!;
        if (typeof(T) == typeof(byte)) return (byte)(object)value!;
        if (typeof(T) == typeof(uintptr)) return ((uintptr)(object)value!).Value;
        if (typeof(T) == typeof(double)) return FloatToUInt64((double)(object)value!, s_floatConversionSaturates);
        if (typeof(T) == typeof(float)) return FloatToUInt64((float)(object)value!, s_floatConversionSaturates);

        return NumericWrapper<T>("ConvertToUInt64").ToUInt64(value);
    }

    /// <summary>
    /// Go's <c>float64(v)</c> of a type-parameter value whose type set holds a FLOAT member, such as math/big's
    /// <c>func csv[T int | float64](…)</c>. A float is the identity or a widening, and an integer is C#'s numeric
    /// conversion, which rounds to nearest as Go's <c>float64(int)</c> does. The ladder folds per instantiation,
    /// as <see cref="ConvertToUInt64{T}"/>'s does.
    /// </summary>
    public static double ConvertToFloat64<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(double)) return (double)(object)value!;
        if (typeof(T) == typeof(float)) return (float)(object)value!;
        if (typeof(T) == typeof(nint)) return (nint)(object)value!;
        if (typeof(T) == typeof(long)) return (long)(object)value!;
        if (typeof(T) == typeof(int)) return (int)(object)value!;
        if (typeof(T) == typeof(short)) return (short)(object)value!;
        if (typeof(T) == typeof(sbyte)) return (sbyte)(object)value!;
        if (typeof(T) == typeof(nuint)) return (nuint)(object)value!;
        if (typeof(T) == typeof(ulong)) return (ulong)(object)value!;
        if (typeof(T) == typeof(uint)) return (uint)(object)value!;
        if (typeof(T) == typeof(ushort)) return (ushort)(object)value!;
        if (typeof(T) == typeof(byte)) return (byte)(object)value!;
        if (typeof(T) == typeof(uintptr)) return ((uintptr)(object)value!).Value;

        return NumericWrapper<T>("ConvertToFloat64").ToFloat64(value);
    }

    /// <summary>
    /// Go's <c>float32(v)</c> of a type-parameter value whose type set holds a FLOAT member. An integer converts to
    /// float32 DIRECTLY, never through float64, so it rounds once as Go's does; a float64 rounds once to float32.
    /// </summary>
    public static float ConvertToFloat32<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(float)) return (float)(object)value!;
        if (typeof(T) == typeof(double)) return (float)(double)(object)value!;
        if (typeof(T) == typeof(nint)) return (nint)(object)value!;
        if (typeof(T) == typeof(long)) return (long)(object)value!;
        if (typeof(T) == typeof(int)) return (int)(object)value!;
        if (typeof(T) == typeof(short)) return (short)(object)value!;
        if (typeof(T) == typeof(sbyte)) return (sbyte)(object)value!;
        if (typeof(T) == typeof(nuint)) return (nuint)(object)value!;
        if (typeof(T) == typeof(ulong)) return (ulong)(object)value!;
        if (typeof(T) == typeof(uint)) return (uint)(object)value!;
        if (typeof(T) == typeof(ushort)) return (ushort)(object)value!;
        if (typeof(T) == typeof(byte)) return (byte)(object)value!;
        if (typeof(T) == typeof(uintptr)) return ((uintptr)(object)value!).Value;

        return NumericWrapper<T>("ConvertToFloat32").ToFloat32(value);
    }

    /// <summary>
    /// Go's <c>U(v)</c> between two numeric type parameters, and <c>int(v)</c> to a basic numeric type, where the
    /// SOURCE's set admits a float (<c>func f[T Integer | Float](v T) int { return int(v) }</c>). Which conversion Go
    /// applies depends on the source's kind, so the source is read by its kind: a float through
    /// <see cref="ConvertToFloat64{T}"/> and <see cref="ConvertToType{T}(double)"/> (truncation toward zero, gc's answer
    /// out of range), a signed integer through its 64-bit value and a sign-extending conversion, and an unsigned one
    /// through its 64-bit value, so an integer keeps every bit a route through float64 would lose. A defined numeric
    /// type's kind is read from its go2cs-gen wrapper, once per type.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static TTo ConvertNumeric<TTo, TFrom>(TFrom value) where TTo : new() where TFrom : new() =>
        NumericKindOf<TFrom>.Kind switch
        {
            NumericKindFloat => ConvertToType<TTo>(ConvertToFloat64(value)),
            NumericKindSigned => ConvertToType<TTo>(unchecked((long)ConvertToUInt64(value))),
            _ => ConvertToType<TTo>(ConvertToUInt64(value))
        };

    private const int NumericKindSigned = 1;
    private const int NumericKindUnsigned = 2;
    private const int NumericKindFloat = 3;

    // The kind of a numeric type argument: the built-in kinds by type, and a defined one by what its wrapper's own
    // conversions do, which need no new member on IGoNumericWrapper. A float kind keeps a half (0.5 round-trips); an
    // integer kind truncates it to zero. A signed kind reads -1 back as negative; an unsigned one wraps it.
    private static class NumericKindOf<T> where T : new()
    {
        internal static readonly int Kind = Classify();

        private static int Classify()
        {
            if (typeof(T) == typeof(double) || typeof(T) == typeof(float))
                return NumericKindFloat;

            if (typeof(T) == typeof(nint) || typeof(T) == typeof(long) || typeof(T) == typeof(int) || typeof(T) == typeof(short) || typeof(T) == typeof(sbyte))
                return NumericKindSigned;

            if (typeof(T) == typeof(nuint) || typeof(T) == typeof(ulong) || typeof(T) == typeof(uint) || typeof(T) == typeof(ushort) || typeof(T) == typeof(byte) || typeof(T) == typeof(uintptr))
                return NumericKindUnsigned;

            IGoNumericWrapper<T> wrapper = NumericWrapper<T>("ConvertNumeric");

            if (wrapper.ToFloat64(wrapper.FromFloat64(0.5)) == 0.5)
                return NumericKindFloat;

            return wrapper.ToFloat64(wrapper.FromInt64(-1)) < 0 ? NumericKindSigned : NumericKindUnsigned;
        }
    }

    // The named-numeric fallback: a go2cs-gen wrapper implements IGoNumericWrapper<T> (go2cs-gen's NumericTypeTemplate).
    // Every member takes its operand as an argument and ignores its receiver, so one boxed default(T) per type serves
    // every call, and a conversion allocates nothing. A type that is not such a wrapper (and a reference type, whose
    // default is null) is refused by name, as the reflective probe refused it before.
    private static IGoNumericWrapper<T> NumericWrapper<T>(string caller) =>
        NumericWrapperOf<T>.Instance ?? throw new PanicException($"go2cs: {caller}: no numeric wrapper surface on {typeof(T)}");

    private static class NumericWrapperOf<T>
    {
        internal static readonly IGoNumericWrapper<T>? Instance = default(T) as IGoNumericWrapper<T>;
    }

    /// <summary>
    /// Go's <c>T(s)</c> of a string into a <c>~string</c> type parameter, and an untyped string constant used as <c>T</c>
    /// (<c>t == "on"</c>, <c>return "k"</c>, <c>a + "!"</c>). <c>@string</c> itself converts as itself; a defined string
    /// type converts through the wrapper go2cs-gen generates for it (<see cref="IGoStringWrapper{TSelf}"/>), with no
    /// reflection. Any other type argument is refused by name: Go's checker admits only a string-underlying type here.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static T StringToType<T>(@string value) where T : new()
    {
        if (typeof(T) == typeof(@string)) return (T)(object)value;

        return StringWrapper<T>("StringToType").FromString(value);
    }

    /// <summary>
    /// Go's <c>T(s)</c> of a string into a type parameter of the string-or-bytes union, <c>T string | []byte</c> with
    /// or without <c>~</c> (charmbracelet/x/ansi's <c>FirstGraphemeCluster</c>: <c>return T(cluster)</c>). A
    /// <c>@string</c> argument converts as itself; <c>slice&lt;byte&gt;</c> takes a copy of the bytes, as Go's
    /// <c>[]byte(s)</c> does; a defined string type converts through its go2cs-gen wrapper, as
    /// <see cref="StringToType{T}(@string)"/> converts it; a defined <c>[]byte</c> type converts through its go2cs-gen
    /// wrapper's <see cref="IGoByteSliceWrapper{TSelf}"/>, over a copy of the bytes.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static T ByteSeqToType<T>(@string value) where T : new()
    {
        if (typeof(T) == typeof(@string)) return (T)(object)value;

        if (typeof(T) == typeof(slice<byte>)) return (T)(object)(slice<byte>)value;

        if (ByteSliceWrapperOf<T>.Instance is { } bytes) return bytes.FromBytes((slice<byte>)value);

        return StringWrapper<T>("ByteSeqToType").FromString(value);
    }

    /// <summary>
    /// Go's <c>T(b)</c> of a byte slice into a type parameter of the string-or-bytes union (see
    /// <see cref="ByteSeqToType{T}(@string)"/>). A <c>slice&lt;byte&gt;</c> argument converts as itself, sharing its
    /// backing array as Go's identity conversion does; <c>@string</c> takes a copy of the bytes, as Go's
    /// <c>string(b)</c> does; a defined string type converts through its go2cs-gen wrapper, and a defined <c>[]byte</c>
    /// type wraps the same backing array, as Go's conversion between two byte-slice types does.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public static T ByteSeqToType<T>(slice<byte> value) where T : new()
    {
        if (typeof(T) == typeof(slice<byte>)) return (T)(object)value;

        if (typeof(T) == typeof(@string)) return (T)(object)(@string)value;

        if (ByteSliceWrapperOf<T>.Instance is { } bytes) return bytes.FromBytes(value);

        return StringWrapper<T>("ByteSeqToType").FromString((@string)value);
    }

    /// <summary>
    /// A bool as a <c>~bool</c> type parameter: Go's <c>T(b)</c>, and a bool constant, comparison or logical operation used
    /// as <c>T</c> (<c>t == true</c>, <c>return !t</c>). A defined bool type converts through the wrapper go2cs-gen generates
    /// for it (<see cref="IGoBoolWrapper{TSelf}"/>), with no reflection.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static T BoolToType<T>(bool value) where T : new()
    {
        if (typeof(T) == typeof(bool)) return (T)(object)value;

        return BoolWrapper<T>("BoolToType").FromBool(value);
    }

    /// <summary>
    /// A <c>~bool</c> type parameter's value as a bool: Go's <c>bool(t)</c>, and <c>t</c> as a condition or an operand of
    /// <c>!</c>, <c>&amp;&amp;</c> and <c>||</c>.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static bool TypeToBool<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(bool)) return (bool)(object)value!;

        return BoolWrapper<T>("TypeToBool").ToBool(value);
    }

    /// <summary>
    /// Go's <c>[]rune(t)</c> of a <c>~string | ~[]rune</c> type parameter: a string's runes, decoded, or the slice itself,
    /// which shares its elements and stays nil.
    /// </summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static slice<rune> ConvertToRunes<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(@string)) return slice<rune>((@string)(object)value!);
        if (typeof(T) == typeof(slice<rune>)) return (slice<rune>)(object)value!;

        return value switch
        {
            ISlice<rune> runes => new slice<rune>(runes),
            IByteSeq<byte> text => slice<rune>(new @string(text)),
            _ => throw new NotSupportedException($"ConvertToRunes: {typeof(T)} is neither a string nor a slice of runes")
        };
    }

    /// <summary>Go's <c>string(t)</c> of the same type parameter: the string itself, or the UTF-8 encoding of the runes.</summary>
    [System.ComponentModel.EditorBrowsable(System.ComponentModel.EditorBrowsableState.Never)]
    public static @string RunesToString<T>(T value) where T : new()
    {
        if (typeof(T) == typeof(@string)) return (@string)(object)value!;
        if (typeof(T) == typeof(slice<rune>)) return new @string((slice<rune>)(object)value!);

        return value is IByteSeq<byte> text and not ISlice<rune> ? new @string(text) : new @string(ConvertToRunes(value));
    }

    private static IGoBoolWrapper<T> BoolWrapper<T>(string caller) =>
        BoolWrapperOf<T>.Instance ?? throw new NotSupportedException($"{caller}: no bool wrapper surface on {typeof(T)}");

    private static class BoolWrapperOf<T>
    {
        internal static readonly IGoBoolWrapper<T>? Instance = default(T) as IGoBoolWrapper<T>;
    }

    // The named-string counterpart of NumericWrapper, the same one boxed default(T) per type.
    private static IGoStringWrapper<T> StringWrapper<T>(string caller) =>
        StringWrapperOf<T>.Instance ?? throw new PanicException($"go2cs: {caller}: no string wrapper surface on {typeof(T)}");

    private static class StringWrapperOf<T>
    {
        internal static readonly IGoStringWrapper<T>? Instance = default(T) as IGoStringWrapper<T>;
    }

    // A defined []byte's wrapper, read the same way; null for every other type argument.
    private static class ByteSliceWrapperOf<T>
    {
        internal static readonly IGoByteSliceWrapper<T>? Instance = default(T) as IGoByteSliceWrapper<T>;
    }

    #endregion
}
