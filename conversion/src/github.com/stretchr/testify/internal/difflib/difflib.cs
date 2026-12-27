namespace go.github.com.stretchr.testify.@internal;

using bufio = bufio_package;
using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using strings = strings_package;
using ꓸꓸꓸany = variadic<any>;

partial class difflib_package {

internal static nint min(nint a, nint b) {
    if (a < b) {
        return a;
    }
    return b;
}

internal static nint max(nint a, nint b) {
    if (a > b) {
        return a;
    }
    return b;
}

partial struct Match {
    public nint A;
    public nint B;
    public nint Size;
}

partial struct OpCode {
    public byte Tag;
    public nint I1;
    public nint I2;
    public nint J1;
    public nint J2;
}

partial struct SequenceMatcher {
    internal slice<@string> a;
    internal slice<@string> b;
    internal map<@string, slice<nint>> b2j;
    public Func<@string, bool> IsJunk;
    internal bool autoJunk;
    internal map<@string, EmptyStruct> bJunk;
    internal slice<Match> matchingBlocks;
    internal map<@string, nint> fullBCount;
    internal map<@string, EmptyStruct> bPopular;
    internal slice<OpCode> opCodes;
}

public static ж<SequenceMatcher> NewMatcher(slice<@string> a, slice<@string> b) {
    ref var m = ref heap<SequenceMatcher>(new SequenceMatcher(autoJunk: true), out var Ꮡm);
    Ꮡm.SetSeqs(a, b);
    return Ꮡm;
}

internal static void SetSeqs⁔(/*this*/ ж<SequenceMatcher> Ꮡm, slice<@string> a, slice<@string> b) {
    Ꮡm.SetSeq1(a);
    Ꮡm.SetSeq2(b);
}

internal static void SetSeq1⁔(/*this*/ ж<SequenceMatcher> Ꮡm, slice<@string> aʗp) {
    ref var m = ref Ꮡm.DerefOrNull();
    ref var a = ref heap(aʗp, out var Ꮡa);

    if (Ꮡa == Ꮡm.Ꮡa) {
        return;
    }
    m.a = a;
    m.matchingBlocks = default;
    m.opCodes = default;
}

internal static void SetSeq2⁔(/*this*/ ж<SequenceMatcher> Ꮡm, slice<@string> bʗp) {
    ref var m = ref Ꮡm.DerefOrNull();
    ref var b = ref heap(bʗp, out var Ꮡb);

    if (Ꮡb == Ꮡm.Ꮡb) {
        return;
    }
    m.b = b;
    m.matchingBlocks = default;
    m.opCodes = default;
    m.fullBCount = default;
    m.chainB();
}

internal static void chainB⁔(/*this*/ ref SequenceMatcher m) {
    var b2j = new map<@string, slice<nint>>{};
    foreach (var (i, s) in range(m.b)) {
        var indices = b2j[s];
        indices = append(indices, i);
        b2j[s] = indices;
    }

    m.bJunk = new map<@string, EmptyStruct>{};
    if (m.IsJunk != nil) {
        var junk = m.bJunk;
        foreach (var (s, _) in b2j) {
            if (m.IsJunk(s)) {
                junk[s] = new EmptyStruct();
            }
        }
        foreach (var (s, _) in junk) {
            delete(b2j, s);
        }
    }

    var popular = new map<@string, EmptyStruct>{};
    nint n = len(m.b);
    if (m.autoJunk && n >= 200) {
        nint ntest = n / 100 + 1;
        foreach (var (s, indices) in b2j) {
            if (len(indices) > ntest) {
                popular[s] = new EmptyStruct();
            }
        }
        foreach (var (s, _) in popular) {
            delete(b2j, s);
        }
    }
    m.bPopular = popular;
    m.b2j = b2j;
}

internal static bool isBJunk⁔(/*this*/ ref SequenceMatcher m, @string s) {
    var (_, ok) = m.bJunk[s, ꟷ];
    return ok;
}

internal static Match findLongestMatch⁔(/*this*/ ref SequenceMatcher m, nint alo, nint ahi, nint blo, nint bhi) {
    nint besti = alo;
    nint bestj = blo;
    nint bestsize = 0;

    var j2len = new map<nint, nint>{};
    for (nint i = alo; i != ahi; i++) {
        var newj2len = new map<nint, nint>{};
        foreach (var (_, j) in range(m.b2j[m.a[i]])) {
            if (j < blo) {
                continue;
            }
            if (j >= bhi) {
                break;
            }
            nint k = j2len[j - 1] + 1;
            newj2len[j] = k;
            if (k > bestsize) {
                (besti, bestj, bestsize) = (i - k + 1, j - k + 1, k);
            }
        }
        j2len = newj2len;
    }

    while (besti > alo && bestj > blo && !m.isBJunk(m.b[bestj - 1]) && m.a[besti - 1] == m.b[bestj - 1]) {
        (besti, bestj, bestsize) = (besti - 1, bestj - 1, bestsize + 1);
    }
    while (besti + bestsize < ahi && bestj + bestsize < bhi && !m.isBJunk(m.b[bestj + bestsize]) && m.a[besti + bestsize] == m.b[bestj + bestsize]) {
        bestsize += 1;
    }

    while (besti > alo && bestj > blo && m.isBJunk(m.b[bestj - 1]) && m.a[besti - 1] == m.b[bestj - 1]) {
        (besti, bestj, bestsize) = (besti - 1, bestj - 1, bestsize + 1);
    }
    while (besti + bestsize < ahi && bestj + bestsize < bhi && m.isBJunk(m.b[bestj + bestsize]) && m.a[besti + bestsize] == m.b[bestj + bestsize]) {
        bestsize += 1;
    }

    return new Match(A: besti, B: bestj, Size: bestsize);
}

internal static slice<Match> GetMatchingBlocks⁔(/*this*/ ж<SequenceMatcher> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    if (m.matchingBlocks != nil) {
        return m.matchingBlocks;
    }

    ref var matchBlocks = ref heap<Func<nint, nint, nint, nint, slice<Match>, slice<Match>>>(out var ᏑmatchBlocks);
    matchBlocks = [GoFunc("(*SequenceMatcher).GetMatchingBlocks.func1")] (nint alo, nint ahi, nint blo, nint bhi, slice<Match> matchedΔ1) => {
        var match = Ꮡm.Value.findLongestMatch(alo, ahi, blo, bhi);
        nint i = match.A;
        nint j = match.B;
        nint k = match.Size;
        if (match.Size > 0) {
            if (alo < i && blo < j) {
                matchedΔ1 = ᏑmatchBlocks.ValueSlot(alo, i, blo, j, matchedΔ1);
            }
            matchedΔ1 = append(matchedΔ1, match);
            if (i + k < ahi && j + k < bhi) {
                matchedΔ1 = ᏑmatchBlocks.ValueSlot(i + k, ahi, j + k, bhi, matchedΔ1);
            }
        }
        return matchedΔ1;
    };
    var matched = matchBlocks(0, len(m.a), 0, len(m.b), default);

    var nonAdjacent = slice<Match>([]);
    nint i1 = 0;
    nint j1 = 0;
    nint k1 = 0;
    foreach (var (_, b) in range(matched)) {
        nint i2 = b.A;
        nint j2 = b.B;
        nint k2 = b.Size;
        if (i1 + k1 == i2 && j1 + k1 == j2) {
            k1 += k2;
        } else {
            if (k1 > 0) {
                nonAdjacent = append(nonAdjacent, new Match(i1, j1, k1));
            }
            (i1, j1, k1) = (i2, j2, k2);
        }
    }
    if (k1 > 0) {
        nonAdjacent = append(nonAdjacent, new Match(i1, j1, k1));
    }

    nonAdjacent = append(nonAdjacent, new Match(len(m.a), len(m.b), 0));
    m.matchingBlocks = nonAdjacent;
    return m.matchingBlocks;
}

internal static slice<OpCode> GetOpCodes⁔(/*this*/ ж<SequenceMatcher> Ꮡm) {
    ref var m = ref Ꮡm.DerefOrNull();

    if (m.opCodes != nil) {
        return m.opCodes;
    }
    nint i = 0;
    nint j = 0;
    var matching = Ꮡm.GetMatchingBlocks();
    var opCodes = new slice<OpCode>(0, len(matching));
    foreach (var (_, mΔ1) in range(matching)) {
        nint ai = mΔ1.A;
        nint bj = mΔ1.B;
        nint size = mΔ1.Size;
        var tag = (byte)0;
        if (i < ai && j < bj) {
            tag = (byte)'r';
        } else if (i < ai) {
            tag = (byte)'d';
        } else if (j < bj) {
            tag = (byte)'i';
        }
        if (tag > 0) {
            opCodes = append(opCodes, new OpCode(tag, i, ai, j, bj));
        }
        (i, j) = (ai + size, bj + size);
        if (size > 0) {
            opCodes = append(opCodes, new OpCode((byte)'e', ai, i, bj, j));
        }
    }
    m.opCodes = opCodes;
    return m.opCodes;
}

internal static slice<slice<OpCode>> GetGroupedOpCodes⁔(/*this*/ ж<SequenceMatcher> Ꮡm, nint n) {
    if (n < 0) {
        n = 3;
    }
    var codes = Ꮡm.GetOpCodes();
    if (len(codes) == 0) {
        codes = [new OpCode((byte)'e', 0, 1, 0, 1)];
    }
    if (codes[0].Tag == 'e') {
        var c = codes[0];
        nint i1 = c.I1;
        nint i2 = c.I2;
        nint j1 = c.J1;
        nint j2 = c.J2;
        codes[0] = new OpCode(c.Tag, max(i1, i2 - n), i2, max(j1, j2 - n), j2);
    }
    if (codes[len(codes) - 1].Tag == 'e') {
        var c = codes[len(codes) - 1];
        nint i1 = c.I1;
        nint i2 = c.I2;
        nint j1 = c.J1;
        nint j2 = c.J2;
        codes[len(codes) - 1] = new OpCode(c.Tag, i1, min(i2, i1 + n), j1, min(j2, j1 + n));
    }
    nint nn = n + n;
    var groups = slice<slice<OpCode>>([]);
    var group = slice<OpCode>([]);
    foreach (var (_, c) in range(codes)) {
        nint i1 = c.I1;
        nint i2 = c.I2;
        nint j1 = c.J1;
        nint j2 = c.J2;
        if (c.Tag == 'e' && i2 - i1 > nn) {
            group = append(group, new OpCode(c.Tag, i1, min(i2, i1 + n),
                j1, min(j2, j1 + n)));
            groups = append(groups, group);
            group = [];
            (i1, j1) = (max(i1, i2 - n), max(j1, j2 - n));
        }
        group = append(group, new OpCode(c.Tag, i1, i2, j1, j2));
    }
    if (len(group) > 0 && !(len(group) == 1 && group[0].Tag == 'e')) {
        groups = append(groups, group);
    }
    return groups;
}

internal static @string formatRangeUnified(nint start, nint stop) {
    nint beginning = start + 1;
    nint length = stop - start;
    if (length == 1) {
        return fmt.Sprintf("%d"u8, beginning);
    }
    if (length == 0) {
        beginning -= 1;
    }
    return fmt.Sprintf("%d,%d"u8, beginning, length);
}

partial struct UnifiedDiff {
    public slice<@string> A;
    public @string FromFile;
    public @string FromDate;
    public slice<@string> B;
    public @string ToFile;
    public @string ToDate;
    public @string Eol;
    public nint Context;
}

public static error WriteUnifiedDiff(io.Writer writer, UnifiedDiff diff) { GoFrame ᒐ = default; try {
    var buf = bufio.NewWriter(writer);
    var bufʗ1 = buf;
    defer(() => bufʗ1.Flush(), ref ᒐ);
    var bufʗ2 = buf;
    [GoFunc("WriteUnifiedDiff.func1")] error wf(@string format, params ꓸꓸꓸany argsʗp) {
        var args = argsʗp;
        var (_, err) = bufʗ2.WriteString(fmt.Sprintf(format, args.ꓸꓸꓸ));
        return err;
    }
    var bufʗ3 = buf;
    [GoFunc("WriteUnifiedDiff.func2")] error ws(@string s) {
        var (_, err) = bufʗ3.WriteString(s);
        return err;
    }

    if (len(diff.Eol) == 0) {
        diff.Eol = "\n";
    }

    var started = false;
    var m = NewMatcher(diff.A, diff.B);
    foreach (var (_, g) in range(m.GetGroupedOpCodes(diff.Context))) {
        if (!started) {
            started = true;
            @string fromDate = "";
            if (len(diff.FromDate) > 0) {
                fromDate = "\t"u8 + diff.FromDate;
            }
            @string toDate = "";
            if (len(diff.ToDate) > 0) {
                toDate = "\t"u8 + diff.ToDate;
            }
            if (diff.FromFile != ""u8 || diff.ToFile != ""u8) {
                var err = wf("--- %s%s%s", diff.FromFile, fromDate, diff.Eol);
                if (err != nil) {
                    return err;
                }
                err = wf("+++ %s%s%s", diff.ToFile, toDate, diff.Eol);
                if (err != nil) {
                    return err;
                }
            }
        }
        var (first, last) = (g[0], g[len(g) - 1]);
        @string range1 = formatRangeUnified(first.I1, last.I2);
        @string range2 = formatRangeUnified(first.J1, last.J2);
        {
            var err = wf("@@ -%s +%s @@%s", range1, range2, diff.Eol); if (err != nil) {
                return err;
            }
        }
        foreach (var (_, c) in range(g)) {
            nint i1 = c.I1;
            nint i2 = c.I2;
            nint j1 = c.J1;
            nint j2 = c.J2;
            if (c.Tag == 'e') {
                foreach (var (_, line) in range(diff.A.slice(i1, i2))) {
                    var err = ws(" "u8 + line); if (err != nil) {
                        return err;
                    }
                }
                continue;
            }
            if (c.Tag == 'r' || c.Tag == 'd') {
                foreach (var (_, line) in range(diff.A.slice(i1, i2))) {
                    var err = ws("-"u8 + line); if (err != nil) {
                        return err;
                    }
                }
            }
            if (c.Tag == 'r' || c.Tag == 'i') {
                foreach (var (_, line) in range(diff.B.slice(j1, j2))) {
                    var err = ws("+"u8 + line); if (err != nil) {
                        return err;
                    }
                }
            }
        }
    }
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static (@string, error) GetUnifiedDiffString(UnifiedDiff diff) {
    var w = Ꮡ(new bytes.Buffer());
    var err = WriteUnifiedDiff(new bytes_BufferжWriter(w), diff);
    return ((@string)w.Bytes(), err);
}

internal static @string formatRangeContext(nint start, nint stop) {
    nint beginning = start + 1;
    nint length = stop - start;
    if (length == 0) {
        beginning -= 1;
    }
    if (length <= 1) {
        return fmt.Sprintf("%d"u8, beginning);
    }
    return fmt.Sprintf("%d,%d"u8, beginning, beginning + length - 1);
}

public static slice<@string> SplitLines(@string s) {
    var lines = strings.SplitAfter(s, "\n");
    lines[len(lines) - 1] += "\n"u8;
    return lines;
}

} // end difflib_package
