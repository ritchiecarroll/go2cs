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

namespace go.go.uber.org.zap;

using bytes = bytes_package;
using fmt = fmt_package;
using math = math_package;
using reflect = reflect_package;
using time = time_package;

partial class zapcore_package {

partial struct FieldType /*num:uint8*/;

public static FieldType UnknownType => /* iota */ 0;
public static FieldType ArrayMarshalerType => 1;
public static FieldType ObjectMarshalerType => 2;
public static FieldType BinaryType => 3;
public static FieldType BoolType => 4;
public static FieldType ByteStringType => 5;
public static FieldType Complex128Type => 6;
public static FieldType Complex64Type => 7;
public static FieldType DurationType => 8;
public static FieldType Float64Type => 9;
public static FieldType Float32Type => 10;
public static FieldType Int64Type => 11;
public static FieldType Int32Type => 12;
public static FieldType Int16Type => 13;
public static FieldType Int8Type => 14;
public static FieldType StringType => 15;
public static FieldType TimeType => 16;
public static FieldType TimeFullType => 17;
public static FieldType Uint64Type => 18;
public static FieldType Uint32Type => 19;
public static FieldType Uint16Type => 20;
public static FieldType Uint8Type => 21;
public static FieldType UintptrType => 22;
public static FieldType ReflectType => 23;
public static FieldType NamespaceType => 24;
public static FieldType StringerType => 25;
public static FieldType ErrorType => 26;
public static FieldType SkipType => 27;
public static FieldType InlineMarshalerType => 28;

partial struct Field {
    public @string Key;
    public FieldType Type;
    public int64 Integer;
    public @string String;
    public any Interface;
}

internal static void AddTo⁔(/*this*/ Field f, ObjectEncoder enc) {
    error err = default;

    switch (f.Type) {
    case var ᴛ when ᴛ == ArrayMarshalerType: {
        err = enc.AddArray(f.Key, f.Interface._<ArrayMarshaler>());
        break;
    }
    case var ᴛ when ᴛ == ObjectMarshalerType: {
        err = enc.AddObject(f.Key, f.Interface._<ObjectMarshaler>());
        break;
    }
    case var ᴛ when ᴛ == InlineMarshalerType: {
        err = f.Interface._<ObjectMarshaler>().MarshalLogObject(enc);
        break;
    }
    case var ᴛ when ᴛ == BinaryType: {
        enc.AddBinary(f.Key, f.Interface._<slice<byte>>());
        break;
    }
    case var ᴛ when ᴛ == BoolType: {
        enc.AddBool(f.Key, f.Integer == 1);
        break;
    }
    case var ᴛ when ᴛ == ByteStringType: {
        enc.AddByteString(f.Key, f.Interface._<slice<byte>>());
        break;
    }
    case var ᴛ when ᴛ == Complex128Type: {
        enc.AddComplex128(f.Key, f.Interface._<complex128>());
        break;
    }
    case var ᴛ when ᴛ == Complex64Type: {
        enc.AddComplex64(f.Key, f.Interface._<complex64>());
        break;
    }
    case var ᴛ when ᴛ == DurationType: {
        enc.AddDuration(f.Key, (time.Duration)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Float64Type: {
        enc.AddFloat64(f.Key, math.Float64frombits((uint64)f.Integer));
        break;
    }
    case var ᴛ when ᴛ == Float32Type: {
        enc.AddFloat32(f.Key, math.Float32frombits((uint32)f.Integer));
        break;
    }
    case var ᴛ when ᴛ == Int64Type: {
        enc.AddInt64(f.Key, f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Int32Type: {
        enc.AddInt32(f.Key, (int32)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Int16Type: {
        enc.AddInt16(f.Key, (int16)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Int8Type: {
        enc.AddInt8(f.Key, (int8)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == StringType: {
        enc.AddString(f.Key, f.String);
        break;
    }
    case var ᴛ when ᴛ == TimeType: {
        if (f.Interface != nil) {
            enc.AddTime(f.Key, time.Unix(0, f.Integer).In(f.Interface._<ж<time.Location>>()));
        } else {
            enc.AddTime(f.Key, time.Unix(0, f.Integer));
        }
        break;
    }
    case var ᴛ when ᴛ == TimeFullType: {
        enc.AddTime(f.Key, f.Interface._<time.Time>());
        break;
    }
    case var ᴛ when ᴛ == Uint64Type: {
        enc.AddUint64(f.Key, (uint64)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Uint32Type: {
        enc.AddUint32(f.Key, (uint32)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Uint16Type: {
        enc.AddUint16(f.Key, (uint16)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == Uint8Type: {
        enc.AddUint8(f.Key, (uint8)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == UintptrType: {
        enc.AddUintptr(f.Key, (uintptr)f.Integer);
        break;
    }
    case var ᴛ when ᴛ == ReflectType: {
        err = enc.AddReflected(f.Key, f.Interface);
        break;
    }
    case var ᴛ when ᴛ == NamespaceType: {
        enc.OpenNamespace(f.Key);
        break;
    }
    case var ᴛ when ᴛ == StringerType: {
        err = encodeStringer(f.Key, f.Interface, enc);
        break;
    }
    case var ᴛ when ᴛ == ErrorType: {
        err = encodeError(f.Key, f.Interface._<error>(), enc);
        break;
    }
    case var ᴛ when ᴛ == SkipType: {
        break;
        break;
    }
    default: {
        throw panic(fmt.Sprintf("unknown field type: %v"u8, f));
        break;
    }}

    if (err != nil) {
        enc.AddString(fmt.Sprintf("%sError"u8, f.Key), err.Error());
    }
}

internal static bool ΔEquals⁔(/*this*/ Field f, Field other) {
    if (f.Type != other.Type) {
        return false;
    }
    if (f.Key != other.Key) {
        return false;
    }

    switch (f.Type) {
    case var ᴛ when ᴛ == BinaryType || ᴛ == ByteStringType: {
        return bytes.Equal(f.Interface._<slice<byte>>(), other.Interface._<slice<byte>>());
    }
    case var ᴛ when ᴛ == ArrayMarshalerType || ᴛ == ObjectMarshalerType || ᴛ == ErrorType || ᴛ == ReflectType: {
        return reflect.DeepEqual(f.Interface, other.Interface);
    }
    default: {
        return f == other;
    }}

}

internal static void addFields(ObjectEncoder enc, slice<Field> fields) {
    foreach (var i in range(len(fields))) {
        fields[i].AddTo(enc);
    }
}

internal static error /*retErr*/ encodeStringer(@string key, any stringer, ObjectEncoder enc) { error retErr = default; GoFrame ᒐ = default; try {
    defer([GoFunc("encodeStringer.func1")] () => {
        var err = recover(); if (err != nil) {
            ref var v = ref heap<reflect.Value>(reflect.ValueOf(stringer), out var Ꮡv); if (v.Kind() == reflect.Ptr && v.IsNil()) {
                enc.AddString(key, "<nil>");
                return;
            }

            retErr = fmt.Errorf("PANIC=%v"u8, err);
        }
    }, ref ᒐ);

    enc.AddString(key, stringer._<fmt.Stringer>().String());
    retErr = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return retErr; }

} // end zapcore_package
