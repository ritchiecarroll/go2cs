// Copyright 2020, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using flags = go.github.com.google.go_cmp.cmp.@internal.flags_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;
using go.github.com.google.go_cmp.cmp.@internal;

partial class cmp_package {

internal static readonly @string pointerDelimPrefix = "⟪"u8;
internal static readonly @string pointerDelimSuffix = "⟫"u8;

internal static @string formatPointer(value.Pointer p, bool withDelims) {
    var v = p.Uintptr();
    if (flags.Deterministic) {
        v = 0xdeadf00fU;
    }
    if (withDelims) {
        return pointerDelimPrefix + formatHex((uint64)v) + pointerDelimSuffix;
    }
    return formatHex((uint64)v);
}

/*[2]*/ partial struct pointerReferences /*[]array<global::go.github.com.google.go_cmp.cmp.@internal.value_package.Pointer>*/;

internal static /*[2]*/ array<value.Pointer> /*pp*/ PushPair⁔(/*this*/ ref pointerReferences ps, reflect.Value vx, reflect.Value vy, diffMode d, bool deref) {
    array<value.Pointer> pp = new(2);

    if (deref && vx.IsValid()) {
        vx = vx.Addr();
    }
    if (deref && vy.IsValid()) {
        vy = vy.Addr();
    }
    switch (d) {
    case var ᴛ when ᴛ == diffUnknown || ᴛ == diffIdentical: {
        pp.Assign(array<value.Pointer>([value.PointerOf(vx), value.PointerOf(vy)]));
        break;
    }
    case var ᴛ when ᴛ == diffRemoved: {
        pp.Assign(array<value.Pointer>([value.PointerOf(vx), new value.Pointer()]));
        break;
    }
    case var ᴛ when ᴛ == diffInserted: {
        pp.Assign(array<value.Pointer>([new value.Pointer(), value.PointerOf(vy)]));
        break;
    }}

    ps = append(ps, pp.Clone());
    return pp.Clone();
}

internal static (value.Pointer p, bool seen) Push⁔(/*this*/ ref pointerReferences ps, reflect.Value v) {
    value.Pointer p = default;

    p = value.PointerOf(v);
    foreach (var (_, vᴛ1) in range<array<value.Pointer>>(ps)) {
        var pp = vᴛ1.Clone();

        if (p == pp[0] || p == pp[1]) {
            return (p, true);
        }
    }
    ps = append(ps, array<value.Pointer>([p, p]));
    return (p, false);
}

internal static void Pop⁔(/*this*/ ref pointerReferences ps) {
    ps = (ps).slice(0, len(ps) - 1);
}

partial struct trunkReferences {
    internal array<value.Pointer> pp = new(2);
}

partial struct trunkReference {
    internal value.Pointer p;
}

partial struct leafReference {
    internal value.Pointer p;
}

internal static textNode wrapTrunkReferences(/*[2]*/ array<value.Pointer> pp, textNode s) {
    pp = pp.Clone();

    switch (ᐧ) {
    case {} when pp[0].IsNil(): {
        return new textWrapжtextNode(Ꮡ(new textWrap(Value: s, Metadata: new trunkReference(pp[1]))));
    }
    case {} when pp[1].IsNil(): {
        return new textWrapжtextNode(Ꮡ(new textWrap(Value: s, Metadata: new trunkReference(pp[0]))));
    }
    case {} when pp[0] == pp[1]: {
        return new textWrapжtextNode(Ꮡ(new textWrap(Value: s, Metadata: new trunkReference(pp[0]))));
    }
    default: {
        return new textWrapжtextNode(Ꮡ(new textWrap(Value: s, Metadata: new trunkReferences(pp.Clone()))));
    }}

}
internal static textNode wrapTrunkReference(value.Pointer p, bool printAddress, textNode s) {
    ref var prefix = ref heap(new @string(), out var Ꮡprefix);
    if (printAddress) {
        prefix = formatPointer(p, true);
    }
    return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: prefix, Value: s, Metadata: new trunkReference(p))));
}
internal static textNode makeLeafReference(value.Pointer p, bool printAddress) {
    var @out = Ꮡ(new textWrap(Prefix: "(", Value: textEllipsis, Suffix: ")"));
    ref var prefix = ref heap(new @string(), out var Ꮡprefix);
    if (printAddress) {
        prefix = formatPointer(p, true);
    }
    return new textWrapжtextNode(Ꮡ(new textWrap(Prefix: prefix, Value: new textWrapжtextNode(@out), Metadata: new leafReference(p))));
}

internal static void resolveReferences(textNode s) {
    ref var walkNodes = ref heap<Action<textNode, Action<textNode>>>(out var ᏑwalkNodes);
    walkNodes = [GoFunc("resolveReferences.func1")] (textNode sΔ1, Action<textNode> f) => {
        f(sΔ1);
        switch (sΔ1.type()) {
        case ж<textWrap> sΔ2: {
            ᏑwalkNodes.ValueSlot((~sΔ2).Value, f);
            break;
        }
        case textList sΔ2: {
            foreach (var (_, r) in range<textRecord>(sΔ2)) {
                ᏑwalkNodes.ValueSlot(r.Value, f);
            }
            break;
        }}
    };

    ref var trunks = ref heap<slice<ж<textWrap>>>(out var Ꮡtrunks);
    ref var leaves = ref heap<slice<ж<textWrap>>>(out var Ꮡleaves);
    walkNodes(s, [GoFunc("resolveReferences.func2")] (textNode sΔ3) => {
        var (sΔ4, ok) = sΔ3._<ж<textWrap>>(ᐧ); if (ok) {
            switch (sΔ4.Metadata.type()) {
            case leafReference: {
                Ꮡleaves.ValueSlot = append(Ꮡleaves.ValueSlot, sΔ4);
                break;
            }
            case trunkReference _:
            case trunkReferences _: {
                Ꮡtrunks.ValueSlot = append(Ꮡtrunks.ValueSlot, sΔ4);
                break;
            }}

        }
    });

    if (len(leaves) == 0) {
        return;
    }

    var leafPtrs = new map<value.Pointer, bool>();
    foreach (var (_, leaf) in range(leaves)) {
        leafPtrs[leaf.Metadata._<leafReference>().p] = true;
    }

    var pairedTrunkPtrs = new map<value.Pointer, value.Pointer>();
    var pairedTrunkPtrsʗ1 = pairedTrunkPtrs;
    [GoFunc("resolveReferences.func3")] void unpair(value.Pointer p) {
        if (!pairedTrunkPtrsʗ1[p].IsNil()) {
            pairedTrunkPtrsʗ1[pairedTrunkPtrsʗ1[p]] = new value.Pointer();
        }
        pairedTrunkPtrsʗ1[p] = new value.Pointer();
    }
    foreach (var (_, trunk) in range(trunks)) {
        switch (trunk.Metadata.type()) {
        case trunkReference p: {
            unpair(p.p);
            break;
        }
        case trunkReferences p: {
            p = p.ΔClone();
            var (p0, ok0) = pairedTrunkPtrs[p.pp[0], ꟷ];
            var (p1, ok1) = pairedTrunkPtrs[p.pp[1], ꟷ];
            switch (ᐧ) {
            case {} when !ok0 && !ok1: {
                pairedTrunkPtrs[p.pp[0]] = p.pp[1];
                pairedTrunkPtrs[p.pp[1]] = p.pp[0];
                break;
            }
            case {} when ok0 && ok1 && p0 == p.pp[1] && p1 == p.pp[0]: {
                break;
            }
            default: {
                unpair(p.pp[0]);
                unpair(p.pp[1]);
                break;
            }}

            break;
        }}
    }

    nuint nextID = default;
    var ptrIDs = new map<value.Pointer, nuint>();
    [GoFunc("resolveReferences.func4")] nuint newID() {
        nuint id = nextID;
        nextID++;
        return id;
    }
    foreach (var (_, trunk) in range(trunks)) {
        switch (trunk.Metadata.type()) {
        case trunkReference p: {
            var print = leafPtrs[p.p]; if (print) {
                var (id, ok) = ptrIDs[p.p, ꟷ];
                if (!ok) {
                    id = newID();
                    ptrIDs[p.p] = id;
                }
                var evalᴛ1 = formatReference(id);
                trunk.Prefix = updateReferencePrefix(trunk.Prefix, evalᴛ1);
            }
            break;
        }
        case trunkReferences p: {
            p = p.ΔClone();
            var print0 = leafPtrs[p.pp[0]];
            var print1 = leafPtrs[p.pp[1]];
            if (print0 || print1) {
                var (id0, ok0) = ptrIDs[p.pp[0], ꟷ];
                var (id1, ok1) = ptrIDs[p.pp[1], ꟷ];
                var isPair = pairedTrunkPtrs[p.pp[0]] == p.pp[1] && pairedTrunkPtrs[p.pp[1]] == p.pp[0];
                if (isPair) {
                    nuint id = default;
                    assert(ok0 == ok1);
                    if (ok0) {
                        assert(id0 == id1);
                        id = id0;
                    } else {
                        id = newID();
                        ptrIDs[p.pp[0]] = id;
                        ptrIDs[p.pp[1]] = id;
                    }
                    var evalᴛ2 = formatReference(id);
                    trunk.Prefix = updateReferencePrefix(trunk.Prefix, evalᴛ2);
                } else {
                    if (print0 && !ok0) {
                        id0 = newID();
                        ptrIDs[p.pp[0]] = id0;
                    }
                    if (print1 && !ok1) {
                        id1 = newID();
                        ptrIDs[p.pp[1]] = id1;
                    }
                    switch (ᐧ) {
                    case {} when print0 && print1: {
                        var evalᴛ3 = formatReference(id0);
                        var evalᴛ4 = formatReference(id1);
                        trunk.Prefix = updateReferencePrefix(trunk.Prefix, evalᴛ3 + ","u8 + evalᴛ4);
                        break;
                    }
                    case {} when print0: {
                        var evalᴛ5 = formatReference(id0);
                        trunk.Prefix = updateReferencePrefix(trunk.Prefix, evalᴛ5);
                        break;
                    }
                    case {} when print1: {
                        var evalᴛ6 = formatReference(id1);
                        trunk.Prefix = updateReferencePrefix(trunk.Prefix, evalᴛ6);
                        break;
                    }}

                }
            }
            break;
        }}
    }

    foreach (var (_, leaf) in range(leaves)) {
        var (id, ok) = ptrIDs[leaf.Metadata._<leafReference>().p, ꟷ]; if (ok) {
            var evalᴛ7 = formatReference(id);
            leaf.Prefix = updateReferencePrefix(leaf.Prefix, evalᴛ7);
        }
    }
}

internal static @string formatReference(nuint id) {
    return fmt.Sprintf("ref#%d"u8, id);
}

internal static @string updateReferencePrefix(@string prefix, @string @ref) {
    if (prefix == ""u8) {
        return pointerDelimPrefix + @ref + pointerDelimSuffix;
    }
    @string suffix = strings.TrimPrefix(prefix, pointerDelimPrefix);
    return pointerDelimPrefix + @ref + ": "u8 + suffix;
}

} // end cmp_package
