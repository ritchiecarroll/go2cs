// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.go_version;

using fmt = fmt_package;
using regexp = regexp_package;
using sort = sort_package;
using strings = strings_package;
using sync = sync_package;

partial class version_package {

internal static ж<regexp.Regexp> constraintRegexp;
internal static readonly ж<sync.Once> ᏑconstraintRegexpOnce = new StaticBox<sync.Once>(default(sync.Once));
internal static ref sync.Once constraintRegexpOnce => ref ((StaticBox<sync.Once>)ᏑconstraintRegexpOnce).ValueSlot;

internal static ж<regexp.Regexp> getConstraintRegexp() {
    ᏑconstraintRegexpOnce.Do([GoFunc("getConstraintRegexp.func1")] () => {
        constraintRegexp = regexp.MustCompile(fmt.Sprintf(
            @"^\s*(%s)\s*(%s)\s*$"u8,
            @"<=|>=|!=|~>|<|>|=|",
            VersionRegexpRaw));
    });
    return constraintRegexp;
}

partial struct Constraint {
    internal constraintFunc f;
    internal @operator op;
    internal ж<Version> check;
    internal @string original;
}

internal static bool ΔEquals⁔(/*this*/ ref Constraint c, ж<Constraint> Ꮡcon) {
    ref var con = ref Ꮡcon.DerefOrNull();

    return c.op == con.op && c.check.Equal(con.check);
}

partial struct Constraints /*[]ж<Constraint>*/;

internal delegate bool constraintFunc(ж<Version> v, ж<Version> c);

partial struct constraintOperation {
    internal @operator op;
    internal constraintFunc f;
}

public static (Constraints, error) NewConstraint(@string v) {
    var vs = strings.Split(v, ",");
    var result = new slice<ж<Constraint>>(len(vs));
    foreach (var (i, single) in range(vs)) {
        var (c, err) = parseSingle(single);
        if (err != nil) {
            return (default, err);
        }

        result[i] = c;
    }

    return ((Constraints)result, default);
}

public static Constraints MustConstraints(Constraints c, error err) {
    if (err != nil) {
        throw panic(err);
    }

    return c;
}

internal static bool Check⁔(/*this*/ Constraints cs, ж<Version> v) {
    foreach (var (_, c) in range<ж<Constraint>>(cs)) {
        if (!c.Check(v)) {
            return false;
        }
    }

    return true;
}

internal static bool ΔEquals⁔(/*this*/ Constraints cs, Constraints c) {
    if (len(cs) != len(c)) {
        return false;
    }

    var left = new Constraints(len(cs));
    copy(left, cs);
    sort.Stable(left);
    var right = new Constraints(len(c));
    copy(right, c);
    sort.Stable(right);

    foreach (var (i, con) in range<ж<Constraint>>(left)) {
        if (!con.ΔEquals(right[i])) {
            return false;
        }
    }

    return true;
}

internal static nint Len⁔(/*this*/ Constraints cs) {
    return len(cs);
}

internal static bool Less⁔(/*this*/ Constraints cs, nint i, nint j) {
    if (cs[i].op < cs[j].op) {
        return true;
    }
    if (cs[i].op > cs[j].op) {
        return false;
    }

    return cs[i].check.LessThan(cs[j].check);
}

internal static void Swap⁔(/*this*/ Constraints cs, nint i, nint j) {
    (cs[i], cs[j]) = (cs[j], cs[i]);
}

internal static @string String⁔(/*this*/ Constraints cs) {
    var csStr = new slice<@string>(len(cs));
    foreach (var (i, c) in range<ж<Constraint>>(cs)) {
        csStr[i] = c.String();
    }

    return strings.Join(csStr, ",");
}

internal static partial bool Check⁔(/*this*/ ref Constraint c, ж<Version> v) {
    return c.f(v, c.check);
}

internal static bool Prerelease⁔(/*this*/ ref Constraint c) {
    return len(c.check.Prerelease()) > 0;
}

internal static @string String⁔(/*this*/ ref Constraint c) {
    return c.original;
}

internal static (ж<Constraint>, error) parseSingle(@string v) {
    var matches = getConstraintRegexp().FindStringSubmatch(v);
    if (matches == nil) {
        return (default, fmt.Errorf("malformed constraint: %s"u8, v));
    }

    var (check, err) = NewVersion(matches[2]);
    if (err != nil) {
        return (default, err);
    }

    constraintOperation cop = default;
    var exprᴛ1 = matches[1];
    switch (ᐧ) {
    case {} when exprᴛ1 == "="u8: {
        cop = new constraintOperation(op: equal, f: new constraintFunc(constraintEqual));
        break;
    }
    case {} when exprᴛ1 == "!="u8: {
        cop = new constraintOperation(op: notEqual, f: new constraintFunc(constraintNotEqual));
        break;
    }
    case {} when exprᴛ1 == ">"u8: {
        cop = new constraintOperation(op: greaterThan, f: new constraintFunc(constraintGreaterThan));
        break;
    }
    case {} when exprᴛ1 == "<"u8: {
        cop = new constraintOperation(op: lessThan, f: new constraintFunc(constraintLessThan));
        break;
    }
    case {} when exprᴛ1 == ">="u8: {
        cop = new constraintOperation(op: greaterThanEqual, f: new constraintFunc(constraintGreaterThanEqual));
        break;
    }
    case {} when exprᴛ1 == "<="u8: {
        cop = new constraintOperation(op: lessThanEqual, f: new constraintFunc(constraintLessThanEqual));
        break;
    }
    case {} when exprᴛ1 == "~>"u8: {
        cop = new constraintOperation(op: pessimistic, f: new constraintFunc(constraintPessimistic));
        break;
    }
    default: {
        cop = new constraintOperation(op: equal, f: new constraintFunc(constraintEqual));
        break;
    }}

    return (Ꮡ(new Constraint(
        f: cop.f,
        op: cop.op,
        check: check,
        original: v
    )), default);
}

internal static bool prereleaseCheck(ж<Version> Ꮡv, ж<Version> Ꮡc) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var c = ref Ꮡc.DerefOrNull();

    var (vPre, cPre) = (v.Prerelease() != ""u8, c.Prerelease() != ""u8);
    switch (ᐧ) {
    case {} when cPre && vPre: {
        return v.equalSegments(Ꮡc);
    }
    case {} when !cPre && vPre: {
        return false;
    }
    case {} when cPre && !vPre: {
        break;
    }
    case {} when !cPre && !vPre: {
        break;
    }}

    return true;
}

partial struct @operator /*num:rune*/;

internal static @operator equal => /* '=' */ 61;
internal static @operator notEqual => /* '≠' */ 8800;
internal static @operator greaterThan => /* '>' */ 62;
internal static @operator lessThan => /* '<' */ 60;
internal static @operator greaterThanEqual => /* '≥' */ 8805;
internal static @operator lessThanEqual => /* '≤' */ 8804;
internal static @operator pessimistic => /* '~' */ 126;

internal static bool constraintEqual(ж<Version> v, ж<Version> c) {
    return v.Equal(c);
}

internal static bool constraintNotEqual(ж<Version> v, ж<Version> c) {
    return !v.Equal(c);
}

internal static bool constraintGreaterThan(ж<Version> Ꮡv, ж<Version> c) {
    ref var v = ref Ꮡv.DerefOrNull();

    return prereleaseCheck(Ꮡv, c) && v.Compare(c) == 1;
}

internal static bool constraintLessThan(ж<Version> Ꮡv, ж<Version> c) {
    ref var v = ref Ꮡv.DerefOrNull();

    return prereleaseCheck(Ꮡv, c) && v.Compare(c) == -1;
}

internal static bool constraintGreaterThanEqual(ж<Version> Ꮡv, ж<Version> c) {
    ref var v = ref Ꮡv.DerefOrNull();

    return prereleaseCheck(Ꮡv, c) && v.Compare(c) >= 0;
}

internal static bool constraintLessThanEqual(ж<Version> Ꮡv, ж<Version> c) {
    ref var v = ref Ꮡv.DerefOrNull();

    return prereleaseCheck(Ꮡv, c) && v.Compare(c) <= 0;
}

internal static bool constraintPessimistic(ж<Version> Ꮡv, ж<Version> Ꮡc) {
    ref var v = ref Ꮡv.DerefOrNull();
    ref var c = ref Ꮡc.DerefOrNull();

    if (!prereleaseCheck(Ꮡv, Ꮡc) || (c.Prerelease() != ""u8 && v.Prerelease() == ""u8)) {
        return false;
    }

    if (v.LessThan(Ꮡc)) {
        return false;
    }
    nint cs = len(c.segments);

    if (cs > len(v.segments)) {
        return false;
    }

    for (nint i = 0; i < c.si - 1; i++) {
        if (v.segments[i] != c.segments[i]) {
            return false;
        }
    }

    if (c.segments[cs - 1] > v.segments[cs - 1]) {
        return false;
    }

    return true;
}

} // end version_package
