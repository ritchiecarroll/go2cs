// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using unicode = unicode_package;
using utf8 = go.unicode.utf8_package;
using value = go.github.com.google.go_cmp.cmp.@internal.value_package;
using go.github.com.google.go_cmp.cmp.@internal;
using go.unicode;

partial class cmp_package {

partial struct Path /*[]PathStep*/;

partial interface PathStep :
    fmt.Stringer
{
    reflect.Type Type();
    (reflect.Value vx, reflect.Value vy) Values();
}

internal static PathStep _ᴛ2ʗ = new StructField();
internal static PathStep _ᴛ3ʗ = new SliceIndex();
internal static PathStep _ᴛ4ʗ = new MapIndex();
internal static PathStep _ᴛ5ʗ = new Indirect();
internal static PathStep _ᴛ6ʗ = new TypeAssertion();
internal static PathStep _ᴛ7ʗ = new Transform();

internal static void push⁔(/*this*/ ref Path pa, PathStep s) {
    pa = append(pa, s);
}

internal static void pop⁔(/*this*/ ref Path pa) {
    pa = (pa).slice(0, len(pa) - 1);
}

internal static PathStep Last⁔(/*this*/ Path pa) {
    return pa.Index(-1);
}

internal static PathStep Index⁔(/*this*/ Path pa, nint i) {
    if (i < 0) {
        i = len(pa) + i;
    }
    if (i < 0 || i >= len(pa)) {
        return new pathStep();
    }
    return pa[i];
}

internal static @string String⁔(/*this*/ Path pa) {
    var ssᴷ = new stackAppend<@string>();

    slice<@string> ss = default;
    foreach (var (_, s) in range<PathStep>(pa)) {
        var (_, ok) = s._<StructField>(ᐧ); if (ok) {
            ss = append(ssᴷ, ss, s.String());
        }
    }
    return strings.TrimPrefix(strings.Join(ss, ""), ".");
}

internal static @string GoString⁔(/*this*/ Path pa) {
    var ssPreᴷ = new stackAppend<@string>();
    var ssPostᴷ = new stackAppend<@string>();

    slice<@string> ssPre = default, ssPost = default;
    nint numIndirect = default;
    foreach (var (i, s) in range<PathStep>(pa)) {
        PathStep nextStep = default;
        if (i + 1 < len(pa)) {
            nextStep = pa[i + 1];
        }
        switch (s.type()) {
        case Indirect sΔ1: {
            numIndirect++;
            @string pPre = "(";
            @string pPost = ")";
            switch (nextStep.type()) {
            case Indirect: {
                continue;
                break;
            }
            case StructField: {
                numIndirect--;
                break;
            }
            case null: {
                (pPre, pPost) = ("", "");
                break;
            }}

            if (numIndirect > 0) {
                ssPre = append(ssPreᴷ, ssPre, pPre + strings.Repeat("*", numIndirect));
                ssPost = append(ssPostᴷ, ssPost, pPost);
            }
            numIndirect = 0;
            continue;
            break;
        }
        case Transform sΔ1: {
            ssPre = append(ssPre, sΔ1.trans.name + "("u8);
            ssPost = append(ssPost, (@string)")");
            continue;
            break;
        }}
        ssPost = append(ssPost, s.String());
    }
    for ((nint i, nint j) = (0, len(ssPre) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        (ssPre[i], ssPre[j]) = (ssPre[j], ssPre[i]);
    }
    return strings.Join(ssPre, "") + strings.Join(ssPost, "");
}

partial struct pathStep {
    internal reflect.Type typ;
    internal reflect.Value vx, vy;
}

internal static reflect.Type Type⁔(/*this*/ pathStep ps) { return ps.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ pathStep ps) { return (ps.vx, ps.vy); }
internal static @string String⁔(/*this*/ pathStep ps) {
    if (ps.typ == nil) {
        return "<nil>";
    }
    @string s = value.TypeString(ps.typ, false);
    if (s == ""u8 || strings.ContainsAny(s, "{}\n")) {
        return "root";
    }
    return fmt.Sprintf("{%s}"u8, s);
}

partial struct StructField {
    /*embed*/ internal ж<structField> structField;
}
partial struct structField {
    /*embed*/ internal pathStep pathStep;
    internal @string name;
    internal nint idx;
    internal bool unexported;
    internal bool mayForce;
    internal bool paddr;
    internal reflect.Value pvx, pvy;
    internal reflect.StructField field;
}

internal static reflect.Type Type⁔(/*this*/ StructField sf) { return sf.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ StructField sf) {
    reflect.Value vx = new(nil);
    reflect.Value vy = new(nil);

    if (!sf.unexported) {
        return (sf.vx, sf.vy);
    }

    if (sf.mayForce) {
        vx = retrieveUnexportedField(sf.pvx, sf.field, sf.paddr);
        vy = retrieveUnexportedField(sf.pvy, sf.field, sf.paddr);
        return (vx, vy);
    }
    return (sf.vx, sf.vy);
}
internal static @string String⁔(/*this*/ StructField sf) { return fmt.Sprintf(".%s"u8, sf.name); }

internal static @string Name⁔(/*this*/ StructField sf) { return sf.name; }

internal static nint Index⁔(/*this*/ StructField sf) { return sf.idx; }

partial struct SliceIndex {
    /*embed*/ internal ж<sliceIndex> sliceIndex;
}
partial struct sliceIndex {
    /*embed*/ internal pathStep pathStep;
    internal nint xkey, ykey;
    internal bool isSlice;
}

internal static reflect.Type Type⁔(/*this*/ SliceIndex si) { return si.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ SliceIndex si) { return (si.vx, si.vy); }
internal static @string String⁔(/*this*/ SliceIndex si) {
    switch (ᐧ) {
    case {} when si.xkey == si.ykey: {
        return fmt.Sprintf("[%d]"u8, si.xkey);
    }
    case {} when si.ykey == -1: {
        return fmt.Sprintf("[%d->?]"u8, si.xkey);
    }
    case {} when si.xkey == -1: {
        return fmt.Sprintf("[?->%d]"u8, si.ykey);
    }
    default: {
        return fmt.Sprintf("[%d->%d]"u8, si.xkey, si.ykey);
    }}

}

internal static nint Key⁔(/*this*/ SliceIndex si) {
    if (si.xkey != si.ykey) {
        return -1;
    }
    return si.xkey;
}

internal static (nint ix, nint iy) SplitKeys⁔(/*this*/ SliceIndex si) { return (si.xkey, si.ykey); }

partial struct MapIndex {
    /*embed*/ internal ж<mapIndex> mapIndex;
}
partial struct mapIndex {
    /*embed*/ internal pathStep pathStep;
    internal reflect.Value key;
}

internal static reflect.Type Type⁔(/*this*/ MapIndex mi) { return mi.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ MapIndex mi) { return (mi.vx, mi.vy); }
internal static @string String⁔(/*this*/ MapIndex mi) { return fmt.Sprintf("[%#v]"u8, mi.key); }

internal static reflect.Value Key⁔(/*this*/ MapIndex mi) { return mi.key; }

partial struct Indirect {
    /*embed*/ internal ж<indirect> indirect;
}
partial struct indirect {
    /*embed*/ internal pathStep pathStep;
}

internal static reflect.Type Type⁔(/*this*/ Indirect @in) { return @in.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ Indirect @in) { return (@in.vx, @in.vy); }
internal static @string String⁔(/*this*/ Indirect @in) { return "*"; }

partial struct TypeAssertion {
    /*embed*/ internal ж<typeAssertion> typeAssertion;
}
partial struct typeAssertion {
    /*embed*/ internal pathStep pathStep;
}

internal static reflect.Type Type⁔(/*this*/ TypeAssertion ta) { return ta.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ TypeAssertion ta) { return (ta.vx, ta.vy); }
internal static @string String⁔(/*this*/ TypeAssertion ta) { return fmt.Sprintf(".(%v)"u8, value.TypeString(ta.typ, false)); }

partial struct Transform {
    /*embed*/ internal ж<transform> transform;
}
partial struct transform {
    /*embed*/ internal pathStep pathStep;
    internal ж<transformer> trans;
}

internal static reflect.Type Type⁔(/*this*/ Transform tf) { return tf.typ; }
internal static (reflect.Value vx, reflect.Value vy) Values⁔(/*this*/ Transform tf) { return (tf.vx, tf.vy); }
internal static @string String⁔(/*this*/ Transform tf) { return fmt.Sprintf("%s()"u8, tf.trans.name); }

internal static @string Name⁔(/*this*/ Transform tf) { return tf.trans.name; }

internal static reflect.Value Func⁔(/*this*/ Transform tf) { return tf.trans.fnc; }

internal static Option Option⁔(/*this*/ Transform tf) { return new transformerжOption(tf.trans); }

partial struct pointerPath {
    internal map<value.Pointer, value.Pointer> mx;
    internal map<value.Pointer, value.Pointer> my;
}

internal static void Init⁔(/*this*/ ref pointerPath p) {
    p.mx = new map<value.Pointer, value.Pointer>();
    p.my = new map<value.Pointer, value.Pointer>();
}

internal static (bool equal, bool visited) Push⁔(/*this*/ pointerPath p, reflect.Value vx, reflect.Value vy) {
    bool equal = default;

    var px = value.PointerOf(vx);
    var py = value.PointerOf(vy);
    var (_, ok1) = p.mx[px, ꟷ];
    var (_, ok2) = p.my[py, ꟷ];
    if (ok1 || ok2) {
        equal = p.mx[px] == py && p.my[py] == px;
        return (equal, true);
    }
    p.mx[px] = py;
    p.my[py] = px;
    return (false, false);
}

internal static void Pop⁔(/*this*/ pointerPath p, reflect.Value vx, reflect.Value vy) {
    delete(p.mx, value.PointerOf(vx));
    delete(p.my, value.PointerOf(vy));
}

internal static bool isExported(@string id) {
    var (r, _) = utf8.DecodeRuneInString(id);
    return unicode.IsUpper(r);
}

} // end cmp_package
