// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using bufio = bufio_package;
using bytes = bytes_package;
using errors = errors_package;
using flag = flag_package;
using fmt = fmt_package;
using format = global::go.go.format_package;
using parser = global::go.go.parser_package;
using token = global::go.go.token_package;
using io = io_package;
using log = log_package;
using os = os_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using sort = sort_package;
using strings = strings_package;
using template = text.template_package;
using ast = global::go.go.ast_package;
using fs = global::go.io.fs_package;
using global::go.go;
using path;
using text;

partial class main_package {

internal static ж<@string> filename = flag.String("output", "", "output file name (standard output if omitted)");
internal static ж<bool> printTraceFlag = flag.Bool("trace", false, "generate print statement after every syscall");
internal static ж<bool> systemDLL = flag.Bool("systemdll", true, "whether all DLLs should be loaded from the Windows system directory");

internal static @string trim(@string s) {
    return strings.Trim(s, " \t");
}

internal static @string packageName;

internal static @string packagename() {
    return packageName;
}

internal static @string windowsdot() {
    if (packageName == "windows"u8) {
        return "";
    }
    return "windows.";
}

internal static @string syscalldot() {
    if (packageName == "syscall"u8) {
        return "";
    }
    return "syscall.";
}

partial struct Param {
    public @string Name;
    public @string Type;
    internal ж<Fn> fn;
    internal nint tmpVarIdx;
}

internal static @string tmpVar(this ref Param p) {
    if (p.tmpVarIdx < 0) {
        p.tmpVarIdx = p.fn.curTmpVarIdx;
        p.fn.curTmpVarIdx++;
    }
    return fmt.Sprintf("_p%d"u8, p.tmpVarIdx);
}

public static @string BoolTmpVarCode(this ref Param p) {
    @string code = """
var %[1]s uint32
	if %[2]s {
		%[1]s = 1
	}
"""u8.Raw();
    return fmt.Sprintf(code, p.tmpVar(), p.Name);
}

public static @string BoolPointerTmpVarCode(this ref Param p) {
    @string code = """
var %[1]s uint32
	if *%[2]s {
		%[1]s = 1
	}
"""u8.Raw();
    return fmt.Sprintf(code, p.tmpVar(), p.Name);
}

public static @string SliceTmpVarCode(this ref Param p) {
    @string code = """
var %s *%s
	if len(%s) > 0 {
		%s = &%s[0]
	}
"""u8.Raw();
    @string tmp = p.tmpVar();
    return fmt.Sprintf(code, tmp, p.Type[2..], p.Name, tmp, p.Name);
}

public static @string StringTmpVarCode(this ref Param p) {
    @string errvar = p.fn.Rets.ErrorVarName();
    if (errvar == ""u8) {
        errvar = "_";
    }
    @string tmp = p.tmpVar();
    @string code = """
var %s %s
	%s, %s = %s(%s)
"""u8.Raw();
    @string s = fmt.Sprintf(code, tmp, p.fn.StrconvType(), tmp, errvar, p.fn.StrconvFunc(), p.Name);
    if (errvar == "-"u8) {
        return s;
    }
    @string morecode = """

	if %s != nil {
		return
	}
"""u8.Raw();
    return s + fmt.Sprintf(morecode, errvar);
}

public static @string TmpVarCode(this ref Param p) {
    switch (ᐧ) {
    case {} when p.Type == "bool"u8: {
        return p.BoolTmpVarCode();
    }
    case {} when p.Type == "*bool"u8: {
        return p.BoolPointerTmpVarCode();
    }
    case {} when strings.HasPrefix(p.Type, "[]"): {
        return p.SliceTmpVarCode();
    }
    default: {
        return "";
    }}

}

public static @string TmpVarReadbackCode(this ref Param p) {
    switch (ᐧ) {
    case {} when p.Type == "*bool"u8: {
        var evalᴛ1 = p.tmpVar();
        return fmt.Sprintf("*%s = %s != 0"u8, p.Name, evalᴛ1);
    }
    default: {
        return "";
    }}

}

public static @string TmpVarHelperCode(this ref Param p) {
    if (p.Type != "string"u8) {
        return "";
    }
    return p.StringTmpVarCode();
}

public static slice<@string> SyscallArgList(this ref Param p) {
    @string t = p.HelperType();
    @string s = default;
    switch (ᐧ) {
    case {} when t == "*bool"u8: {
        s = fmt.Sprintf("unsafe.Pointer(&%s)"u8, p.tmpVar());
        break;
    }
    case {} when t[0] is (byte)'*': {
        s = fmt.Sprintf("unsafe.Pointer(%s)"u8, p.Name);
        break;
    }
    case {} when t == "bool"u8: {
        s = p.tmpVar();
        break;
    }
    case {} when strings.HasPrefix(t, "[]"): {
        return slice<@string>([
            fmt.Sprintf("uintptr(unsafe.Pointer(%s))"u8, p.tmpVar()),
            fmt.Sprintf("uintptr(len(%s))"u8, p.Name)
        ]);
    }
    default: {
        s = p.Name;
        break;
    }}

    return slice<@string>([fmt.Sprintf("uintptr(%s)"u8, s)]);
}

public static bool IsError(this ref Param p) {
    return p.Name == "err"u8 && p.Type == "error"u8;
}

public static @string HelperType(this ref Param p) {
    if (p.Type == "string"u8) {
        return p.fn.StrconvType();
    }
    return p.Type;
}

internal static @string join(slice<ж<Param>> ps, Func<ж<Param>, @string> fn, @string sep) {
    var aᴷ = new stackAppend<@string>();

    if (len(ps) == 0) {
        return "";
    }
    var a = new slice<@string>(0);
    foreach (var (_, p) in range(ps)) {
        a = append(aᴷ, a, fn(p));
    }
    return strings.Join(a, sep);
}

partial struct Rets {
    public @string Name;
    public @string Type;
    public bool ReturnsError;
    public @string FailCond;
    internal bool fnMaybeAbsent;
}

public static @string ErrorVarName(this ref Rets r) {
    if (r.ReturnsError) {
        return "err";
    }
    if (r.Type == "error"u8) {
        return r.Name;
    }
    return "";
}

public static slice<ж<Param>> ToParams(this ref Rets r) {
    var ps = new slice<ж<Param>>(0);
    if (len(r.Name) > 0) {
        ps = append(ps, Ꮡ(new Param(Name: r.Name, Type: r.Type)));
    }
    if (r.ReturnsError) {
        ps = append(ps, Ꮡ(new Param(Name: "err", Type: "error")));
    }
    return ps;
}

public static @string List(this ref Rets r) {
    @string s = join(r.ToParams(), [GoFunc("(*Rets).List.func1")] (ж<Param> p) => p.Name + " "u8 + p.Type, ", ");
    if (len(s) > 0) {
        s = "("u8 + s + ")"u8;
    } else if (r.fnMaybeAbsent) {
        s = "(err error)";
    }
    return s;
}

public static @string PrintList(this ref Rets r) {
    return join(r.ToParams(), [GoFunc("(*Rets).PrintList.func1")] (ж<Param> p) => fmt.Sprintf(@"""%s="", %s, "u8, p.Name, p.Name), @""", "", ");
}

public static @string SetReturnValuesCode(this ref Rets r) {
    if (r.Name == ""u8 && !r.ReturnsError) {
        return "";
    }
    @string retvar = "r0";
    if (r.Name == ""u8) {
        retvar = "r1";
    }
    @string errvar = "_";
    if (r.ReturnsError) {
        errvar = "e1";
    }
    return fmt.Sprintf("%s, _, %s := "u8, retvar, errvar);
}

internal static @string useLongHandleErrorCode(this ref Rets r, @string retvar) {
    @string code = """
if %s {
		err = errnoErr(e1)
	}
"""u8.Raw();
    @string cond = retvar + " == 0"u8;
    if (r.FailCond != ""u8) {
        cond = strings.Replace(r.FailCond, "failretval", retvar, 1);
    }
    return fmt.Sprintf(code, cond);
}

public static @string SetErrorCode(this ref Rets r) {
    @string code = """
if uint32(r0) != 0 {
		%s = %sErrno(uint32(r0))
	}
"""u8.Raw();
    @string ntstatus = """
if uint32(r0) != 0 {
		ntstatus = %sNTStatus(uint32(r0))
	}
"""u8.Raw();
    if (r.Name == ""u8 && !r.ReturnsError) {
        return "";
    }
    if (r.Name == ""u8 && r.FailCond == ""u8) {
        return r.useLongHandleErrorCode("uint32(r1)");
    }
    if (r.Name == ""u8) {
        return r.useLongHandleErrorCode("r1");
    }
    if (r.Type == "error"u8 && r.Name == "ntstatus"u8) {
        return fmt.Sprintf(ntstatus, windowsdot());
    }
    if (r.Type == "error"u8) {
        var evalᴛ1 = syscalldot();
        return fmt.Sprintf(code, r.Name, evalᴛ1);
    }
    @string s = "";
    switch (ᐧ) {
    case {} when r.Type[0] is (byte)'*': {
        s = fmt.Sprintf("%s = (%s)(unsafe.Pointer(r0))"u8, r.Name, r.Type);
        break;
    }
    case {} when r.Type == "bool"u8: {
        s = fmt.Sprintf("%s = uint32(r0) != 0"u8, r.Name);
        break;
    }
    default: {
        s = fmt.Sprintf("%s = %s(r0)"u8, r.Name, r.Type);
        break;
    }}

    if (!r.ReturnsError) {
        return s;
    }
    return s + "\n\t"u8 + r.useLongHandleErrorCode(r.Name);
}

partial struct Fn {
    public @string Name;
    public slice<ж<Param>> Params;
    public ж<Rets> Rets;
    public bool PrintTrace;
    internal @string dllname;
    internal @string dllfuncname;
    internal @string src;
    internal nint curTmpVarIdx;
}

internal static (slice<ж<Param>>, error) extractParams(@string s, ж<Fn> f) {
    s = trim(s);
    if (s == ""u8) {
        return (default, default);
    }
    var a = strings.Split(s, ",");
    var ps = new slice<ж<Param>>(len(a));
    foreach (var i in range(len(ps))) {
        @string s2 = trim(a[i]);
        var b = strings.Split(s2, " ");
        if (len(b) != 2) {
            b = strings.Split(s2, "\t");
            if (len(b) != 2) {
                return (default, errors.New("Could not extract function parameter from \""u8 + s2 + "\""u8));
            }
        }
        ps[i] = Ꮡ(new Param(
            Name: trim(b[0]),
            Type: trim(b[1]),
            fn: f,
            tmpVarIdx: -1
        ));
    }
    return (ps, default);
}

internal static (@string prefix, @string body, @string suffix, bool found) extractSection(@string s, rune start, rune end) {
    @string prefix = default;
    @string body = default;

    s = trim(s);
    if (strings.HasPrefix(s, (@string)start)) {
        body = s[1..];
    } else {
        var aΔ1 = strings.SplitN(s, (@string)start, 2);
        if (len(aΔ1) != 2) {
            return ("", "", s, false);
        }
        prefix = aΔ1[0];
        body = aΔ1[1];
    }
    var a = strings.SplitN(body, (@string)end, 2);
    if (len(a) != 2) {
        return ("", "", "", false);
    }
    return (prefix, a[0], a[1], true);
}

internal static (ж<Fn>, error) newFn(@string s) {
    s = trim(s);
    var f = Ꮡ(new Fn(
        Rets: Ꮡ(new Rets()),
        src: s,
        PrintTrace: printTraceFlag.Value
    ));
    (var prefix, var body, s, var found) = extractSection(s, '(', ')');
    if (!found || prefix == ""u8) {
        return (default, errors.New("Could not extract function name and parameters from \""u8 + f.src + "\""u8));
    }
    f.Name = prefix;
    error err = default;
    (f.Params, err) = extractParams(body, f);
    if (err != nil) {
        return (default, err);
    }
    (_, body, s, found) = extractSection(s, '(', ')');
    if (found) {
        var (r, errΔ1) = extractParams(body, f);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        switch (len(r)) {
        case 0: {
            break;
        }
        case 1: {
            if (r[0].IsError()) {
                f.Rets.ReturnsError = true;
            } else {
                f.Rets.Name = r[0].Name;
                f.Rets.Type = r[0].Type;
            }
            break;
        }
        case 2: {
            if (!r[1].IsError()) {
                return (default, errors.New("Only last windows error is allowed as second return value in \""u8 + f.src + "\""u8));
            }
            f.Rets.ReturnsError = true;
            f.Rets.Name = r[0].Name;
            f.Rets.Type = r[0].Type;
            break;
        }
        default: {
            return (default, errors.New("Too many return values in \""u8 + f.src + "\""u8));
        }}

    }
    (_, body, s, found) = extractSection(s, '[', ']');
    if (found) {
        f.Rets.FailCond = body;
    }
    s = trim(s);
    if (s == ""u8) {
        return (f, default);
    }
    if (!strings.HasPrefix(s, "=")) {
        return (default, errors.New("Could not extract dll name from \""u8 + f.src + "\""u8));
    }
    s = trim(s[1..]);
    nint i = strings.LastIndex(s, "."); if (i >= 0) {
        f.dllname = s.slice(0, i);
        f.dllfuncname = s.slice(i + 1);
    } else {
        f.dllfuncname = s;
    }
    if (f.dllfuncname == ""u8) {
        return (default, fmt.Errorf("function name is not specified in %q"u8, s));
    }
    @string n = f.dllfuncname; if (strings.HasSuffix(n, "?")) {
        f.dllfuncname = n.slice(0, len(n) - 1);
        f.Rets.fnMaybeAbsent = true;
    }
    return (f, default);
}

public static @string DLLName(this ref Fn f) {
    if (f.dllname == ""u8) {
        return "kernel32";
    }
    return f.dllname;
}

public static @string DLLVar(this ref Fn f) {
    @string id = strings.Map([GoFunc("(*Fn).DLLVar.func1")] (rune r) => {
        switch (r) {
        case '.' or '-': {
            return (rune)'_';
        }
        default: {
            return r;
        }}

    }, f.DLLName());
    if (!token.IsIdentifier(id)) {
        throw panic(fmt.Errorf("could not create Go identifier for DLLName %q"u8, f.DLLName()));
    }
    return id;
}

public static @string DLLFuncName(this ref Fn f) {
    if (f.dllfuncname == ""u8) {
        return f.Name;
    }
    return f.dllfuncname;
}

public static @string ParamList(this ref Fn f) {
    return join(f.Params, [GoFunc("(*Fn).ParamList.func1")] (ж<Param> p) => p.Name + " "u8 + p.Type, ", ");
}

public static @string HelperParamList(this ref Fn f) {
    return join(f.Params, [GoFunc("(*Fn).HelperParamList.func1")] (ж<Param> p) => {
        var evalᴛ1 = p.HelperType();
        return p.Name + " "u8 + evalᴛ1;
    }, ", ");
}

public static @string ParamPrintList(this ref Fn f) {
    return join(f.Params, [GoFunc("(*Fn).ParamPrintList.func1")] (ж<Param> p) => fmt.Sprintf(@"""%s="", %s, "u8, p.Name, p.Name), @""", "", ");
}

public static @string SyscallN(this ref Fn f) {
    return syscalldot() + "SyscallN"u8;
}

public static @string SyscallParamList(this ref Fn f) {
    var a = new slice<@string>(0);
    foreach (var (_, p) in range(f.Params)) {
        a = appendꓸꓸꓸ(a, p.SyscallArgList());
    }

    if (len(a) > 42) {
        throw panic("too many arguments to system call");
    }

    return strings.Join(a, ", ");
}

public static @string HelperCallParamList(this ref Fn f) {
    var aᴷ = new stackAppend<@string>();

    var a = new slice<@string>(0, len(f.Params));
    foreach (var (_, p) in range(f.Params)) {
        @string s = p.Name;
        if (p.Type == "string"u8) {
            s = p.tmpVar();
        }
        a = append(aᴷ, a, s);
    }
    return strings.Join(a, ", ");
}

public static @string MaybeAbsent(this ref Fn p) {
    if (!p.Rets.fnMaybeAbsent) {
        return "";
    }
    @string code = """
%[1]s = proc%[2]s.Find()
	if %[1]s != nil {
		return
	}
"""u8.Raw();
    @string errorVar = p.Rets.ErrorVarName();
    if (errorVar == ""u8) {
        errorVar = "err";
    }
    return fmt.Sprintf(code, errorVar, p.DLLFuncName());
}

public static bool IsUTF16(this ref Fn f) {
    @string s = f.DLLFuncName();
    return s[len(s) - 1] == 'W';
}

public static @string StrconvFunc(this ref Fn f) {
    if (f.IsUTF16()) {
        return syscalldot() + "UTF16PtrFromString"u8;
    }
    return syscalldot() + "BytePtrFromString"u8;
}

public static @string StrconvType(this ref Fn f) {
    if (f.IsUTF16()) {
        return "*uint16";
    }
    return "*byte";
}

public static bool HasStringParam(this ref Fn f) {
    foreach (var (_, p) in range(f.Params)) {
        if (p.Type == "string"u8) {
            return true;
        }
    }
    return false;
}

public static @string HelperName(this ref Fn f) {
    if (!f.HasStringParam()) {
        return f.Name;
    }
    return "_"u8 + f.Name;
}

partial struct DLL {
    public @string Name;
    public @string Var;
}

partial struct Source {
    public slice<ж<Fn>> Funcs;
    public slice<ж<Fn>> DLLFuncNames;
    public slice<@string> Files;
    public slice<@string> StdLibImports;
    public slice<@string> ExternalImports;
}

public static void Import(this ref Source src, @string pkg) {
    src.StdLibImports = append(src.StdLibImports, pkg);
    sort.Strings(src.StdLibImports);
}

public static void ExternalImport(this ref Source src, @string pkg) {
    src.ExternalImports = append(src.ExternalImports, pkg);
    sort.Strings(src.ExternalImports);
}

public static (ж<Source>, error) ParseFiles(slice<@string> fs) {
    var src = Ꮡ(new Source(
        Funcs: new slice<ж<Fn>>(0),
        Files: new slice<@string>(0),
        StdLibImports: [
            "unsafe"
        ],
        ExternalImports: new slice<@string>(0)
    ));
    foreach (var (_, @file) in range(fs)) {
        var err = src.ParseFile(@file); if (err != nil) {
            return (default, err);
        }
    }
    src.DLLFuncNames = new slice<ж<Fn>>(0, len(src.Funcs));
    var uniq = new map<@string, bool>(len(src.Funcs));
    foreach (var (_, fn) in range(src.Funcs)) {
        @string name = fn.DLLFuncName();
        if (!uniq[name]) {
            src.DLLFuncNames = append(src.DLLFuncNames, fn);
            uniq[name] = true;
        }
    }
    return (src, default);
}

public static slice<DLL> DLLs(this ref Source src) {
    var uniq = new map<@string, bool>();
    var r = new slice<DLL>(0);
    foreach (var (_, f) in range(src.Funcs)) {
        @string id = f.DLLVar();
        var (_, found) = uniq[id, ꟷ]; if (!found) {
            uniq[id] = true;
            var evalᴛ1 = f.DLLName();
            r = append(r, new DLL(evalᴛ1, id));
        }
    }
    var rʗ1 = r;
    sort.Slice(r, [GoFunc("(*Source).DLLs.func1")] (nint i, nint j) => rʗ1[i].Var < rʗ1[j].Var);
    return r;
}

public static error ParseFile(this ж<Source> Ꮡsrc, @string path) { GoFrame ᒐ = default; try {
    ref var src = ref Ꮡsrc.DerefOrNull();

    var (@file, err) = os.Open(path);
    if (err != nil) {
        return err;
    }
    var fileʗ1 = @file;
    defer(() => fileʗ1.Close(), ref ᒐ);

    var s = bufio.NewScanner(new os_FileжReader(@file));
    while (s.Scan()) {
        @string t = trim(s.Text());
        if (len(t) < 7) {
            continue;
        }
        if (!strings.HasPrefix(t, "//sys")) {
            continue;
        }
        t = t[5..];
        if (!(t[0] == ' ' || t[0] == '\t')) {
            continue;
        }
        var (f, errΔ1) = newFn(t[1..]);
        if (errΔ1 != nil) {
            return errΔ1;
        }
        src.Funcs = append(src.Funcs, f);
    }
    var errΔ2 = s.Err(); if (errΔ2 != nil) {
        return errΔ2;
    }
    src.Files = append(src.Files, path);
    sort.Slice(src.Funcs, [GoFunc("(*Source).ParseFile.func1")] (nint i, nint j) => {
        var (fi, fj) = (Ꮡsrc.Value.Funcs[i], Ꮡsrc.Value.Funcs[j]);
        if (fi.DLLName() == fj.DLLName()) {
            return fi.DLLFuncName() < fj.DLLFuncName();
        }
        return fi.DLLName() < fj.DLLName();
    });

    var fset = token.NewFileSet();
    (_, err) = @file.Seek(0, 0);
    if (err != nil) {
        return err;
    }
    (var pkg, err) = parser.ParseFile(fset, "", @file.OrTypedNil(), parser.PackageClauseOnly);
    if (err != nil) {
        return err;
    }
    packageName = pkg.Name.Name;

    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (bool, error) IsStdRepo(this ref Source src) {
    if (len(src.Files) == 0) {
        return (false, errors.New("no input files provided"));
    }
    var (abspath, err) = filepath.Abs(src.Files[0]);
    if (err != nil) {
        return (false, err);
    }
    @string goroot = runtime.GOROOT();
    if (runtime.GOOS == "windows"u8) {
        abspath = strings.ToLower(abspath);
        goroot = strings.ToLower(goroot);
    }
    @string sep = (@string)(rune)os.PathSeparator;
    if (!strings.HasSuffix(goroot, sep)) {
        goroot += sep;
    }
    return (strings.HasPrefix(abspath, goroot), default);
}

public static error Generate(this ж<Source> Ꮡsrc, io.Writer w) {
    ref var src = ref Ꮡsrc.DerefOrNull();

    const nint pkgStd = iota;
    const nint pkgXSysWindows = 1;
    const nint pkgOther = 2;
    var (isStdRepo, err) = src.IsStdRepo();
    if (err != nil) {
        return err;
    }
    nint pkgtype = default;
    switch (ᐧ) {
    case {} when isStdRepo: {
        pkgtype = pkgStd;
        break;
    }
    case {} when packageName == "windows"u8: {
        pkgtype = pkgXSysWindows;
        break;
    }
    default: {
        pkgtype = pkgOther;
        break;
    }}

    if (systemDLL.Value) {
        switch (pkgtype) {
        case var ᴛ when ᴛ == pkgStd: {
            src.Import("internal/syscall/windows/sysdll");
            break;
        }
        case var ᴛ when ᴛ == pkgXSysWindows: {
            break;
        }
        default: {
            src.ExternalImport("golang.org/x/sys/windows");
            break;
        }}

    }
    if (packageName != "syscall"u8) {
        src.Import("syscall");
    }
    var funcMap = new template.FuncMap(new map<@string, any>{
        ["packagename"] = packagename,
        ["syscalldot"] = syscalldot,
        ["newlazydll"] = [GoFunc("(*Source).Generate.func1")] @string (@string dll) => {
            @string arg = "\""u8 + dll + ".dll\""u8;
            if (!systemDLL.Value) {
                return syscalldot() + "NewLazyDLL("u8 + arg + ")"u8;
            }
            switch (pkgtype) {
            case var ᴛ when ᴛ == pkgStd: {
                return syscalldot() + "NewLazyDLL(sysdll.Add("u8 + arg + "))"u8;
            }
            case var ᴛ when ᴛ == pkgXSysWindows: {
                return "NewLazySystemDLL("u8 + arg + ")"u8;
            }
            default: {
                return "windows.NewLazySystemDLL("u8 + arg + ")"u8;
            }}

        }
    });
    var (ᴛ1, ᴛ2) = template.New("main").Funcs(funcMap).Parse(srcTemplate);
    var t = template.Must(ᴛ1, ᴛ2);
    err = t.Execute(w, Ꮡsrc.OrTypedNil());
    if (err != nil) {
        return errors.New("Failed to execute template: "u8 + err.Error());
    }
    return default;
}

internal static (@string, error) writeTempSourceFile(slice<byte> data) {
    var (f, err) = os.CreateTemp("", "mkwinsyscall-generated-*.go");
    if (err != nil) {
        return ("", err);
    }
    (_, err) = f.Write(data);
    var closeErr = f.Close(); if (err == nil) {
        err = closeErr;
    }
    if (err != nil) {
        os.Remove(f.Name());
        return ("", err);
    }
    return (f.Name(), default);
}

internal static void usage() {
    fmt.Fprintf(new os.FileжWriter(os.Stderr), "usage: mkwinsyscall [flags] [path ...]\n"u8);
    flag.PrintDefaults();
    os.Exit(1);
}

internal static void main() {
    flag.Usage = usage;
    flag.Parse();
    if (len(flag.Args()) <= 0) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "no files to parse provided\n"u8);
        usage();
    }

    var (src, err) = ParseFiles(flag.Args());
    if (err != nil) {
        log.Fatal(err);
    }

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    var errΔ1 = src.Generate(new bytes_BufferжWriter(Ꮡbuf)); if (errΔ1 != nil) {
        log.Fatal(errΔ1);
    }

    (var data, err) = format.Source(buf.Bytes());
    if (err != nil) {
        log.Printf("failed to format source: %v", err);
        var (f, errΔ2) = writeTempSourceFile(buf.Bytes());
        if (errΔ2 != nil) {
            log.Fatalf("failed to write unformatted source to file: %v", errΔ2);
        }
        log.Fatalf("for diagnosis, wrote unformatted source to %v", f);
    }
    if (filename.Value == ""u8) {
        (_, err) = os.Stdout.Write(data);
    } else {
        err = os.WriteFile(filename.Value, data, 420);
    }
    if (err != nil) {
        log.Fatal(err);
    }
}

internal static readonly @string srcTemplate = """


{{define "main"}}// Code generated by 'go generate'; DO NOT EDIT.

package {{packagename}}

import (
{{range .StdLibImports}}"{{.}}"
{{end}}

{{range .ExternalImports}}"{{.}}"
{{end}}
)

var _ unsafe.Pointer

// Do the interface allocations only once for common
// Errno values.
const (
	errnoERROR_IO_PENDING = 997
)

var (
	errERROR_IO_PENDING error = {{syscalldot}}Errno(errnoERROR_IO_PENDING)
	errERROR_EINVAL error     = {{syscalldot}}EINVAL
)

// errnoErr returns common boxed Errno values, to prevent
// allocations at runtime.
func errnoErr(e {{syscalldot}}Errno) error {
	switch e {
	case 0:
		return errERROR_EINVAL
	case errnoERROR_IO_PENDING:
		return errERROR_IO_PENDING
	}
	// TODO: add more here, after collecting data on the common
	// error values see on Windows. (perhaps when running
	// all.bat?)
	return e
}

var (
{{template "dlls" .}}
{{template "funcnames" .}})
{{range .Funcs}}{{if .HasStringParam}}{{template "helperbody" .}}{{end}}{{template "funcbody" .}}{{end}}
{{end}}

{{/* help functions */}}

{{define "dlls"}}{{range .DLLs}}	mod{{.Var}} = {{newlazydll .Name}}
{{end}}{{end}}

{{define "funcnames"}}{{range .DLLFuncNames}}	proc{{.DLLFuncName}} = mod{{.DLLVar}}.NewProc("{{.DLLFuncName}}")
{{end}}{{end}}

{{define "helperbody"}}
func {{.Name}}({{.ParamList}}) {{template "results" .}}{
{{template "helpertmpvars" .}}	return {{.HelperName}}({{.HelperCallParamList}})
}
{{end}}

{{define "funcbody"}}
func {{.HelperName}}({{.HelperParamList}}) {{template "results" .}}{
{{template "maybeabsent" .}}	{{template "tmpvars" .}}	{{template "syscall" .}}	{{template "tmpvarsreadback" .}}
{{template "seterror" .}}{{template "printtrace" .}}	return
}
{{end}}

{{define "helpertmpvars"}}{{range .Params}}{{if .TmpVarHelperCode}}	{{.TmpVarHelperCode}}
{{end}}{{end}}{{end}}

{{define "maybeabsent"}}{{if .MaybeAbsent}}{{.MaybeAbsent}}
{{end}}{{end}}

{{define "tmpvars"}}{{range .Params}}{{if .TmpVarCode}}	{{.TmpVarCode}}
{{end}}{{end}}{{end}}

{{define "results"}}{{if .Rets.List}}{{.Rets.List}} {{end}}{{end}}

{{define "syscall"}}{{.Rets.SetReturnValuesCode}}{{.SyscallN}}(proc{{.DLLFuncName}}.Addr(), {{.SyscallParamList}}){{end}}

{{define "tmpvarsreadback"}}{{range .Params}}{{if .TmpVarReadbackCode}}
{{.TmpVarReadbackCode}}{{end}}{{end}}{{end}}

{{define "seterror"}}{{if .Rets.SetErrorCode}}	{{.Rets.SetErrorCode}}
{{end}}{{end}}

{{define "printtrace"}}{{if .PrintTrace}}	print("SYSCALL: {{.Name}}(", {{.ParamPrintList}}") (", {{.Rets.PrintList}}")\n")
{{end}}{{end}}


"""u8.Raw();

} // end main_package
