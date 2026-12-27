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

using time = time_package;

partial class zapcore_package {

partial struct MapObjectEncoder {
    public map<@string, any> Fields;
    internal map<@string, any> cur;
}

public static ж<MapObjectEncoder> NewMapObjectEncoder() {
    var m = new map<@string, any>();
    return Ꮡ(new MapObjectEncoder(
        Fields: m,
        cur: m
    ));
}

internal static partial error AddArray⁔(/*this*/ ref MapObjectEncoder m, @string key, ArrayMarshaler v) {
    var arr = Ꮡ(new sliceArrayEncoder(elems: new slice<any>(0)));
    var err = v.MarshalLogArray(new sliceArrayEncoderжArrayEncoder(arr));
    m.cur[key] = arr.elems;
    return err;
}

internal static partial error AddObject⁔(/*this*/ ref MapObjectEncoder m, @string k, ObjectMarshaler v) {
    var newMap = NewMapObjectEncoder();
    m.cur[k] = newMap.Fields;
    return v.MarshalLogObject(new MapObjectEncoderжObjectEncoder(newMap));
}

internal static void AddBinary⁔(/*this*/ ref MapObjectEncoder m, @string k, slice<byte> v) { m.cur[k] = v; }

internal static void AddByteString⁔(/*this*/ ref MapObjectEncoder m, @string k, slice<byte> v) { m.cur[k] = (@string)v; }

internal static void AddBool⁔(/*this*/ ref MapObjectEncoder m, @string k, bool v) { m.cur[k] = v; }

internal static void AddDuration⁔(/*this*/ MapObjectEncoder m, @string k, time.Duration v) { m.cur[k] = v; }

internal static void AddComplex128⁔(/*this*/ ref MapObjectEncoder m, @string k, complex128 v) { m.cur[k] = v; }

internal static void AddComplex64⁔(/*this*/ ref MapObjectEncoder m, @string k, complex64 v) { m.cur[k] = v; }

internal static void AddFloat64⁔(/*this*/ ref MapObjectEncoder m, @string k, float64 v) { m.cur[k] = v; }

internal static void AddFloat32⁔(/*this*/ ref MapObjectEncoder m, @string k, float32 v) { m.cur[k] = v; }

internal static void AddInt⁔(/*this*/ ref MapObjectEncoder m, @string k, nint v) { m.cur[k] = v; }

internal static void AddInt64⁔(/*this*/ ref MapObjectEncoder m, @string k, int64 v) { m.cur[k] = v; }

internal static void AddInt32⁔(/*this*/ ref MapObjectEncoder m, @string k, int32 v) { m.cur[k] = v; }

internal static void AddInt16⁔(/*this*/ ref MapObjectEncoder m, @string k, int16 v) { m.cur[k] = v; }

internal static void AddInt8⁔(/*this*/ ref MapObjectEncoder m, @string k, int8 v) { m.cur[k] = v; }

internal static void AddString⁔(/*this*/ ref MapObjectEncoder m, @string k, @string v) { m.cur[k] = v; }

internal static void AddTime⁔(/*this*/ MapObjectEncoder m, @string k, time.Time v) { m.cur[k] = v; }

internal static void AddUint⁔(/*this*/ ref MapObjectEncoder m, @string k, nuint v) { m.cur[k] = v; }

internal static void AddUint64⁔(/*this*/ ref MapObjectEncoder m, @string k, uint64 v) { m.cur[k] = v; }

internal static void AddUint32⁔(/*this*/ ref MapObjectEncoder m, @string k, uint32 v) { m.cur[k] = v; }

internal static void AddUint16⁔(/*this*/ ref MapObjectEncoder m, @string k, uint16 v) { m.cur[k] = v; }

internal static void AddUint8⁔(/*this*/ ref MapObjectEncoder m, @string k, uint8 v) { m.cur[k] = v; }

internal static void AddUintptr⁔(/*this*/ ref MapObjectEncoder m, @string k, uintptr v) { m.cur[k] = v; }

internal static error AddReflected⁔(/*this*/ ref MapObjectEncoder m, @string k, any v) {
    m.cur[k] = v;
    return default;
}

internal static void OpenNamespace⁔(/*this*/ ref MapObjectEncoder m, @string k) {
    var ns = new map<@string, any>();
    m.cur[k] = ns;
    m.cur = ns;
}

partial struct sliceArrayEncoder {
    internal slice<any> elems;
}

internal static partial error AppendArray⁔(/*this*/ ref sliceArrayEncoder s, ArrayMarshaler v) {
    var enc = Ꮡ(new sliceArrayEncoder());
    var err = v.MarshalLogArray(new sliceArrayEncoderжArrayEncoder(enc));
    s.elems = append(s.elems, (any)(enc.elems));
    return err;
}

internal static partial error AppendObject⁔(/*this*/ ref sliceArrayEncoder s, ObjectMarshaler v) {
    var m = NewMapObjectEncoder();
    var err = v.MarshalLogObject(new MapObjectEncoderжObjectEncoder(m));
    s.elems = append(s.elems, (any)(m.Fields));
    return err;
}

internal static error AppendReflected⁔(/*this*/ ref sliceArrayEncoder s, any v) {
    s.elems = append(s.elems, v);
    return default;
}

internal static void AppendBool⁔(/*this*/ ref sliceArrayEncoder s, bool v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendByteString⁔(/*this*/ ref sliceArrayEncoder s, slice<byte> v) { s.elems = append(s.elems, (any)((@string)v)); }
internal static void AppendComplex128⁔(/*this*/ ref sliceArrayEncoder s, complex128 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendComplex64⁔(/*this*/ ref sliceArrayEncoder s, complex64 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendDuration⁔(/*this*/ ref sliceArrayEncoder s, time.Duration v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendFloat64⁔(/*this*/ ref sliceArrayEncoder s, float64 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendFloat32⁔(/*this*/ ref sliceArrayEncoder s, float32 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendInt⁔(/*this*/ ref sliceArrayEncoder s, nint v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendInt64⁔(/*this*/ ref sliceArrayEncoder s, int64 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendInt32⁔(/*this*/ ref sliceArrayEncoder s, int32 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendInt16⁔(/*this*/ ref sliceArrayEncoder s, int16 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendInt8⁔(/*this*/ ref sliceArrayEncoder s, int8 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendString⁔(/*this*/ ref sliceArrayEncoder s, @string v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendTime⁔(/*this*/ ref sliceArrayEncoder s, time.Time v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUint⁔(/*this*/ ref sliceArrayEncoder s, nuint v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUint64⁔(/*this*/ ref sliceArrayEncoder s, uint64 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUint32⁔(/*this*/ ref sliceArrayEncoder s, uint32 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUint16⁔(/*this*/ ref sliceArrayEncoder s, uint16 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUint8⁔(/*this*/ ref sliceArrayEncoder s, uint8 v) { s.elems = append(s.elems, (any)(v)); }
internal static void AppendUintptr⁔(/*this*/ ref sliceArrayEncoder s, uintptr v) { s.elems = append(s.elems, (any)(v)); }

} // end zapcore_package
