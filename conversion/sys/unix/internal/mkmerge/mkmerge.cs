// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.unix.@internal;

using bufio = bufio_package;
using bytes = bytes_package;
using flag = flag_package;
using fmt = fmt_package;
using ast = global::go.go.ast_package;
using format = global::go.go.format_package;
using parser = global::go.go.parser_package;
using token = global::go.go.token_package;
using io = io_package;
using log = log_package;
using os = os_package;
using path = path_package;
using filepath = global::go.path.filepath_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using fs = global::go.io.fs_package;
using global::go.go;
using global::go.path;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static readonly @string validGOOS = "aix|darwin|dragonfly|freebsd|linux|netbsd|openbsd|solaris"u8;

internal static (@string, bool) getValidGOOS(@string filename) {
    var matches = regexp.MustCompile(@"_(" + validGOOS + @")\.go$").FindStringSubmatch(filename);
    if (len(matches) != 2) {
        return ("", false);
    }
    return (matches[1], true);
}

partial struct codeElem {
    internal token.Token tok;
    internal @string src;
}

internal static (codeElem, error) newCodeElem(token.Token tok, ast.Node node) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    var err = format.Node(new strings_BuilderжWriter(Ꮡb), token.NewFileSet(), node);
    if (err != nil) {
        return (new codeElem(), err);
    }
    return (new codeElem(tok, b.String()), default);
}

partial struct codeSet {
    internal map<codeElem, bool> set;
}

internal static ж<codeSet> newCodeSet() { return Ꮡ(new codeSet(new map<codeElem, bool>())); }

internal static void add(this ref codeSet c, codeElem elem) { c.set[elem] = true; }

internal static bool has(this ref codeSet c, codeElem elem) { return c.set[elem]; }

internal static bool isEmpty(this ref codeSet c) { return len(c.set) == 0; }

internal static ж<codeSet> intersection(this ref codeSet c, ж<codeSet> Ꮡa) {
    ref var a = ref Ꮡa.DerefOrNull();

    var res = newCodeSet();

    foreach (var (elem, _) in c.set) {
        if (a.has(elem)) {
            res.add(elem);
        }
    }
    return res;
}

internal static bool keepCommon(this ref codeSet c, codeElem elem) {
    switch (elem.tok) {
    case var ᴛ when ᴛ == token.VAR: {
        return false;
    }
    case var ᴛ when ᴛ == token.CONST || ᴛ == token.TYPE || ᴛ == token.FUNC || ᴛ == token.COMMENT: {
        return c.has(elem);
    }
    case var ᴛ when ᴛ == token.IMPORT: {
        return true;
    }}

    log.Fatalf("keepCommon: invalid elem %v", elem);
    return true;
}

internal static bool keepArchSpecific(this ref codeSet c, codeElem elem) {
    switch (elem.tok) {
    case var ᴛ when ᴛ == token.CONST || ᴛ == token.TYPE || ᴛ == token.FUNC: {
        return !c.has(elem);
    }}

    return true;
}

partial struct srcFile {
    internal @string name;
    internal slice<byte> src;
}

internal delegate bool filterFn(codeElem _);

internal static (slice<byte>, error) filter(any src, filterFn keep) {
    var fset = token.NewFileSet();
    var (f, err) = parser.ParseFile(fset, "", src, parser.ParseComments);
    if (err != nil) {
        return (default, err);
    }
    var cmap = ast.NewCommentMap(fset, new ast.FileжNode(f), f.Comments);

    specGroups groups = new map<@string, nint>();
    nint groupID = default;

    var decls = f.Decls;
    f.Decls = f.Decls[..0];
    foreach (var (_, decl) in range(decls)) {
        switch (decl.type()) {
        case ж<ast.GenDecl> declΔ1: {
            var specs = declΔ1.Specs;
            declΔ1.Specs = declΔ1.Specs[..0];
            foreach (var (i, spec) in range(specs)) {
                var (elem, errΔ1) = newCodeElem(declΔ1.Tok, spec);
                if (errΔ1 != nil) {
                    return (default, errΔ1);
                }

                if (i > 0 && fset.Position(specs[i - 1].End()).Line < fset.Position(spec.Pos()).Line - 1) {
                    groupID++;
                }

                if (keep(elem)) {
                    declΔ1.Specs = append(declΔ1.Specs, spec);
                    groups.add(elem.src, groupID);
                }
            }
            if (len(declΔ1.Specs) > 0) {
                f.Decls = append(f.Decls, (ast.Decl)(new ast.GenDeclжDecl(declΔ1)));
            }
            break;
        }
        case ж<ast.FuncDecl> declΔ1: {
            var (elem, errΔ2) = newCodeElem(token.FUNC, new ast.FuncDeclжNode(declΔ1));
            if (errΔ2 != nil) {
                return (default, errΔ2);
            }
            if (keep(elem)) {
                f.Decls = append(f.Decls, (ast.Decl)(new ast.FuncDeclжDecl(declΔ1)));
            }
            break;
        }}
    }

    if (cmap[new ast.FileжNode(f)] != nil) {
        var commentGroups = cmap[new ast.FileжNode(f)];
        cmap[new ast.FileжNode(f)] = cmap[new ast.FileжNode(f)][..0];
        foreach (var (_, cGrp) in range(commentGroups)) {
            if (keep(new codeElem(token.COMMENT, cGrp.Text()))) {
                cmap[new ast.FileжNode(f)] = append(cmap[new ast.FileжNode(f)], cGrp);
            }
        }
    }
    f.Comments = cmap.Filter(new ast.FileжNode(f)).Comments();

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    err = format.Node(new bytes_BufferжWriter(Ꮡbuf), fset, f.OrTypedNil()); if (err != nil) {
        return (default, err);
    }

    (var groupedSrc, err) = groups.filterEmptyLines(new bytes_BufferжReader(Ꮡbuf));
    if (err != nil) {
        return (default, err);
    }

    return filterImports(groupedSrc);
}

internal static (ж<codeSet>, error) getCommonSet(slice<srcFile> files) {
    if (len(files) == 0) {
        return (default, fmt.Errorf("no files provided"u8));
    }
    var (baseSet, err) = getCodeSet(files[0].src);
    if (err != nil) {
        return (default, err);
    }

    foreach (var (_, f) in range(files[1..])) {
        var (set, errΔ1) = getCodeSet(f.src);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }

        baseSet = baseSet.intersection(set);
    }
    return (baseSet, default);
}

internal static (ж<codeSet>, error) getCodeSet(any src) {
    var set = newCodeSet();

    var fset = token.NewFileSet();
    var (f, err) = parser.ParseFile(fset, "", src, parser.ParseComments);
    if (err != nil) {
        return (default, err);
    }

    foreach (var (_, decl) in range(f.Decls)) {
        switch (decl.type()) {
        case ж<ast.GenDecl> declΔ1: {
            if (!(declΔ1.Tok == token.CONST || declΔ1.Tok == token.TYPE)) {
                break;
            }

            foreach (var (_, spec) in range(declΔ1.Specs)) {
                var (elem, errΔ1) = newCodeElem(declΔ1.Tok, spec);
                if (errΔ1 != nil) {
                    return (default, errΔ1);
                }

                set.add(elem);
            }
            break;
        }
        case ж<ast.FuncDecl> declΔ1: {
            var (elem, errΔ2) = newCodeElem(token.FUNC, new ast.FuncDeclжNode(declΔ1));
            if (errΔ2 != nil) {
                return (default, errΔ2);
            }

            set.add(elem);
            break;
        }}
    }

    var cmap = ast.NewCommentMap(fset, new ast.FileжNode(f), f.Comments);
    foreach (var (_, cGrp) in range(cmap[new ast.FileжNode(f)])) {
        @string text = cGrp.Text();
        if (text == ""u8 && len(cGrp.List) == 1 && strings.HasPrefix(cGrp.List[0].Text, "//go:build ")) {
            set.add(new codeElem(token.COMMENT, cGrp.List[0].Text[(int)(len("//"))..] + "\n"));
            continue;
        }
        set.add(new codeElem(token.COMMENT, text));
    }

    return (set, default);
}

internal static (@string, error) importName(ref ast.ImportSpec iSpec) {
    if (iSpec.Name == nil) {
        var (name, err) = strconv.Unquote((~iSpec.Path).Value);
        if (err != nil) {
            return ("", err);
        }
        return (path.Base(name), default);
    }
    return (iSpec.Name.Name, default);
}

partial struct specGroups /*map[@string, nint]*/;

internal static error add(this specGroups s, @string src, nint groupID) {
    var (srcBytes, err) = format.Source(bytes.TrimSpace(slice<byte>(src)));
    if (err != nil) {
        return err;
    }
    s[((@string)srcBytes)] = groupID;
    return default;
}

internal static (slice<byte>, error) filterEmptyLines(this specGroups s, io.Reader src) {
    var scanner = bufio.NewScanner(src);
    ref var @out = ref heap(new bytes.Buffer(), out var Ꮡout);

    ref var emptyLines = ref heap(new bytes.Buffer(), out var ᏑemptyLines);
    nint prevGroupID = -1;
    while (scanner.Scan()) {
        var line = bytes.TrimSpace(scanner.Bytes());

        if (len(line) == 0) {
            fmt.Fprintf(new bytes_BufferжWriter(ᏑemptyLines), "%s\n"u8, scanner.Bytes());
            continue;
        }

        var (srcΔ1, err) = format.Source(line); if (err == nil) {
            var (groupID, ok) = s[builtin.tmpstring(srcΔ1), ꟷ];
            if (ok && groupID == prevGroupID) {
                emptyLines.Reset();
            }
            prevGroupID = groupID;
        }

        emptyLines.WriteTo(new bytes_BufferжWriter(Ꮡout));
        fmt.Fprintf(new bytes_BufferжWriter(Ꮡout), "%s\n"u8, scanner.Bytes());
    }
    {
        var err = scanner.Err(); if (err != nil) {
            return (default, err);
        }
    }
    return (@out.Bytes(), default);
}

internal static (slice<byte>, error) filterImports(slice<byte> fileSrc) {
    var fset = token.NewFileSet();
    var (@file, err) = parser.ParseFile(fset, "", fileSrc, parser.ParseComments);
    if (err != nil) {
        return (default, err);
    }
    var cmap = ast.NewCommentMap(fset, new ast.FileжNode(@file), @file.Comments);

    var keepImport = new map<@string, bool>();
    foreach (var (_, u) in range(@file.Unresolved)) {
        keepImport[u.Name] = true;
    }

    var decls = @file.Decls;
    @file.Decls = @file.Decls[..0];
    foreach (var (_, decl) in range(decls)) {
        var (importDecl, ok) = decl._<ж<ast.GenDecl>>(ᐧ);

        if (!ok || importDecl.Tok != token.IMPORT) {
            @file.Decls = append(@file.Decls, decl);
            continue;
        }

        var specs = importDecl.Specs;
        importDecl.Specs = importDecl.Specs[..0];
        foreach (var (_, spec) in range(specs)) {
            var iSpec = spec._<ж<ast.ImportSpec>>();
            var (name, errΔ1) = importName(ref (iSpec).DerefOrNull());
            if (errΔ1 != nil) {
                return (default, errΔ1);
            }

            if (keepImport[name]) {
                importDecl.Specs = append(importDecl.Specs, (ast.Spec)(new ast.ImportSpecжSpec(iSpec)));
            }
        }
        if (len(importDecl.Specs) > 0) {
            @file.Decls = append(@file.Decls, (ast.Decl)(new ast.GenDeclжDecl(importDecl)));
        }
    }

    var imports = @file.Imports;
    @file.Imports = @file.Imports[..0];
    foreach (var (_, spec) in range(imports)) {
        var (name, errΔ2) = importName(ref (spec).DerefOrNull());
        if (errΔ2 != nil) {
            return (default, errΔ2);
        }

        if (keepImport[name]) {
            @file.Imports = append(@file.Imports, spec);
        }
    }
    @file.Comments = cmap.Filter(new ast.FileжNode(@file)).Comments();

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    err = format.Node(new bytes_BufferжWriter(Ꮡbuf), fset, @file.OrTypedNil());
    if (err != nil) {
        return (default, err);
    }

    return (buf.Bytes(), default);
}

internal static error merge(@string mergedFile, params ꓸꓸꓸstring archFilesʗp) {
    var archFiles = archFilesʗp.sslice();

    var (goos, ok) = getValidGOOS(mergedFile);
    if (!ok) {
        return fmt.Errorf("invalid GOOS in merged file name %s"u8, mergedFile);
    }

    slice<srcFile> inSrc = default;
    foreach (var (_, @file) in range(archFiles)) {
        var (src, errΔ1) = os.ReadFile(@file);
        if (errΔ1 != nil) {
            return fmt.Errorf("cannot read archfile %s: %w"u8, @file, errΔ1);
        }

        inSrc = append(inSrc, new srcFile(@file, src));
    }

    var (commonSet, err) = getCommonSet(inSrc);
    if (err != nil) {
        return err;
    }
    if (commonSet.isEmpty()) {
        return default;
    }

    (var mergedSrc, err) = filter(inSrc[0].src, new filterFn(commonSet.keepCommon));
    if (err != nil) {
        return err;
    }

    (var f, err) = os.Create(mergedFile);
    if (err != nil) {
        return err;
    }

    var buf = bufio.NewWriter(new os.FileжWriter(f));
    fmt.Fprintln(new bufio_WriterжWriter(buf), "// Code generated by mkmerge; DO NOT EDIT.");
    fmt.Fprintln(new bufio_WriterжWriter(buf));
    fmt.Fprintf(new bufio_WriterжWriter(buf), "//go:build %s\n"u8, goos);
    fmt.Fprintln(new bufio_WriterжWriter(buf));
    buf.Write(mergedSrc);

    err = buf.Flush();
    if (err != nil) {
        return err;
    }
    err = f.Close();
    if (err != nil) {
        return err;
    }

    foreach (var (_, inFile) in range(inSrc)) {
        var (src, errΔ2) = filter(inFile.src, new filterFn(commonSet.keepArchSpecific));
        if (errΔ2 != nil) {
            return errΔ2;
        }
        errΔ2 = os.WriteFile(inFile.name, src, 420);
        if (errΔ2 != nil) {
            return errΔ2;
        }
    }
    return default;
}

internal static void main() {
    ref var mergedFile = ref heap(new @string(), out var ᏑmergedFile);
    flag.StringVar(ᏑmergedFile, "out", "", "Write merged code to `FILE`");
    flag.Parse();

    slice<@string> filenames = default;
    foreach (var (_, arg) in range(flag.Args())) {
        var (matches, errΔ1) = filepath.Glob(arg);
        if (errΔ1 != nil) {
            fmt.Fprintf(new os.FileжWriter(os.Stderr), "Invalid command line argument %q: %v\n"u8, arg, errΔ1);
            os.Exit(1);
        }
        filenames = appendꓸꓸꓸ(filenames, matches);
    }

    if (len(filenames) < 2) {
        return;
    }

    var err = merge(mergedFile, filenames.ꓸꓸꓸ);
    if (err != nil) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "Merge failed with error: %v\n"u8, err);
        os.Exit(1);
    }
}

} // end main_package
