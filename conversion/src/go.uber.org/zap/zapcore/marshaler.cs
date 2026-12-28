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

partial class zapcore_package {

partial interface ObjectMarshaler {
    error MarshalLogObject(ObjectEncoder _);
}

public delegate error ObjectMarshalerFunc(ObjectEncoder _);

internal static partial error MarshalLogObject⁔(/*this*/ ObjectMarshalerFunc f, ObjectEncoder enc) {
    return f(enc);
}

partial interface ArrayMarshaler {
    error MarshalLogArray(ArrayEncoder _);
}

public delegate error ArrayMarshalerFunc(ArrayEncoder _);

internal static partial error MarshalLogArray⁔(/*this*/ ArrayMarshalerFunc f, ArrayEncoder enc) {
    return f(enc);
}

} // end zapcore_package
