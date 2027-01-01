// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class cmp_package {

internal static reflect.Value retrieveUnexportedField(reflect.Value v, reflect.StructField f, bool addr) {
    var ve = reflect.NewAt(f.Type, @unsafe.Add((@unsafe.Pointer)v.UnsafeAddr(), f.Offset)).Elem();
    if (!addr) {
        if (ve.Kind() == reflect.Interface && ve.IsNil()) {
            return reflect.Zero(f.Type);
        }
        return reflect.ValueOf(ve.Interface()).Convert(f.Type);
    }
    return ve;
}

} // end cmp_package
