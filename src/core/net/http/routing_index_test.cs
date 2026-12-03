// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.net;

using fmt = fmt_package;
using slices = slices_package;
using strings = strings_package;
using testing = testing_package;
using io = io_package;
using static global::go.net.http_package;
using ꓸꓸꓸgenerator = variadic<http_internal_test_package.generator>;

partial class http_internal_test_package {

public static void TestIndex(ж<testing.T> t) {
    // Generate every kind of pattern up to some number of segments,
    // and compare conflicts found during indexing with those found
    // by exhaustive comparison.
    var patterns = generatePatterns();
    ref var idx = ref heap(new global::go.net.http_package.routingIndex(), out var Ꮡidx);
    foreach (var (i, pat) in range(patterns)) {
        var got = indexConflicts(pat, Ꮡidx);
        var want = trueConflicts(pat, patterns.slice(0, i));
        if (!slices.Equal<slice<@string>, @string>(got, want)) {
            t.Fatalf("%q:\ngot  %q\nwant %q", pat.OrTypedNil(), got, want);
        }
        idx.addPattern(pat);
    }
}

internal static slice<@string> trueConflicts(ж<global::go.net.http_package.pattern> Ꮡpat, slice<ж<global::go.net.http_package.pattern>> pats) {
    ref var pat = ref Ꮡpat.DerefOrNull();

    slice<@string> s = default;
    foreach (var (_, p) in range(pats)) {
        if (pat.conflictsWith(p)) {
            s = append(s, p.String());
        }
    }
    slices.Sort<slice<@string>, @string>(s);
    return s;
}

internal static slice<@string> indexConflicts(ж<global::go.net.http_package.pattern> pat, ж<global::go.net.http_package.routingIndex> Ꮡidx) {
    ref var idx = ref Ꮡidx.DerefOrNull();

    ref var s = ref heap<slice<@string>>(out var Ꮡs);
    idx.possiblyConflictingPatterns(pat, [GoFunc("indexConflicts.func1")] (ж<global::go.net.http_package.pattern> p) => {
        if (pat.Value.conflictsWith(p)) {
            var evalᴛ1 = p.String();
            Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, evalᴛ1);
        }
        return default;
    });
    slices.Sort<slice<@string>, @string>(s);
    return slices.Compact<slice<@string>, @string>(s);
}

// generatePatterns generates all possible patterns using a representative
// sample of parts.
internal static slice<ж<global::go.net.http_package.pattern>> generatePatterns() {
    ref var pats = ref heap<slice<ж<global::go.net.http_package.pattern>>>(out var Ꮡpats);

    var collect = [GoFunc("generatePatterns.func1")] (@string s) => {
        // Replace duplicate wildcards with unique ones.
        ref var b = ref heap(new strings.Builder(), out var Ꮡb);
        nint wc = 0;
        for (;;) {
            nint i = strings.Index(s, "{x}");
            if (i < 0) {
                Ꮡb.WriteString(s);
                break;
            }
            Ꮡb.WriteString(s.slice(0, i));
            fmt.Fprintf(new http_test_package.strings_BuilderжWriter(Ꮡb), "{x%d}"u8, wc);
            wc++;
            s = s.slice(i + 3);
        }
        var (pat, err) = parsePattern(b.String());
        if (err != nil) {
            throw panic(err);
        }
        Ꮡpats.ValueSlot = append(Ꮡpats.ValueSlot, pat);
    };

    slice<@string> methods = slice<@string>(["", "GET ", "HEAD ", "POST "]);
    slice<@string> hosts = slice<@string>(["", "h1", "h2"]);
    slice<@string> segs = slice<@string>(["/a", "/b", "/{x}"]);
    slice<@string> finalSegs = slice<@string>(["/a", "/b", "/{f}", "/{m...}", "/{$}"]);

    var g = genConcat(
        genChoice(methods),
        genChoice(hosts),
        genStar(3, genChoice(segs)),
        genChoice(finalSegs));
    g(collect);
    return pats;
}

// A generator is a function that calls its argument with the strings that it
// generates.
internal delegate void generator(Action<@string> collect);

// genConst generates a single constant string.
internal static generator genConst(@string s) {
    return [GoFunc("genConst.func1")] (Action<@string> collect) => {
        collect(s);
    };
}

// genChoice generates all the strings in its argument.
internal static generator genChoice(slice<@string> choices) {
    var choicesʗ1 = choices;
    return [GoFunc("genChoice.func1")] (Action<@string> collect) => {
        foreach (var (_, c) in range(choicesʗ1)) {
            collect(c);
        }
    };
}

// genConcat2 generates the cross product of the strings of g1 concatenated
// with those of g2.
internal static generator genConcat2(generator g1, generator g2) {
    return [GoFunc("genConcat2.func1")] (Action<@string> collect) => {
        g1([GoFunc("genConcat2.func1.1")] (@string s1) => {
            g2([GoFunc("genConcat2.func1.1.1")] (@string s2) => {
                collect(s1 + s2);
            });
        });
    };
}

// genConcat generalizes genConcat2 to any number of generators.
internal static generator genConcat(params ꓸꓸꓸgenerator gsʗp) {
    var gs = gsʗp.slice();

    if (len(gs) == 0) {
        return genConst(""u8);
    }
    var evalᴛ1 = gs[1..];
    var evalᴛ2 = genConcat(evalᴛ1.ꓸꓸꓸ);
    return genConcat2(gs[0], evalᴛ2);
}

// genRepeat generates strings of exactly n copies of g's strings.
internal static generator genRepeat(nint n, generator g) {
    if (n == 0) {
        return genConst(""u8);
    }
    return genConcat(g, genRepeat(n - 1, g));
}

// genStar (named after the Kleene star) generates 0, 1, 2, ..., max
// copies of the strings of g.
internal static generator genStar(nint max, generator g) {
    return [GoFunc("genStar.func1")] (Action<@string> collect) => {
        for (nint i = 0; i <= max; i++) {
            genRepeat(i, g)(collect);
        }
    };
}

public static void BenchmarkMultiConflicts(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    var patsᴷ = new stackAppend<ж<global::go.net.http_package.pattern>>();

    // How fast is indexing if the corpus is all multis?
    const nint nMultis = 1000;
    slice<ж<global::go.net.http_package.pattern>> pats = default;
    for (nint i = 0; i < nMultis; i++) {
        pats = append(patsᴷ, pats, mustParsePattern(new http_test_package.testing_BжTB(Ꮡb), fmt.Sprintf("/a/b/{x}/d%d/"u8, i)));
    }
    b.ResetTimer();
    for (nint i = 0; i < b.N; i++) {
        ref var idx = ref heap(new global::go.net.http_package.routingIndex(), out var Ꮡidx);
        foreach (var (_, p) in range(pats)) {
            var got = indexConflicts(p, Ꮡidx);
            if (len(got) != 0) {
                Ꮡb.Fatalf("got %d conflicts, want 0", len(got));
            }
            idx.addPattern(p);
        }
        if (i == 0) {
            // Confirm that all the multis ended up where they belong.
            nint g = len(idx.multis);
            nint w = nMultis; if (g != w) {
                Ꮡb.Fatalf("got %d multis, want %d", g, w);
            }
        }
    }
}

} // end http_internal_test_package
