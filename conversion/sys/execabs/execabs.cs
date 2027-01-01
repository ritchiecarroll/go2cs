// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

global using Cmd = go.os.exec_package.Cmd;
global using Error = go.os.exec_package.Error;
global using ExitError = go.os.exec_package.ExitError;

namespace go.golang.org.x.sys;

using context = context_package;
using fmt = fmt_package;
using exec = os.exec_package;
using filepath = path.filepath_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using os;
using path;
using ꓸꓸꓸstring = variadic<@string>;

partial class execabs_package {

public static error ErrNotFound = exec.ErrNotFound;

internal static error relError(@string @file, @string path) {
    return fmt.Errorf("%s resolves to executable in current directory (.%c%s)"u8, @file, (int32)(filepath.Separator), path);
}

public static (@string, error) LookPath(@string @file) {
    var (path, err) = exec.LookPath(@file);
    if (err != nil && !isGo119ErrDot(err)) {
        return ("", err);
    }
    if (filepath.Base(@file) == @file && !filepath.IsAbs(path)) {
        return ("", relError(@file, path));
    }
    return (path, default);
}

internal static void fixCmd(@string name, ж<exec.Cmd> Ꮡcmd) {
    ref var cmd = ref Ꮡcmd.DerefOrNull();

    if (filepath.Base(name) == name && !filepath.IsAbs(cmd.Path) && !isGo119ErrFieldSet(ref (Ꮡcmd).DerefOrNull())) {
        var lookPathErr = @unsafe.Pointer.To<error>((@unsafe.Pointer)reflect.ValueOf(Ꮡcmd.OrTypedNil()).Elem().FieldByName("lookPathErr").Addr().Pointer());
        if (lookPathErr.ValueSlot == nil) {
            lookPathErr.ValueSlot = relError(name, cmd.Path);
        }
        cmd.Path = "";
    }
}

public static ж<exec.Cmd> CommandContext(context.Context ctx, @string name, params ꓸꓸꓸstring argʗp) {
    var arg = argʗp;

    var cmd = exec.CommandContext(ctx, name, arg.ꓸꓸꓸ);
    fixCmd(name, cmd);
    return cmd;
}

public static ж<exec.Cmd> Command(@string name, params ꓸꓸꓸstring argʗp) {
    var arg = argʗp;

    var cmd = exec.Command(name, arg.ꓸꓸꓸ);
    fixCmd(name, cmd);
    return cmd;
}

} // end execabs_package
