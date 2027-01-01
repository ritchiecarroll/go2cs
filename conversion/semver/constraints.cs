namespace go.github.com.Masterminds.semver.v3;

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using regexp = regexp_package;
using strings = strings_package;

partial class semver_package {

partial struct Constraints {
    internal slice<slice<ж<constraint>>> constraints;
    internal slice<bool> containsPre;
    public bool IncludePrerelease;
}

public static UntypedInt MaxConstraintLen => 512;

public static UntypedInt MaxConstraintGroups => 32;

public static error ErrConstraintTooLong = fmt.Errorf("constraint string is too long (max %d bytes)"u8, (nint)(MaxConstraintLen));

public static error ErrTooManyConstraintGroups = fmt.Errorf("too many constraint groups (max %d)"u8, (nint)(MaxConstraintGroups));

public static (ж<Constraints>, error) NewConstraint(@string c) {
    var csᴷ = new stackAppend<@string>();

    if (len(c) > MaxConstraintLen) {
        return (default, ErrConstraintTooLong);
    }

    c = rewriteRange(c);

    var ors = strings.Split(c, "||");
    if (len(ors) > MaxConstraintGroups) {
        return (default, ErrTooManyConstraintGroups);
    }
    nint lenors = len(ors);
    var or = new slice<slice<ж<constraint>>>(lenors);
    var hasPre = new slice<bool>(lenors);
    foreach (var (k, v) in range(ors)) {
        if (!validConstraintRegex.MatchString(v)) {
            return (default, fmt.Errorf("improper constraint: %q"u8, v));
        }

        var cs = findConstraintRegex.FindAllString(v, -1);
        if (cs == nil) {
            cs = append(csᴷ, cs, v);
        }
        var result = new slice<ж<constraint>>(len(cs));
        foreach (var (i, s) in range(cs)) {
            var (pc, err) = parseConstraint(s);
            if (err != nil) {
                return (default, err);
            }

            if (pc.con.pre != ""u8) {
                hasPre[k] = true;
            }

            result[i] = pc;
        }
        or[k] = result;
    }

    var o = Ꮡ(new Constraints(
        constraints: or,
        containsPre: hasPre
    ));
    return (o, default);
}

internal static bool Check⁔(/*this*/ Constraints cs, ж<Version> v) {
    foreach (var (i, o) in range(cs.constraints)) {
        var joy = true;
        foreach (var (_, c) in range(o)) {
            var (check, _) = c.check(v, (cs.IncludePrerelease || cs.containsPre[i])); if (!check) {
                joy = false;
                break;
            }
        }

        if (joy) {
            return true;
        }
    }

    return false;
}

internal static (bool, slice<error>) Validate⁔(/*this*/ Constraints cs, ж<Version> Ꮡv) {
    ref var v = ref Ꮡv.DerefOrNull();

    slice<error> e = default;

    bool prerelesase = default;
    foreach (var (i, o) in range(cs.constraints)) {
        var joy = true;
        foreach (var (_, c) in range(o)) {
            if (!cs.IncludePrerelease && !cs.containsPre[i] && v.pre != ""u8) {
                if (!prerelesase) {
                    var em = fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, Ꮡv.OrTypedNil());
                    e = append(e, em);
                    prerelesase = true;
                }
                joy = false;
            } else {
                var (_, err) = c.check(Ꮡv, (cs.IncludePrerelease || cs.containsPre[i])); if (err != nil) {
                    e = append(e, err);
                    joy = false;
                }
            }
        }

        if (joy) {
            return (true, slice<error>([]));
        }
    }

    return (false, e);
}

internal static @string String⁔(/*this*/ Constraints cs) {
    var buf = new slice<@string>(len(cs.constraints));
    ref var tmp = ref heap(new bytes.Buffer(), out var Ꮡtmp);

    foreach (var (k, v) in range(cs.constraints)) {
        tmp.Reset();
        nint vlen = len(v);
        foreach (var (kk, c) in range(v)) {
            tmp.WriteString(c.@string());

            if (vlen > 1 && kk < vlen - 1) {
                tmp.WriteString(" ");
            }
        }
        buf[k] = Ꮡtmp.String();
    }

    return strings.Join(buf, " || ");
}

internal static error UnmarshalText⁔(/*this*/ ref Constraints cs, slice<byte> text) {
    var (temp, err) = NewConstraint((@string)text);
    if (err != nil) {
        return err;
    }

    cs = temp.Value;

    return default;
}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ Constraints cs) {
    return (slice<byte>(cs.String()), default);
}

internal static map<@string, cfunc> constraintOps;
internal static ж<regexp.Regexp> constraintRegex;
internal static ж<regexp.Regexp> constraintRangeRegex;

internal static ж<regexp.Regexp> findConstraintRegex;

internal static ж<regexp.Regexp> validConstraintRegex;

internal static readonly @string cvRegex = "v?([0-9|x|X|\\*]+)(\\.[0-9|x|X|\\*]+)?(\\.[0-9|x|X|\\*]+)?(-([0-9A-Za-z\\-]+(\\.[0-9A-Za-z\\-]+)*))?(\\+([0-9A-Za-z\\-]+(\\.[0-9A-Za-z\\-]+)*))?";

internal static void init() {
    constraintOps = new map<@string, cfunc>{
        [""] = constraintTildeOrEqual,
        ["="] = constraintTildeOrEqual,
        ["!="] = constraintNotEqual,
        [">"] = constraintGreaterThan,
        ["<"] = constraintLessThan,
        [">="] = constraintGreaterThanEqual,
        ["=>"] = constraintGreaterThanEqual,
        ["<="] = constraintLessThanEqual,
        ["=<"] = constraintLessThanEqual,
        ["~"] = constraintTilde,
        ["~>"] = constraintTilde,
        ["^"] = constraintCaret
    };

    @string ops = @"=||!=|>|<|>=|=>|<=|=<|~|~>|\^";

    constraintRegex = regexp.MustCompile(fmt.Sprintf(
        @"^\s*(%s)\s*(%s)\s*$"u8,
        ops,
        cvRegex));

    constraintRangeRegex = regexp.MustCompile(fmt.Sprintf(
        @"\s*(%s)\s+-\s+(%s)\s*"u8,
        cvRegex, cvRegex));

    findConstraintRegex = regexp.MustCompile(fmt.Sprintf(
        @"(%s)\s*(%s)"u8,
        ops,
        cvRegex));

    validConstraintRegex = regexp.MustCompile(fmt.Sprintf(
        @"^(\s*(%s)\s*(%s)\s*)((?:\s+|,\s*)(%s)\s*(%s)\s*)*$"u8,
        ops,
        cvRegex,
        ops,
        cvRegex));
}

partial struct constraint {
    internal ж<Version> con;
    internal @string orig;
    internal @string origfunc;
    internal bool minorDirty;
    internal bool dirty;
    internal bool patchDirty;
}

internal static partial (bool, error) check⁔(/*this*/ ж<constraint> Ꮡc, ж<Version> v, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    return constraintOps[c.origfunc](v, Ꮡc, includePre);
}

internal static @string string⁔(/*this*/ ref constraint c) {
    return c.origfunc + c.orig;
}

internal delegate (bool, error) cfunc(ж<Version> v, ж<constraint> c, bool includePre);

internal static (ж<constraint>, error) parseConstraint(@string c) {
    if (len(c) > 0) {
        var m = constraintRegex.FindStringSubmatch(c);
        if (m == nil) {
            return (default, fmt.Errorf("improper constraint: %q"u8, c));
        }

        var csΔ1 = Ꮡ(new constraint(
            orig: m[2],
            origfunc: m[1]
        ));

        @string ver = m[2];
        var minorDirty = false;
        var patchDirty = false;
        var dirty = false;
        if (isX(m[3]) || m[3] == "") {
            ver = fmt.Sprintf("0.0.0%s"u8, m[6]);
            dirty = true;
        } else if (isX(strings.TrimPrefix(m[4], ".")) || m[4] == "") {
            minorDirty = true;
            dirty = true;
            ver = fmt.Sprintf("%s.0.0%s"u8, m[3], m[6]);
        } else if (isX(strings.TrimPrefix(m[5], ".")) || m[5] == "") {
            dirty = true;
            patchDirty = true;
            ver = fmt.Sprintf("%s%s.0%s"u8, m[3], m[4], m[6]);
        }

        var (conΔ1, errΔ1) = NewVersion(ver);
        if (errΔ1 != nil) {
            return (default, errors.New("constraint parser error"));
        }

        csΔ1.con = conΔ1;
        csΔ1.minorDirty = minorDirty;
        csΔ1.patchDirty = patchDirty;
        csΔ1.dirty = dirty;

        return (csΔ1, default);
    }

    var (con, err) = StrictNewVersion("0.0.0");
    if (err != nil) {
        return (default, errors.New("constraint parser error"));
    }

    var cs = Ꮡ(new constraint(
        con: con,
        orig: c,
        origfunc: "",
        minorDirty: false,
        patchDirty: false,
        dirty: true
    ));
    return (cs, default);
}

internal static (bool, error) constraintNotEqual(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    if (c.dirty) {
        if (c.con.Major() != v.Major()) {
            return (true, default);
        }
        if (c.con.Minor() != v.Minor() && !c.minorDirty) {
            return (true, default);
        } else if (c.minorDirty) {
            return (false, fmt.Errorf("%q is equal to %q"u8, v.OrTypedNil(), c.orig));
        } else if (c.con.Patch() != v.Patch() && !c.patchDirty) {
            return (true, default);
        } else if (c.patchDirty) {
            if (v.Prerelease() != ""u8 || c.con.Prerelease() != ""u8) {
                var eqΔ1 = comparePrerelease(v.Prerelease(), c.con.Prerelease()) != 0;
                if (eqΔ1) {
                    return (true, default);
                }
                return (false, fmt.Errorf("%q is equal to %q"u8, v.OrTypedNil(), c.orig));
            }
            return (false, fmt.Errorf("%q is equal to %q"u8, v.OrTypedNil(), c.orig));
        }
    }

    var eq = v.Equal(c.con);
    if (eq) {
        return (false, fmt.Errorf("%q is equal to %q"u8, v.OrTypedNil(), c.orig));
    }

    return (true, default);
}

internal static (bool, error) constraintGreaterThan(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    bool eq = default;

    if (!c.dirty) {
        eq = v.Compare(c.con) == 1;
        if (eq) {
            return (true, default);
        }
        return (false, fmt.Errorf("%q is less than or equal to %q"u8, v.OrTypedNil(), c.orig));
    }

    if (v.Major() > c.con.Major()) {
        return (true, default);
    } else if (v.Major() < c.con.Major()) {
        return (false, fmt.Errorf("%q is less than or equal to %q"u8, v.OrTypedNil(), c.orig));
    } else if (c.minorDirty) {
        return (false, fmt.Errorf("%q is less than or equal to %q"u8, v.OrTypedNil(), c.orig));
    } else if (c.patchDirty) {
        eq = v.Minor() > c.con.Minor();
        if (eq) {
            return (true, default);
        }
        return (false, fmt.Errorf("%q is less than or equal to %q"u8, v.OrTypedNil(), c.orig));
    }

    eq = v.Compare(c.con) == 1;
    if (eq) {
        return (true, default);
    }
    return (false, fmt.Errorf("%q is less than or equal to %q"u8, v.OrTypedNil(), c.orig));
}

internal static (bool, error) constraintLessThan(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    var eq = v.Compare(c.con) < 0;
    if (eq) {
        return (true, default);
    }
    return (false, fmt.Errorf("%q is greater than or equal to %q"u8, v.OrTypedNil(), c.orig));
}

internal static (bool, error) constraintGreaterThanEqual(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    var eq = v.Compare(c.con) >= 0;
    if (eq) {
        return (true, default);
    }
    return (false, fmt.Errorf("%q is less than %q"u8, v.OrTypedNil(), c.orig));
}

internal static (bool, error) constraintLessThanEqual(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    bool eq = default;

    if (!c.dirty) {
        eq = v.Compare(c.con) <= 0;
        if (eq) {
            return (true, default);
        }
        return (false, fmt.Errorf("%q is greater than %q"u8, v.OrTypedNil(), c.orig));
    }

    if (v.Major() > c.con.Major()) {
        return (false, fmt.Errorf("%q is greater than %q"u8, v.OrTypedNil(), c.orig));
    } else if (v.Major() == c.con.Major() && v.Minor() > c.con.Minor() && !c.minorDirty) {
        return (false, fmt.Errorf("%q is greater than %q"u8, v.OrTypedNil(), c.orig));
    }

    return (true, default);
}

internal static (bool, error) constraintTilde(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    if (v.LessThan(c.con)) {
        return (false, fmt.Errorf("%q is less than %q"u8, v.OrTypedNil(), c.orig));
    }

    if (c.con.Major() == 0 && c.con.Minor() == 0 && c.con.Patch() == 0 && !c.minorDirty && !c.patchDirty) {
        return (true, default);
    }

    if (v.Major() != c.con.Major()) {
        return (false, fmt.Errorf("%q does not have same major version as %q"u8, v.OrTypedNil(), c.orig));
    }

    if (v.Minor() != c.con.Minor() && !c.minorDirty) {
        return (false, fmt.Errorf("%q does not have same major and minor version as %q"u8, v.OrTypedNil(), c.orig));
    }

    return (true, default);
}

internal static (bool, error) constraintTildeOrEqual(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    if (c.dirty) {
        return constraintTilde(v, Ꮡc, includePre);
    }

    var eq = v.Equal(c.con);
    if (eq) {
        return (true, default);
    }

    return (false, fmt.Errorf("%q is not equal to %q"u8, v.OrTypedNil(), c.orig));
}

internal static (bool, error) constraintCaret(ж<Version> v, ж<constraint> Ꮡc, bool includePre) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (v.Prerelease() != ""u8 && !includePre) {
        return (false, fmt.Errorf("%q is a prerelease version and the constraint is only looking for release versions"u8, v.OrTypedNil()));
    }

    if (v.LessThan(c.con)) {
        return (false, fmt.Errorf("%q is less than %q"u8, v.OrTypedNil(), c.orig));
    }

    bool eq = default;

    if (c.con.Major() > 0 || c.minorDirty) {
        eq = v.Major() == c.con.Major();
        if (eq) {
            return (true, default);
        }
        return (false, fmt.Errorf("%q does not have same major version as %q"u8, v.OrTypedNil(), c.orig));
    }

    if (c.con.Major() == 0 && v.Major() > 0) {
        return (false, fmt.Errorf("%q does not have same major version as %q"u8, v.OrTypedNil(), c.orig));
    }
    if (c.con.Minor() > 0 || c.patchDirty) {
        eq = v.Minor() == c.con.Minor();
        if (eq) {
            return (true, default);
        }
        return (false, fmt.Errorf("%q does not have same minor version as %q. Expected minor versions to match when constraint major version is 0"u8, v.OrTypedNil(), c.orig));
    }
    if (c.con.Minor() == 0 && v.Minor() > 0) {
        return (false, fmt.Errorf("%q does not have same minor version as %q"u8, v.OrTypedNil(), c.orig));
    }

    eq = c.con.Patch() == v.Patch();
    if (eq) {
        return (true, default);
    }
    return (false, fmt.Errorf("%q does not equal %q. Expect version and constraint to equal when major and minor versions are 0"u8, v.OrTypedNil(), c.orig));
}

internal static bool isX(@string x) {
    switch (ᐧ) {
    case {} when x == "x"u8 || x == "*"u8 || x == "X"u8: {
        return true;
    }
    default: {
        return false;
    }}

}

internal static @string rewriteRange(@string i) {
    var m = constraintRangeRegex.FindAllStringSubmatch(i, -1);
    if (m == nil) {
        return i;
    }
    @string o = i;
    foreach (var (_, v) in range(m)) {
        @string t = fmt.Sprintf(">= %s, <= %s "u8, v[1], v[11]);
        o = strings.Replace(o, v[0], t, 1);
    }

    return o;
}

} // end semver_package
