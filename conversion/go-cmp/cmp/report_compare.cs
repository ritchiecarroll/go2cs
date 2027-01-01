// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;

partial class cmp_package {

internal static UntypedInt numContextRecords => 2;

public partial struct diffMode /*num:byte*/;

internal static diffMode diffUnknown => 0;
internal static diffMode diffIdentical => /* ' ' */ 32;
internal static diffMode diffRemoved => /* '-' */ 45;
internal static diffMode diffInserted => /* '+' */ 43;

public partial struct typeMode /*num:nint*/;

internal static typeMode emitType => /* iota */ 0;
internal static typeMode elideType => 1;
internal static typeMode autoType => 2;

partial struct formatOptions {
    public diffMode DiffMode;
    public typeMode TypeMode;
    /*embed*/ internal formatValueOptions formatValueOptions;
}

internal static formatOptions WithDiffMode⁔(/*this*/ formatOptions opts, diffMode d) {
    opts.DiffMode = d;
    return opts;
}
internal static formatOptions WithTypeMode⁔(/*this*/ formatOptions opts, typeMode t) {
    opts.TypeMode = t;
    return opts;
}
internal static formatOptions WithVerbosity⁔(/*this*/ formatOptions opts, nint level) {
    opts.VerbosityLevel = level;
    opts.LimitVerbosity = true;
    return opts;
}
internal static nuint verbosity⁔(/*this*/ formatOptions opts) {
    switch (ᐧ) {
    case {} when opts.VerbosityLevel is < 0: {
        return 0;
    }
    case {} when opts.VerbosityLevel is > 16: {
        return 16;
    }
    default: {
        return (nuint)opts.VerbosityLevel;
    }}

}

internal static UntypedInt maxVerbosityPreset => 6;

internal static formatOptions verbosityPreset(formatOptions opts, nint i) {
    opts.VerbosityLevel = (nint)opts.verbosity() + 2 * i;
    if (i > 0) {
        opts.AvoidStringer = true;
    }
    if (i >= maxVerbosityPreset) {
        opts.PrintAddresses = true;
        opts.QualifiedNames = true;
    }
    return opts;
}

internal static textNode /*out*/ FormatDiff⁔(/*this*/ formatOptions opts, ж<valueNode> Ꮡv, ж<pointerReferences> Ꮡptrs) { textNode @out = default; GoFrame ᒐ = default; try {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var ptrs = ref Ꮡptrs.DerefOrNull();

    if (opts.DiffMode == diffIdentical) {
        opts = opts.WithVerbosity(1);
    } else if (opts.verbosity() < 3) {
        opts = opts.WithVerbosity(3);
    }

    if (opts.CanFormatDiffSlice(Ꮡv)) {
        @out = opts.FormatDiffSlice(Ꮡv); goto ᒐdone;
    }

    reflect.Kind parentKind = default;
    if (v.parent != nil && v.parent.TransformerName == ""u8) {
        parentKind = v.parent.Type.Kind();
    }

    var isBytes = v.Type.Kind() == reflect.Slice && AreEqual(v.Type.Elem(), byteType);
    var isEqualBytes = isBytes && v.NumDiff + v.NumIgnored + v.NumTransformed == 0;
    if (v.MaxDepth == 0 || isEqualBytes) {
        switch (opts.DiffMode) {
        case var ᴛ when ᴛ == diffUnknown || ᴛ == diffIdentical: {
            if (v.NumDiff == 0) {
                var outxΔ1 = opts.FormatValue(v.ValueX, parentKind, Ꮡptrs);
                var outyΔ1 = opts.FormatValue(v.ValueY, parentKind, Ꮡptrs);
                if (v.NumIgnored > 0 && v.NumSame == 0) {
                    @out = textEllipsis; goto ᒐdone;
                } else if (outxΔ1.Len() < outyΔ1.Len()) {
                    @out = outxΔ1; goto ᒐdone;
                } else {
                    @out = outyΔ1; goto ᒐdone;
                }
            }

            assert(opts.DiffMode == diffUnknown);
            textList list = default;
            var outx = opts.WithTypeMode(elideType).FormatValue(v.ValueX, parentKind, Ꮡptrs);
            var outy = opts.WithTypeMode(elideType).FormatValue(v.ValueY, parentKind, Ꮡptrs);
            for (nint i = 0; i <= maxVerbosityPreset && outx != nil && outy != nil && outx.Equal(outy); i++) {
                var opts2 = verbosityPreset(opts, i).WithTypeMode(elideType);
                outx = opts2.FormatValue(v.ValueX, parentKind, Ꮡptrs);
                outy = opts2.FormatValue(v.ValueY, parentKind, Ꮡptrs);
            }
            if (outx != nil) {
                list = append(list, new textRecord(Diff: (rune)'-', Value: outx));
            }
            if (outy != nil) {
                list = append(list, new textRecord(Diff: (rune)'+', Value: outy));
            }
            @out = opts.WithTypeMode(emitType).FormatType(v.Type, list); goto ᒐdone;
        }
        case var ᴛ when ᴛ == diffRemoved: {
            @out = opts.FormatValue(v.ValueX, parentKind, Ꮡptrs); goto ᒐdone;
        }
        case var ᴛ when ᴛ == diffInserted: {
            @out = opts.FormatValue(v.ValueY, parentKind, Ꮡptrs); goto ᒐdone;
        }
        default: {
            throw panic("invalid diff mode");
            break;
        }}

    }

    if (parentKind == reflect.Slice) {
        ref var ptrRefs = ref heap<array<github.com.google.go_cmp.cmp.@internal.value_package.Pointer>>(ptrs.PushPair(v.ValueX, v.ValueY, opts.DiffMode, true), out var ᏑptrRefs);
        defer(Ꮡptrs.Pop, ref ᒐ);
        var ptrRefsʗ1 = ptrRefs;
        defer([GoFunc("formatOptions.FormatDiff.func1")] () => {
            @out = wrapTrunkReferences(ptrRefsʗ1, @out);
        }, ref ᒐ);
    }

    if (v.TransformerName != ""u8) {
        var outΔ1 = opts.WithTypeMode(emitType).FormatDiff(v.Value, Ꮡptrs);
        outΔ1 = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "Inverse("u8 + v.TransformerName + ", "u8, Value: outΔ1, Suffix: ")")));
        @out = opts.FormatType(v.Type, outΔ1); goto ᒐdone;
    } else {
        {
            reflect.Kind k = v.Type.Kind();
            switch (k) {
            case var ᴛ when ᴛ == reflect.Struct || ᴛ == reflect.Array || ᴛ == reflect.Slice: {
                @out = opts.formatDiffList(v.Records, k, Ꮡptrs);
                @out = opts.FormatType(v.Type, @out);
                break;
            }
            case var ᴛ when ᴛ == reflect.Map: {
                var ptrRefs = ptrs.PushPair(v.ValueX, v.ValueY, opts.DiffMode, false);
                defer(Ꮡptrs.Pop, ref ᒐ);

                @out = opts.formatDiffList(v.Records, k, Ꮡptrs);
                @out = wrapTrunkReferences(ptrRefs, @out);
                @out = opts.FormatType(v.Type, @out);
                break;
            }
            case var ᴛ when ᴛ == reflect.Ptr: {
                var ptrRefs = ptrs.PushPair(v.ValueX, v.ValueY, opts.DiffMode, false);
                defer(Ꮡptrs.Pop, ref ᒐ);

                @out = opts.FormatDiff(v.Value, Ꮡptrs);
                @out = wrapTrunkReferences(ptrRefs, @out);
                @out = new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "&", Value: @out)));
                break;
            }
            case var ᴛ when ᴛ == reflect.Interface: {
                @out = opts.WithTypeMode(emitType).FormatDiff(v.Value, Ꮡptrs);
                break;
            }
            default: {
                throw panic(fmt.Sprintf("%v cannot have children"u8, k));
                break;
            }}
        }

        goto ᒐdone;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return @out; }

internal static textNode formatDiffList⁔(/*this*/ formatOptions opts, slice<reportRecord> recs, reflect.Kind k, ж<pointerReferences> ptrs) {
    var keysᴷ = new stackAppend<reflect.Value>();

    @string name = default;
    Func<reflect.Value, @string> formatKey = default;
    switch (k) {
    case var ᴛ when ᴛ == reflect.Struct: {
        name = "field";
        opts = opts.WithTypeMode(autoType);
        formatKey = [GoFunc("formatOptions.formatDiffList.func1")] @string (reflect.Value v) => v.String();
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Array: {
        name = "element";
        opts = opts.WithTypeMode(elideType);
        formatKey = [GoFunc("formatOptions.formatDiffList.func2")] @string (reflect.Value _) => "";
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        name = "entry";
        opts = opts.WithTypeMode(elideType);
        formatKey = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("formatOptions.formatDiffList.func3")] @string (reflect.Value v) => formatMapKey(v, false, ptrs);
        break;
    }}

    nint maxLen = -1;
    if (opts.LimitVerbosity) {
        if (opts.DiffMode == diffIdentical) {
            maxLen = ((((nint)1).Lsh(opts.verbosity())) >> 1) << 2;
        } else {
            maxLen = (((nint)1).Lsh(opts.verbosity())) << 1;
        }
        opts.VerbosityLevel--;
    }

    switch (opts.DiffMode) {
    case var ᴛ when ᴛ == diffIdentical || ᴛ == diffRemoved || ᴛ == diffInserted: {
        textList listΔ2 = default;
        bool deferredEllipsis = default;
        foreach (var (_, r) in range(recs)) {
            if (len(listΔ2) == maxLen) {
                deferredEllipsis = true;
                break;
            }

            if (k == reflect.Struct) {
                bool isZero = default;
                switch (opts.DiffMode) {
                case var ᴛ2 when ᴛ2 == diffIdentical: {
                    isZero = r.Value.ValueX.IsZero() || r.Value.ValueY.IsZero();
                    break;
                }
                case var ᴛ2 when ᴛ2 == diffRemoved: {
                    isZero = r.Value.ValueX.IsZero();
                    break;
                }
                case var ᴛ2 when ᴛ2 == diffInserted: {
                    isZero = r.Value.ValueY.IsZero();
                    break;
                }}

                if (isZero) {
                    continue;
                }
            }
            if (r.Value.NumIgnored > 0 && r.Value.NumSame + r.Value.NumDiff == 0) {
                deferredEllipsis = !(k == reflect.Slice || k == reflect.Array);
                if (!deferredEllipsis) {
                    listΔ2.AppendEllipsis(new diffStats());
                }
                continue;
            }
            var @out = opts.FormatDiff(r.Value, ptrs); if (@out != nil) {
                var evalᴛ1 = formatKey(r.Key);
                listΔ2 = append(listΔ2, new textRecord(Key: evalᴛ1, Value: @out));
            }
        }
        if (deferredEllipsis) {
            listΔ2.AppendEllipsis(new diffStats());
        }
        return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: listΔ2, Suffix: "}")));
    }
    case var ᴛ when ᴛ == diffUnknown: {
        break;
    }
    default: {
        throw panic("invalid diff mode");
        break;
    }}

    nint numDiffs = default;
    textList list = default;
    slice<reflect.Value> keys = default;
    var groups = coalesceAdjacentRecords(name, recs);
    var maxGroup = new diffStats(Name: name);
    foreach (var (i, vᴛ1) in range(groups)) {
        var ds = vᴛ1;

        if (maxLen >= 0 && numDiffs >= maxLen) {
            maxGroup = maxGroup.Append(ds);
            continue;
        }

        if (ds.NumDiff() == 0) {
            nint numLo = default, numHi = default;
            nint numEqual = ds.NumIgnored + ds.NumIdentical;
            while (numLo < numContextRecords && numLo + numHi < numEqual && i != 0) {
                var r = recs[numLo].Value; if (r.NumIgnored > 0 && r.NumSame + r.NumDiff == 0) {
                    break;
                }
                numLo++;
            }
            while (numHi < numContextRecords && numLo + numHi < numEqual && i != len(groups) - 1) {
                var r = recs[numEqual - numHi - 1].Value; if (r.NumIgnored > 0 && r.NumSame + r.NumDiff == 0) {
                    break;
                }
                numHi++;
            }
            if (numEqual - (numLo + numHi) == 1 && ds.NumIgnored == 0) {
                numHi++;
            }

            foreach (var (_, r) in range(recs.slice(0, numLo))) {
                var @out = opts.WithDiffMode(diffIdentical).FormatDiff(r.Value, ptrs);
                var evalᴛ2 = formatKey(r.Key);
                list = append(list, new textRecord(Key: evalᴛ2, Value: @out));
                keys = append(keysᴷ, keys, r.Key);
            }
            if (numEqual > numLo + numHi) {
                ds.NumIdentical -= numLo + numHi;
                list.AppendEllipsis(ds);
                while (len(keys) < len(list)) {
                    keys = append(keys, new reflect.Value());
                }
            }
            foreach (var (_, r) in range(recs.slice(numEqual - numHi, numEqual))) {
                var @out = opts.WithDiffMode(diffIdentical).FormatDiff(r.Value, ptrs);
                var evalᴛ3 = formatKey(r.Key);
                list = append(list, new textRecord(Key: evalᴛ3, Value: @out));
                keys = append(keys, r.Key);
            }
            recs = recs.slice(numEqual);
            continue;
        }

        foreach (var (_, r) in range(recs.slice(0, ds.NumDiff()))) {
            switch (ᐧ) {
            case {} when opts.CanFormatDiffSlice(r.Value): {
                var @out = opts.FormatDiffSlice(r.Value);
                var evalᴛ4 = formatKey(r.Key);
                list = append(list, new textRecord(Key: evalᴛ4, Value: @out));
                keys = append(keys, r.Key);
                break;
            }
            case {} when r.Value.NumChildren == r.Value.MaxDepth: {
                var outx = opts.WithDiffMode(diffRemoved).FormatDiff(r.Value, ptrs);
                var outy = opts.WithDiffMode(diffInserted).FormatDiff(r.Value, ptrs);
                for (nint iΔ2 = 0; iΔ2 <= maxVerbosityPreset && outx != nil && outy != nil && outx.Equal(outy); iΔ2++) {
                    var opts2 = verbosityPreset(opts, iΔ2);
                    outx = opts2.WithDiffMode(diffRemoved).FormatDiff(r.Value, ptrs);
                    outy = opts2.WithDiffMode(diffInserted).FormatDiff(r.Value, ptrs);
                }
                if (outx != nil) {
                    var evalᴛ5 = formatKey(r.Key);
                    list = append(list, new textRecord(Diff: diffRemoved, Key: evalᴛ5, Value: outx));
                    keys = append(keys, r.Key);
                }
                if (outy != nil) {
                    var evalᴛ6 = formatKey(r.Key);
                    list = append(list, new textRecord(Diff: diffInserted, Key: evalᴛ6, Value: outy));
                    keys = append(keys, r.Key);
                }
                break;
            }
            default: {
                var @out = opts.FormatDiff(r.Value, ptrs);
                var evalᴛ7 = formatKey(r.Key);
                list = append(list, new textRecord(Key: evalᴛ7, Value: @out));
                keys = append(keys, r.Key);
                break;
            }}

        }
        recs = recs.slice(ds.NumDiff());
        numDiffs += ds.NumDiff();
    }
    if (maxGroup.IsZero()) {
        assert(len(recs) == 0);
    } else {
        list.AppendEllipsis(maxGroup);
        while (len(keys) < len(list)) {
            keys = append(keys, new reflect.Value());
        }
    }
    assert(len(list) == len(keys));

    if (k == reflect.Map) {
        bool ambiguous = default;
        var seenKeys = new map<@string, reflect.Value>{};
        foreach (var (i, currKey) in range(keys)) {
            if (currKey.IsValid()) {
                @string strKey = list[i].Key;
                var (prevKey, seen) = seenKeys[strKey, ꟷ];
                if (seen && prevKey.CanInterface() && currKey.CanInterface()) {
                    ambiguous = !AreEqual(prevKey.Interface(), currKey.Interface());
                    if (ambiguous) {
                        break;
                    }
                }
                seenKeys[strKey] = currKey;
            }
        }
        if (ambiguous) {
            foreach (var (i, kΔ1) in range(keys)) {
                if (kΔ1.IsValid()) {
                    var evalᴛ8 = formatMapKey(kΔ1, true, ptrs);
                    list[i].Key = evalᴛ8;
                }
            }
        }
    }

    return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: "{", Value: list, Suffix: "}")));
}

internal static slice<diffStats> /*groups*/ coalesceAdjacentRecords(@string name, slice<reportRecord> recs) {
    ref var groups = ref heap<slice<diffStats>>(out var Ꮡgroups);

    nint prevCase = default;
    [GoFunc("coalesceAdjacentRecords.func1")] ж<diffStats> lastStats(nint i) {
        if (prevCase != i) {
            Ꮡgroups.ValueSlot = append(Ꮡgroups.ValueSlot, new diffStats(Name: name));
            prevCase = i;
        }
        return Ꮡ(Ꮡgroups.ValueSlot, len(Ꮡgroups.ValueSlot) - 1);
    }
    foreach (var (_, r) in range(recs)) {
        var rv = r.Value;
        switch (ᐧ) {
        case {} when rv.NumIgnored > 0 && rv.NumSame + rv.NumDiff == 0: {
            lastStats(1).NumIgnored++;
            break;
        }
        case {} when rv.NumDiff is 0: {
            lastStats(1).NumIdentical++;
            break;
        }
        case {} when rv.NumDiff > 0 && !rv.ValueY.IsValid(): {
            lastStats(2).NumRemoved++;
            break;
        }
        case {} when rv.NumDiff > 0 && !rv.ValueX.IsValid(): {
            lastStats(2).NumInserted++;
            break;
        }
        default: {
            lastStats(2).NumModified++;
            break;
        }}

    }
    return groups;
}

} // end cmp_package
