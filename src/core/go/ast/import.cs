// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.go;

using cmp = cmp_package;
using token = global::go.go.token_package;
using slices = slices_package;
using strconv = strconv_package;
using global::go.go;

partial class ast_package {

// SortImports sorts runs of consecutive import lines in import blocks in f.
// It also removes duplicate imports when it is possible to do so without data loss.
public static void SortImports(ж<token.FileSet> fset, ж<File> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    foreach (var (_, d) in range(f.Decls)) {
        var (dΔ1, ok) = d._<ж<GenDecl>>(ᐧ);
        if (!ok || dΔ1.Tok != token.IMPORT) {
            // Not an import declaration, so we're done.
            // Imports are always first.
            break;
        }

        if (!dΔ1.Lparen.IsValid()) {
            // Not a block: sorted by default.
            continue;
        }

        // Identify and sort runs of specs on successive lines.
        nint i = 0;
        var specs = dΔ1.Specs[..0];
        foreach (var (j, s) in range(dΔ1.Specs)) {
            if (j > i && lineAt(fset, s.Pos()) > 1 + lineAt(fset, dΔ1.Specs[j - 1].End())) {
                // j begins a new run. End this one.
                specs = appendꓸꓸꓸ(specs, sortSpecs(fset, ref (Ꮡf).DerefOrNull(), ref (dΔ1).DerefOrNull(), dΔ1.Specs.slice(i, j)));
                i = j;
            }
        }
        specs = appendꓸꓸꓸ(specs, sortSpecs(fset, ref (Ꮡf).DerefOrNull(), ref (dΔ1).DerefOrNull(), dΔ1.Specs.slice(i)));
        dΔ1.Specs = specs;

        // Deduping can leave a blank line before the rparen; clean that up.
        if (len(dΔ1.Specs) > 0) {
            var lastSpec = dΔ1.Specs[len(dΔ1.Specs) - 1];
            nint lastLine = lineAt(fset, lastSpec.Pos());
            nint rParenLine = lineAt(fset, dΔ1.Rparen);
            while (rParenLine > lastLine + 1) {
                rParenLine--;
                fset.File(dΔ1.Rparen).MergeLine(rParenLine);
            }
        }
    }

    // Make File.Imports order consistent.
    f.Imports = f.Imports[..0];
    foreach (var (_, decl) in range(f.Decls)) {
        var (declΔ1, ok) = decl._<ж<GenDecl>>(ᐧ); if (ok && declΔ1.Tok == token.IMPORT) {
            foreach (var (_, spec) in range(declΔ1.Specs)) {
                f.Imports = append(f.Imports, spec._<ж<ImportSpec>>());
            }
        }
    }
}

internal static nint lineAt(ж<token.FileSet> fset, token.Pos pos) {
    return fset.PositionFor(pos, false).Line;
}

internal static @string importPath(Spec s) {
    var (t, err) = strconv.Unquote((~s._<ж<ImportSpec>>().Path).Value);
    if (err == nil) {
        return t;
    }
    return ""u8;
}

internal static @string importName(Spec s) {
    var n = s._<ж<ImportSpec>>().Name;
    if (n == nil) {
        return ""u8;
    }
    return n.Name;
}

internal static @string importComment(Spec s) {
    var c = s._<ж<ImportSpec>>().Comment;
    if (c == nil) {
        return ""u8;
    }
    return c.Text();
}

// collapse indicates whether prev may be removed, leaving only next.
internal static bool collapse(Spec prev, Spec next) {
    if (importPath(next) != importPath(prev) || importName(next) != importName(prev)) {
        return false;
    }
    return prev._<ж<ImportSpec>>().Comment == nil;
}

partial struct posSpan {
    public token.Pos Start;
    public token.Pos End;
}

partial struct cgPos {
    internal bool left; // true if comment is to the left of the spec, false otherwise.
    internal ж<CommentGroup> cg;
}

internal static slice<Spec> sortSpecs(ж<token.FileSet> fset, ref File f, ref GenDecl d, slice<Spec> specs) {
    // Can't short-circuit here even if specs are already sorted,
    // since they might yet need deduplication.
    // A lone import, however, may be safely ignored.
    if (len(specs) <= 1) {
        return specs;
    }

    // Record positions for specs.
    var pos = new slice<posSpan>(len(specs));
    foreach (var (i, s) in range(specs)) {
        pos[i] = new posSpan(s.Pos(), s.End());
    }

    // Identify comments in this range.
    token.Pos begSpecs = pos[0].Start;
    token.Pos endSpecs = pos[len(pos) - 1].End;
    token.Pos beg = fset.File(begSpecs).LineStart(lineAt(fset, begSpecs));
    nint endLine = lineAt(fset, endSpecs);
    var endFile = fset.File(endSpecs);
    token.Pos end = default;
    if (endLine == endFile.LineCount()) {
        end = endSpecs;
    } else {
        end = endFile.LineStart(endLine + 1); // beginning of next line
    }
    nint first = len(f.Comments);
    nint last = -1;
    foreach (var (i, g) in range(f.Comments)) {
        if (g.End() >= end) {
            break;
        }
        // g.End() < end
        if (beg <= g.Pos()) {
            // comment is within the range [beg, end[ of import declarations
            if (i < first) {
                first = i;
            }
            if (i > last) {
                last = i;
            }
        }
    }

    slice<ж<CommentGroup>> comments = default;
    if (last >= 0) {
        comments = f.Comments.slice(first, last + 1);
    }

    // Assign each comment to the import spec on the same line.
    var importComments = new map<ж<ImportSpec>, slice<cgPos>>{};
    nint specIndex = 0;
    foreach (var (_, g) in range(comments)) {
        while (specIndex + 1 < len(specs) && ((g.Pos()) is var evalᴛ1 && pos[specIndex + 1].Start <= evalᴛ1)) {
            specIndex++;
        }
        bool left = default;
        // A block comment can appear before the first import spec.
        if (specIndex == 0 && ((g.Pos()) is var evalᴛ2 && pos[specIndex].Start > evalᴛ2)) {
            left = true;
        } else if (specIndex + 1 < len(specs) && // Or it can appear on the left of an import spec.
            lineAt(fset, pos[specIndex].Start) + 1 == lineAt(fset, g.Pos())) {
            specIndex++;
            left = true;
        }
        var s = specs[specIndex]._<ж<ImportSpec>>();
        importComments[s] = append(importComments[s], new cgPos(left: left, cg: g));
    }

    // Sort the import specs by import path.
    // Remove duplicates, when possible without data loss.
    // Reassign the import paths to have the same position sequence.
    // Reassign each comment to the spec on the same line.
    // Sort the comments by new position.
    slices.SortFunc(specs, [GoFunc("sortSpecs.func1")] (Spec a, Spec b) => {
        @string ipath = importPath(a);
        @string jpath = importPath(b);
        nint r = cmp.Compare(ipath, jpath);
        if (r != 0) {
            return r;
        }
        @string iname = importName(a);
        @string jname = importName(b);
        r = cmp.Compare(iname, jname);
        if (r != 0) {
            return r;
        }
        return cmp.Compare(importComment(a), importComment(b));
    });

    // Dedup. Thanks to our sorting, we can just consider
    // adjacent pairs of imports.
    var deduped = specs[..0];
    foreach (var (i, s) in range(specs)) {
        if (i == len(specs) - 1 || !collapse(s, specs[i + 1])) {
            deduped = append(deduped, s);
        } else {
            token.Pos p = s.Pos();
            // This function is exited early when len(specs) <= 1,
            // so d.Rparen must be populated (d.Rparen.IsValid() == true).
            nint l = lineAt(fset, p); if (l != lineAt(fset, d.Rparen)) {
                fset.File(p).MergeLine(l);
            }
        }
    }
    specs = deduped;

    // Fix up comment positions
    foreach (var (i, s) in range(specs)) {
        var sΔ1 = s._<ж<ImportSpec>>();
        if (sΔ1.Name != nil) {
            sΔ1.Name.NamePos = pos[i].Start;
        }
        updateBasicLitPos(sΔ1.Path, pos[i].Start);
        sΔ1.EndPos = pos[i].End;
        foreach (var (_, g) in range(importComments[sΔ1])) {
            foreach (var (_, c) in range(g.cg.List)) {
                if (g.left) {
                    c.Slash = pos[i].Start - 1;
                } else {
                    // An import spec can have both block comment and a line comment
                    // to its right. In that case, both of them will have the same pos.
                    // But while formatting the AST, the line comment gets moved to
                    // after the block comment.
                    c.Slash = pos[i].End;
                }
            }
        }
    }

    slices.SortFunc(comments, [GoFunc("sortSpecs.func2")] (ж<CommentGroup> a, ж<CommentGroup> b) => cmp.Compare(a.Pos(), b.Pos()));

    return specs;
}

// updateBasicLitPos updates lit.Pos,
// ensuring that lit.End is displaced by the same amount.
// (See https://go.dev/issue/76395.)
internal static void updateBasicLitPos(ж<BasicLit> Ꮡlit, token.Pos pos) {
    ref var lit = ref Ꮡlit.DerefOrNull();

    token.Pos len = lit.End() - lit.Pos();
    lit.ValuePos = pos;
    if (lit.ValueEnd.IsValid()) {
        lit.ValueEnd = pos + len;
    }
}

} // end ast_package
