// Copyright 2012 The Gorilla Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.gorilla;

using http = net.http_package;
using net;

partial class mux_package {

public static ж<http.Request> SetURLVars(ж<http.Request> r, map<@string, @string> val) {
    return requestWithVars(r, val);
}

} // end mux_package
