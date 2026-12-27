// Copyright (c) 2016 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org;

using fmt = fmt_package;
using time = time_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;

partial class zap_package {

public static Field Array(@string key, zapcore.ArrayMarshaler val) {
    return new Field(Key: key, Type: zapcore.ArrayMarshalerType, Interface: val);
}

public static Field Bools(@string key, slice<bool> bs) {
    return Array(key, (bools)bs);
}

public static Field ByteStrings(@string key, slice<slice<byte>> bss) {
    return Array(key, (byteStringsArray)bss);
}

public static Field Complex128s(@string key, slice<complex128> nums) {
    return Array(key, (complex128s)nums);
}

public static Field Complex64s(@string key, slice<complex64> nums) {
    return Array(key, (complex64s)nums);
}

public static Field Durations(@string key, slice<time.Duration> ds) {
    return Array(key, (durations)ds);
}

public static Field Float64s(@string key, slice<float64> nums) {
    return Array(key, (float64s)nums);
}

public static Field Float32s(@string key, slice<float32> nums) {
    return Array(key, (float32s)nums);
}

public static Field Ints(@string key, slice<nint> nums) {
    return Array(key, (ints)nums);
}

public static Field Int64s(@string key, slice<int64> nums) {
    return Array(key, (int64s)nums);
}

public static Field Int32s(@string key, slice<int32> nums) {
    return Array(key, (int32s)nums);
}

public static Field Int16s(@string key, slice<int16> nums) {
    return Array(key, (int16s)nums);
}

public static Field Int8s(@string key, slice<int8> nums) {
    return Array(key, (int8s)nums);
}

public static Field Objects<T, TΔObjectMarshaler>(@string key, slice<T> values)
    where TΔObjectMarshaler : struct, zapcoreꓸObjectMarshalerΔshape<T>
{
    return Array(key, (objects<T>)values);
}

partial struct objects<T> /*[]T*/;

internal static error MarshalLogArray⁔<T>(/*this*/ objects<T> os, zapcore.ArrayEncoder arr) {
    foreach (var (_, vᴛ1) in range<T>(os)) {
        var o = vᴛ1.ΔCopy();

        var err = arr.AppendObject(((any)(o).OrTypedNilOf())?._<zapcore.ObjectMarshaler>()); if (err != nil) {
            return err;
        }
    }
    return default;
}

partial interface ObjectMarshalerPtr<T> :
    zapcore.ObjectMarshaler
{
    //  Type constraints: *T
    // Derived operators: none
}

public static Field ObjectValues<T, PΔObjectMarshalerPtr>(@string key, slice<T> values)
    /* where P : ObjectMarshalerPtr[T] (erased: P renders as ж<T>) */
    where PΔObjectMarshalerPtr : struct, ObjectMarshalerPtrΔshape<ж<T>, T>
{
    return Array(key, (objectValues<T>)values);
}

partial struct objectValues<T> /*[]T*/
    /* where P : ObjectMarshalerPtr[T] (erased: P renders as ж<T>) */;

internal static error MarshalLogArray⁔<T>(/*this*/ objectValues<T> os, zapcore.ArrayEncoder arr)
    /* where P : ObjectMarshalerPtr[T] (erased: P renders as ж<T>) */
{
    foreach (var i in range(len(os))) {
        ж<T> p = Ꮡ(os, i);
        var err = arr.AppendObject(((any)(p).OrTypedNilOf())?._<zapcore.ObjectMarshaler>()); if (err != nil) {
            return err;
        }
    }
    return default;
}

public static Field Strings(@string key, slice<@string> ss) {
    return Array(key, (stringArray)ss);
}

public static Field Stringers<T, TΔStringer>(@string key, slice<T> values)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    return Array(key, (stringers<T, TΔStringer>)values);
}

partial struct stringers<T, TΔStringer> /*[]T*/
    where TΔStringer : struct, fmtꓸStringerΔshape<T>;

internal static error MarshalLogArray⁔<T, TΔStringer>(/*this*/ stringers<T, TΔStringer> os, zapcore.ArrayEncoder arr)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    foreach (var (_, o) in range<T>(os)) {
        arr.AppendString(TΔStringer.String(o));
    }
    return default;
}

public static Field Times(@string key, slice<time.Time> ts) {
    return Array(key, (times)ts);
}

public static Field Uints(@string key, slice<nuint> nums) {
    return Array(key, (uints)nums);
}

public static Field Uint64s(@string key, slice<uint64> nums) {
    return Array(key, (uint64s)nums);
}

public static Field Uint32s(@string key, slice<uint32> nums) {
    return Array(key, (uint32s)nums);
}

public static Field Uint16s(@string key, slice<uint16> nums) {
    return Array(key, (uint16s)nums);
}

public static Field Uint8s(@string key, slice<uint8> nums) {
    return Array(key, (uint8s)nums);
}

public static Field Uintptrs(@string key, slice<uintptr> us) {
    return Array(key, (uintptrs)us);
}

public static Field Errors(@string key, slice<error> errs) {
    return Array(key, (errArray)errs);
}

partial struct bools /*[]bool*/;

internal static error MarshalLogArray⁔(/*this*/ bools bs, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(bs))) {
        arr.AppendBool(bs[i]);
    }
    return default;
}

partial struct byteStringsArray /*[]slice<byte>*/;

internal static error MarshalLogArray⁔(/*this*/ byteStringsArray bss, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(bss))) {
        arr.AppendByteString(bss[i]);
    }
    return default;
}

partial struct complex128s /*[]complex128*/;

internal static error MarshalLogArray⁔(/*this*/ complex128s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendComplex128(nums[i]);
    }
    return default;
}

partial struct complex64s /*[]complex64*/;

internal static error MarshalLogArray⁔(/*this*/ complex64s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendComplex64(nums[i]);
    }
    return default;
}

partial struct durations /*[]global::go.time_package.Duration*/;

internal static error MarshalLogArray⁔(/*this*/ durations ds, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(ds))) {
        arr.AppendDuration(ds[i]);
    }
    return default;
}

partial struct float64s /*[]float64*/;

internal static error MarshalLogArray⁔(/*this*/ float64s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendFloat64(nums[i]);
    }
    return default;
}

partial struct float32s /*[]float32*/;

internal static error MarshalLogArray⁔(/*this*/ float32s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendFloat32(nums[i]);
    }
    return default;
}

partial struct ints /*[]nint*/;

internal static error MarshalLogArray⁔(/*this*/ ints nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendInt(nums[i]);
    }
    return default;
}

partial struct int64s /*[]int64*/;

internal static error MarshalLogArray⁔(/*this*/ int64s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendInt64(nums[i]);
    }
    return default;
}

partial struct int32s /*[]int32*/;

internal static error MarshalLogArray⁔(/*this*/ int32s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendInt32(nums[i]);
    }
    return default;
}

partial struct int16s /*[]int16*/;

internal static error MarshalLogArray⁔(/*this*/ int16s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendInt16(nums[i]);
    }
    return default;
}

partial struct int8s /*[]int8*/;

internal static error MarshalLogArray⁔(/*this*/ int8s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendInt8(nums[i]);
    }
    return default;
}

partial struct stringArray /*[]@string*/;

internal static error MarshalLogArray⁔(/*this*/ stringArray ss, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(ss))) {
        arr.AppendString(ss[i]);
    }
    return default;
}

partial struct times /*[]global::go.time_package.Time*/;

internal static error MarshalLogArray⁔(/*this*/ times ts, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(ts))) {
        arr.AppendTime(ts[i]);
    }
    return default;
}

partial struct uints /*[]nuint*/;

internal static error MarshalLogArray⁔(/*this*/ uints nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUint(nums[i]);
    }
    return default;
}

partial struct uint64s /*[]uint64*/;

internal static error MarshalLogArray⁔(/*this*/ uint64s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUint64(nums[i]);
    }
    return default;
}

partial struct uint32s /*[]uint32*/;

internal static error MarshalLogArray⁔(/*this*/ uint32s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUint32(nums[i]);
    }
    return default;
}

partial struct uint16s /*[]uint16*/;

internal static error MarshalLogArray⁔(/*this*/ uint16s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUint16(nums[i]);
    }
    return default;
}

partial struct uint8s /*[]uint8*/;

internal static error MarshalLogArray⁔(/*this*/ uint8s nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUint8(nums[i]);
    }
    return default;
}

partial struct uintptrs /*[]uintptr*/;

internal static error MarshalLogArray⁔(/*this*/ uintptrs nums, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(nums))) {
        arr.AppendUintptr(nums[i]);
    }
    return default;
}

} // end zap_package
