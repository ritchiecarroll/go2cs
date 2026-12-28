namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal nint kind;
}

internal static nint Val(this node n) { return n.kind; }

partial struct holder {
    internal ж<node> p;
}

internal static partial bool apply(Func<nint> f) { return f() > 0; }

internal static @string andGuard(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp != nil && (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) {
        return "and yes";
    }
    return "and no";
}

internal static @string orGuard(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil || (p is var recvʗ1 && !apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) {
        return "or nil";
    }
    return "or set";
}

internal static bool nested(ж<node> Ꮡp, ж<node> Ꮡq) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    return Ꮡp != nil && (Ꮡq == nil || (q is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) && (p is var recvʗ2 && apply([GoWrapper("node.Val-fm")] () => recvʗ2.Val()));
}

internal static @string caseGuard(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    switch (ᐧ) {
    case {} when Ꮡp != nil && (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val())): {
        return "case yes";
    }
    default: {
        return "case no";
    }}

}

internal static nint forGuard(slice<ж<node>> ps) {
    nint i = 0;
    while (i < len(ps) && ps[i] != nil && (~ps[i] is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) {
        i++;
    }
    return i;
}

internal static nint clauseGuard(slice<ж<node>> ps) {
    nint n = 0;
    for (nint i = 0; i < len(ps) && ps[i] != nil && (~ps[i] is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val())); i++) {
        n++;
    }
    return n;
}

internal static bool valueLocal(bool ok) {
    var n = new node(kind: 1);
    var r = ok && (n is var nʗ1 && apply([GoWrapper("node.Val-fm")] () => nʗ1.Val()));
    n.kind = 0;
    return r;
}

internal static nint valueLoop() {
    var n = new node(kind: 2);
    nint c = 0;
    for (;;) {
        var nʗ1 = n;
        if (!(apply([GoWrapper("node.Val-fm")] () => nʗ1.Val()) && c < 5)) break;
        c++;
        n.kind--;
    }
    return c;
}

internal static nint btoi(bool b) {
    if (b) {
        return 1;
    }
    return 0;
}

internal static @string caseLabel(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    switch (ᐧ) {
    case {} when (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val())): {
        return "label yes";
    }}

    return "label no";
}

internal static @string caseNearMiss(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    switch (ᐧ) {
    case {} when (Ꮡp == nil) || ((p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))): {
        return "first label";
    }}

    return "neither";
}

internal static @string caseTag(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    switch (1) {
    case var ᴛ when ᴛ == 0 || ᴛ == btoi(Ꮡp != nil && (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))): {
        return "tag yes";
    }}

    return "tag no";
}

internal static @string caseTagLabel(nint k, ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    switch (k) {
    case var ᴛ when ᴛ == 0 || (p is var recvʗ1 && ᴛ == btoi(apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))): {
        return "tag label hit";
    }}

    return "tag label miss";
}

internal static nint postGuard(slice<ж<node>> ps) {
    nint n = 0;
    nint total = 0;
    for (nint i = 0; i < len(ps); (i, n) = (i + 1, btoi(ps[i] != nil && (~ps[i] is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))))) {
        total += n;
    }
    return total + n;
}

internal static bool set(ref holder h, ж<node> n) {
    h.p = n;
    return true;
}

internal static bool leftWrites(ref holder h) {
    return set(ref h, Ꮡ(new node(kind: 3))) && (~h.p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()));
}

internal static bool fieldGuard(ref holder h) {
    return h.p != nil && (~h.p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()));
}

internal static ж<node> pkgNil;
internal static bool pkgLevel = pkgNil != nil && (~pkgNil is var recvʗ2 && apply([GoWrapper("node.Val-fm")] () => recvʗ2.Val()));

internal static nint loopLeft(ж<node> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    nint n = 0;
    for (;;) {
        var recvʗ1 = p;
        if (!(apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()) && n < 3)) break;
        n++;
        p.kind--;
    }
    return n;
}

internal static @string /*msg*/ reached(ж<node> Ꮡp, bool ok) { @string msg = default; GoFrame ᒐ = default; try {
    ref var p = ref Ꮡp.DerefOrNull();

    defer([GoFunc("reached.func1")] () => {
        msg = fmt.Sprint(recover());
    }, ref ᒐ);
    if (ok && (p is var recvʗ1 && apply([GoWrapper("node.Val-fm")] () => recvʗ1.Val()))) {
        msg = "applied"; goto ᒐdone;
    }
    msg = "skipped";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return msg; }

internal static void main() {
    fmt.Println(andGuard(nil), andGuard(Ꮡ(new node(kind: 1))));
    fmt.Println(orGuard(nil), orGuard(Ꮡ(new node(kind: 2))));
    fmt.Println(nested(nil, nil), nested(Ꮡ(new node(kind: 1)), nil), nested(Ꮡ(new node(kind: 1)), Ꮡ(new node(kind: 0))));
    fmt.Println(caseGuard(nil), caseGuard(Ꮡ(new node(kind: 4))));
    fmt.Println(forGuard([Ꮡ(new node(kind: 1)), Ꮡ(new node(kind: 2)), default, Ꮡ(new node(kind: 3))]), clauseGuard([Ꮡ(new node(kind: 1)), default, Ꮡ(new node(kind: 3))]));
    var ᴛ1 = new holder();

    var ᴛ2 = new holder();

    var ᴛ3 = new holder(p: Ꮡ(new node(kind: 5)));
    fmt.Println(leftWrites(ref ᴛ1), fieldGuard(ref ᴛ2), fieldGuard(ref ᴛ3));
    fmt.Println(pkgLevel);
    fmt.Println(valueLocal(false), valueLocal(true), valueLoop());
    fmt.Println(caseLabel(Ꮡ(new node(kind: 1))), caseNearMiss(nil), caseTag(nil), caseTag(Ꮡ(new node(kind: 6))));
    fmt.Println(caseTagLabel(0, nil), caseTagLabel(1, Ꮡ(new node(kind: 1))), caseTagLabel(1, Ꮡ(new node(kind: 0))));
    fmt.Println(postGuard([Ꮡ(new node(kind: 1)), default, Ꮡ(new node(kind: 2)), Ꮡ(new node(kind: 3))]));
    fmt.Println(loopLeft(Ꮡ(new node(kind: 2))), reached(nil, false), reached(nil, true));
}

} // end main_package
