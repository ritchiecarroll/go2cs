// Copyright (c) 2017-2023 Uber Technologies, Inc.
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

partial class multierr_package {

internal static slice<error> Unwrap⁔(/*this*/ ж<multiError> Ꮡmerr) {
    return Ꮡmerr.Errors();
}

partial interface multipleErrors {
    slice<error> Unwrap();
}

internal static partial slice<error> extractErrors(error err) {
    if (err == nil) {
        return default;
    }

    var (eg, ok) = err._<multipleErrors>(ᐧ);
    if (!ok) {
        return [err];
    }

    return appendꓸꓸꓸ((slice<error>)(default), eg.Unwrap());
}

} // end multierr_package
