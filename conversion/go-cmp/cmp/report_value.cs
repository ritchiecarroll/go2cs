// Copyright 2019, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp;

using reflect = reflect_package;

partial class cmp_package {

public partial struct valueNode {
    internal ж<valueNode> parent;
    public reflect.Type Type;
    public reflect.Value ValueX;
    public reflect.Value ValueY;
    public nint NumSame;
    public nint NumDiff;
    public nint NumIgnored;
    public nint NumCompared;
    public nint NumTransformed;
    public nint NumChildren;
    public nint MaxDepth;
    public slice<reportRecord> Records;
    public ж<valueNode> Value;
    public @string TransformerName;
}
public partial struct reportRecord {
    public reflect.Value Key;
    public ж<valueNode> Value;
}

internal static ж<valueNode> /*child*/ PushStep⁔(/*this*/ ж<valueNode> Ꮡparent, PathStep ps) {
    ж<valueNode> child = default;
    ref var parent = ref Ꮡparent.DerefOrNull();

    ref var vx = ref heap<reflect.Value>(out var Ꮡvx);
    ref var vy = ref heap<reflect.Value>(out var Ꮡvy);
    (vx, vy) = ps.Values();
    child = Ꮡ(new valueNode(parent: Ꮡparent, Type: ps.Type(), ValueX: vx, ValueY: vy));
    switch (ps.type()) {
    case StructField s: {
        assert(parent.Value == nil);
        var evalᴛ1 = s.Name();
        var evalᴛ2 = reflect.ValueOf(evalᴛ1);
        parent.Records = append(parent.Records, new reportRecord(Key: evalᴛ2, Value: child));
        break;
    }
    case SliceIndex s: {
        assert(parent.Value == nil);
        parent.Records = append(parent.Records, new reportRecord(Value: child));
        break;
    }
    case MapIndex s: {
        assert(parent.Value == nil);
        var evalᴛ3 = s.Key();
        parent.Records = append(parent.Records, new reportRecord(Key: evalᴛ3, Value: child));
        break;
    }
    case Indirect s: {
        assert(parent.Value == nil && parent.Records == nil);
        parent.Value = child;
        break;
    }
    case TypeAssertion s: {
        assert(parent.Value == nil && parent.Records == nil);
        parent.Value = child;
        break;
    }
    case Transform s: {
        assert(parent.Value == nil && parent.Records == nil);
        parent.Value = child;
        parent.TransformerName = s.Name();
        parent.NumTransformed++;
        break;
    }
    default: {
        var s = ps;
        assert(Ꮡparent == nil);
        break;
    }}
    return child;
}

internal static void Report⁔(/*this*/ ref valueNode r, Result rs) {
    assert(r.MaxDepth == 0);

    if (rs.ByIgnore()) {
        r.NumIgnored++;
    } else {
        if (rs.Equal()) {
            r.NumSame++;
        } else {
            r.NumDiff++;
        }
    }
    assert(r.NumSame + r.NumDiff + r.NumIgnored == 1);

    if (rs.ByMethod()) {
        r.NumCompared++;
    }
    if (rs.ByFunc()) {
        r.NumCompared++;
    }
    assert(r.NumCompared <= 1);
}

internal static ж<valueNode> /*parent*/ PopStep⁔(/*this*/ ref valueNode child) {
    ж<valueNode> parent = default;

    if (child.parent == nil) {
        return default;
    }
    parent = child.parent;
    parent.NumSame += child.NumSame;
    parent.NumDiff += child.NumDiff;
    parent.NumIgnored += child.NumIgnored;
    parent.NumCompared += child.NumCompared;
    parent.NumTransformed += child.NumTransformed;
    parent.NumChildren += child.NumChildren + 1;
    if (parent.MaxDepth < child.MaxDepth + 1) {
        parent.MaxDepth = child.MaxDepth + 1;
    }
    return parent;
}

} // end cmp_package
