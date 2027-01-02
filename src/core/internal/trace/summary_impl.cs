// summary_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Hand-owned (no summary_impl.go exists, so a reconvert never regenerates this file).

[module: go.GoManualConversion]

namespace go.@internal;

partial class traceᴛSummarizer {

// The M:N twin of (*Summarizer).Event (M:N scheduler, opt-in: GoTwins=true; inert otherwise). go2cs-gen wrote it for
// 1.26.12.3 and code compiled against that package names it; it writes none now, because Event's loop over a stack's
// frames is a foreach, which cannot park. It calls Event and returns a finished task, and the mark keeps go2cs-gen from
// awaiting it.
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[global::go.golib.GoParkForwarder]
public static global::go.golib.GoTask Eventꞏtwin(this global::go.ж<global::go.@internal.trace_package.Summarizer> Ꮡs, global::go.ж<global::go.@internal.trace_package.Event> ev) {
    Ꮡs.Event(ev);
    return default;
}

} // end traceᴛSummarizer
