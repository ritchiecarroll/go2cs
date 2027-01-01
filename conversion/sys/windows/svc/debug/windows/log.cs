// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using os = os_package;
using strconv = strconv_package;

partial class debug_package {

partial interface Log {
    error Close();
    error Info(uint32 eid, @string msg);
    error Warning(uint32 eid, @string msg);
    error Error(uint32 eid, @string msg);
}

partial struct ConsoleLog {
    public @string Name;
}

public static ж<ConsoleLog> New(@string source) {
    return Ꮡ(new ConsoleLog(Name: source));
}

internal static error Close⁔(/*this*/ ref ConsoleLog l) {
    return default;
}

internal static error report⁔(/*this*/ ref ConsoleLog l, @string kind, uint32 eid, @string msg) {
    var evalᴛ1 = strconv.Itoa((nint)eid);
    @string s = l.Name + "."u8 + kind + "("u8 + evalᴛ1 + "): "u8 + msg + "\n"u8;
    var (_, err) = os.Stdout.Write(slice<byte>(s));
    return err;
}

internal static error Info⁔(/*this*/ ref ConsoleLog l, uint32 eid, @string msg) {
    return l.report("info", eid, msg);
}

internal static error Warning⁔(/*this*/ ref ConsoleLog l, uint32 eid, @string msg) {
    return l.report("warn", eid, msg);
}

internal static error Error⁔(/*this*/ ref ConsoleLog l, uint32 eid, @string msg) {
    return l.report("error", eid, msg);
}

} // end debug_package
