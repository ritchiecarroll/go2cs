namespace go.github.com.Masterminds.semver.v3;

using bytes = bytes_package;
using driver = database.sql.driver_package;
using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using math = math_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using database.sql;
using encoding;
using io = io_package;

partial class semver_package {

internal static ж<regexp.Regexp> versionRegex;
internal static ж<regexp.Regexp> looseVersionRegex;

public static readonly ж<bool> ᏑCoerceNewVersion = new StaticBox<bool>(true);
public static ref bool CoerceNewVersion => ref ((StaticBox<bool>)ᏑCoerceNewVersion).ValueSlot;

public static readonly ж<bool> ᏑDetailedNewVersionErrors = new StaticBox<bool>(true);
public static ref bool DetailedNewVersionErrors => ref ((StaticBox<bool>)ᏑDetailedNewVersionErrors).ValueSlot;

public static error ErrInvalidSemVer = errors.New("invalid semantic version");
public static error ErrEmptyString = errors.New("version string empty");
public static error ErrInvalidCharacters = errors.New("invalid characters in version");
public static error ErrSegmentStartsZero = errors.New("version segment starts with 0");
public static error ErrInvalidMetadata = errors.New("invalid metadata string");
public static error ErrInvalidPrerelease = errors.New("invalid prerelease string");
public static error ErrVersionTooLong = fmt.Errorf("version string is too long (max %d bytes)"u8, (nint)(MaxVersionLen));

public static UntypedInt MaxVersionLen => 256;

internal static readonly @string semVerRegex = "v?(0|[1-9]\\d*)(?:\\.(0|[1-9]\\d*))?(?:\\.(0|[1-9]\\d*))?(?:-((?:0|[1-9]\\d*|\\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\\.(?:0|[1-9]\\d*|\\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\\+([0-9a-zA-Z-]+(?:\\.[0-9a-zA-Z-]+)*))?";

internal static readonly @string looseSemVerRegex = "v?([0-9]+)(\\.[0-9]+)?(\\.[0-9]+)?(-([0-9A-Za-z\\-]+(\\.[0-9A-Za-z\\-]+)*))?(\\+([0-9A-Za-z\\-]+(\\.[0-9A-Za-z\\-]+)*))?";

partial struct Version {
    internal uint64 major, minor, patch;
    internal @string pre;
    internal @string metadata;
    internal @string original;
}

internal static void initΔ1() {
    versionRegex = regexp.MustCompile("^"u8 + semVerRegex + "$"u8);
    looseVersionRegex = regexp.MustCompile("^"u8 + looseSemVerRegex + "$"u8);
}

internal static readonly @string num = "0123456789"u8;
internal static readonly @string allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-0123456789";

public static (ж<Version>, error) StrictNewVersion(@string v) {
    if (len(v) == 0) {
        return (default, ErrEmptyString);
    }

    if (len(v) > MaxVersionLen) {
        return (default, ErrVersionTooLong);
    }

    var parts = strings.SplitN(v, ".", 3);
    if (len(parts) != 3) {
        return (default, ErrInvalidSemVer);
    }

    var sv = Ꮡ(new Version(
        original: v
    ));

    if (strings.Contains(parts[2], "+")) {
        var extra = strings.SplitN(parts[2], "+", 2);
        sv.metadata = extra[1];
        parts[2] = extra[0];
        var errΔ1 = validateMetadata(sv.metadata); if (errΔ1 != nil) {
            return (default, errΔ1);
        }
    }

    if (strings.Contains(parts[2], "-")) {
        var extra = strings.SplitN(parts[2], "-", 2);
        sv.pre = extra[1];
        parts[2] = extra[0];
        var errΔ2 = validatePrerelease(sv.pre); if (errΔ2 != nil) {
            return (default, errΔ2);
        }
    }

    foreach (var (_, p) in range(parts)) {
        if (!containsOnly(p, num)) {
            return (default, ErrInvalidCharacters);
        }

        if (len(p) > 1 && p[0] == '0') {
            return (default, ErrSegmentStartsZero);
        }
    }

    error err = default;
    (sv.major, err) = strconv.ParseUint(parts[0], 10, 64);
    if (err != nil) {
        return (default, err);
    }

    (sv.minor, err) = strconv.ParseUint(parts[1], 10, 64);
    if (err != nil) {
        return (default, err);
    }

    (sv.patch, err) = strconv.ParseUint(parts[2], 10, 64);
    if (err != nil) {
        return (default, err);
    }

    return (sv, default);
}

public static (ж<Version>, error) NewVersion(@string v) {
    if (len(v) > MaxVersionLen) {
        return (default, ErrVersionTooLong);
    }
    if (CoerceNewVersion) {
        return coerceNewVersion(v);
    }
    var m = versionRegex.FindStringSubmatch(v);
    if (m == nil) {
        if (!DetailedNewVersionErrors) {
            return (default, ErrInvalidSemVer);
        }

        m = looseVersionRegex.FindStringSubmatch(v);
        if (m == nil) {
            return (default, ErrInvalidSemVer);
        }
        var errΔ1 = validateVersion(m);
        if (errΔ1 != nil) {
            return (default, errΔ1);
        }
        return (default, ErrInvalidSemVer);
    }

    var sv = Ꮡ(new Version(
        metadata: m[5],
        pre: m[4],
        original: v
    ));

    error err = default;
    (sv.major, err) = strconv.ParseUint(m[1], 10, 64);
    if (err != nil) {
        return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
    }

    if (m[2] != "") {
        (sv.minor, err) = strconv.ParseUint(m[2], 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
        }
    } else {
        sv.minor = 0;
    }

    if (m[3] != "") {
        (sv.patch, err) = strconv.ParseUint(m[3], 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
        }
    } else {
        sv.patch = 0;
    }

    if (sv.pre != ""u8) {
        err = validatePrerelease(sv.pre); if (err != nil) {
            return (default, err);
        }
    }

    if (sv.metadata != ""u8) {
        err = validateMetadata(sv.metadata); if (err != nil) {
            return (default, err);
        }
    }

    return (sv, default);
}

internal static (ж<Version>, error) coerceNewVersion(@string v) {
    var m = looseVersionRegex.FindStringSubmatch(v);
    if (m == nil) {
        return (default, ErrInvalidSemVer);
    }

    var sv = Ꮡ(new Version(
        metadata: m[8],
        pre: m[5],
        original: v
    ));

    error err = default;
    (sv.major, err) = strconv.ParseUint(m[1], 10, 64);
    if (err != nil) {
        return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
    }

    if (m[2] != "") {
        (sv.minor, err) = strconv.ParseUint(strings.TrimPrefix(m[2], "."), 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
        }
    } else {
        sv.minor = 0;
    }

    if (m[3] != "") {
        (sv.patch, err) = strconv.ParseUint(strings.TrimPrefix(m[3], "."), 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf("error parsing version segment: %w"u8, err));
        }
    } else {
        sv.patch = 0;
    }

    if (sv.pre != ""u8) {
        err = validatePrerelease(sv.pre); if (err != nil) {
            return (default, err);
        }
    }

    if (sv.metadata != ""u8) {
        err = validateMetadata(sv.metadata); if (err != nil) {
            return (default, err);
        }
    }

    return (sv, default);
}

public static ж<Version> New(uint64 major, uint64 minor, uint64 patch, @string pre, @string metadata) {
    ref var v = ref heap<Version>(new Version(
        major: major,
        minor: minor,
        patch: patch,
        pre: pre,
        metadata: metadata,
        original: ""
    ), out var Ꮡv);

    v.original = v.String();

    return Ꮡv;
}

public static ж<Version> MustParse(@string v) {
    var (sv, err) = NewVersion(v);
    if (err != nil) {
        throw panic(err);
    }
    return sv;
}

internal static @string String⁔(/*this*/ Version v) {
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);

    fmt.Fprintf(new bytes_BufferжWriter(Ꮡbuf), "%d.%d.%d"u8, v.major, v.minor, v.patch);
    if (v.pre != ""u8) {
        fmt.Fprintf(new bytes_BufferжWriter(Ꮡbuf), "-%s"u8, v.pre);
    }
    if (v.metadata != ""u8) {
        fmt.Fprintf(new bytes_BufferжWriter(Ꮡbuf), "+%s"u8, v.metadata);
    }

    return Ꮡbuf.String();
}

internal static @string Original⁔(/*this*/ ref Version v) {
    return v.original;
}

internal static uint64 Major⁔(/*this*/ Version v) {
    return v.major;
}

internal static uint64 Minor⁔(/*this*/ Version v) {
    return v.minor;
}

internal static uint64 Patch⁔(/*this*/ Version v) {
    return v.patch;
}

internal static @string Prerelease⁔(/*this*/ Version v) {
    return v.pre;
}

internal static @string Metadata⁔(/*this*/ Version v) {
    return v.metadata;
}

internal static @string originalVPrefix⁔(/*this*/ Version v) {
    if (v.original != ""u8 && v.original[..1] == "v") {
        return v.original[..1];
    }
    return "";
}

internal static Version IncPatch⁔(/*this*/ Version v) {
    var vNext = v;
    if (v.pre != ""u8) {
        vNext.metadata = "";
        vNext.pre = "";
    } else {
        vNext.metadata = "";
        vNext.pre = "";
        if (v.patch == math.MaxUint64) {
            throw panic("patch version increment would overflow uint64");
        }
        vNext.patch = v.patch + 1;
    }
    vNext.original = v.originalVPrefix() + ""u8 + vNext.String();
    return vNext;
}

internal static Version IncMinor⁔(/*this*/ Version v) {
    var vNext = v;
    vNext.metadata = "";
    vNext.pre = "";
    vNext.patch = 0;
    if (v.minor == math.MaxUint64) {
        throw panic("minor version increment would overflow uint64");
    }
    vNext.minor = v.minor + 1;
    vNext.original = v.originalVPrefix() + ""u8 + vNext.String();
    return vNext;
}

internal static Version IncMajor⁔(/*this*/ Version v) {
    var vNext = v;
    vNext.metadata = "";
    vNext.pre = "";
    vNext.patch = 0;
    vNext.minor = 0;
    if (v.major == math.MaxUint64) {
        throw panic("major version increment would overflow uint64");
    }
    vNext.major = v.major + 1;
    vNext.original = v.originalVPrefix() + ""u8 + vNext.String();
    return vNext;
}

internal static (Version, error) SetPrerelease⁔(/*this*/ Version v, @string prerelease) {
    var vNext = v;
    if (len(prerelease) > 0) {
        var err = validatePrerelease(prerelease); if (err != nil) {
            return (vNext, err);
        }
    }
    vNext.pre = prerelease;
    vNext.original = v.originalVPrefix() + ""u8 + vNext.String();
    return (vNext, default);
}

internal static (Version, error) SetMetadata⁔(/*this*/ Version v, @string metadata) {
    var vNext = v;
    if (len(metadata) > 0) {
        var err = validateMetadata(metadata); if (err != nil) {
            return (vNext, err);
        }
    }
    vNext.metadata = metadata;
    vNext.original = v.originalVPrefix() + ""u8 + vNext.String();
    return (vNext, default);
}

internal static bool LessThan⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    return Ꮡv.Compare(o) < 0;
}

internal static bool LessThanEqual⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    return Ꮡv.Compare(o) <= 0;
}

internal static bool GreaterThan⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    return Ꮡv.Compare(o) > 0;
}

internal static bool GreaterThanEqual⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    return Ꮡv.Compare(o) >= 0;
}

internal static bool Equal⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    if (Ꮡv == o) {
        return true;
    }
    if (Ꮡv == nil || o == nil) {
        return false;
    }
    return Ꮡv.Compare(o) == 0;
}

internal static nint Compare⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    ref var v = ref Ꮡv.DerefOrNull();

    {
        nint d = compareSegment(Ꮡv.Major(), o.Major()); if (d != 0) {
            return d;
        }
    }
    {
        nint d = compareSegment(Ꮡv.Minor(), o.Minor()); if (d != 0) {
            return d;
        }
    }
    {
        nint d = compareSegment(Ꮡv.Patch(), o.Patch()); if (d != 0) {
            return d;
        }
    }

    @string ps = v.pre;
    @string po = o.Prerelease();

    if (ps == ""u8 && po == ""u8) {
        return 0;
    }
    if (ps == ""u8) {
        return 1;
    }
    if (po == ""u8) {
        return -1;
    }

    return comparePrerelease(ps, po);
}

internal static error UnmarshalJSON⁔(/*this*/ ref Version v, slice<byte> b) {
    ref var s = ref heap(new @string(), out var Ꮡs);
    var errΔ1 = json.Unmarshal(b, Ꮡs); if (errΔ1 != nil) {
        return errΔ1;
    }
    var (temp, err) = NewVersion(s);
    if (err != nil) {
        return err;
    }
    v.major = temp.major;
    v.minor = temp.minor;
    v.patch = temp.patch;
    v.pre = temp.pre;
    v.metadata = temp.metadata;
    v.original = temp.original;
    return default;
}

internal static (slice<byte>, error) MarshalJSON⁔(/*this*/ Version v) {
    return json.Marshal(v.String());
}

internal static error UnmarshalText⁔(/*this*/ ref Version v, slice<byte> text) {
    var (temp, err) = NewVersion((@string)text);
    if (err != nil) {
        return err;
    }

    v = temp.Value;

    return default;
}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ Version v) {
    return (slice<byte>(v.String()), default);
}

internal static error Scan⁔(/*this*/ ref Version v, any value) {
    @string s = default;
    switch (value.type()) {
    case @string t: {
        s = t;
        break;
    }
    case slice<byte> t: {
        s = (@string)t;
        break;
    }
    case null: {
        return fmt.Errorf("cannot scan nil into Version"u8);
    }
    default: {
        var t = value;
        return fmt.Errorf("unsupported Scan type %T"u8, value);
    }}
    var (temp, err) = NewVersion(s);
    if (err != nil) {
        return err;
    }
    v.major = temp.major;
    v.minor = temp.minor;
    v.patch = temp.patch;
    v.pre = temp.pre;
    v.metadata = temp.metadata;
    v.original = temp.original;
    return default;
}

internal static (driverꓸValue, error) Value⁔(/*this*/ Version v) {
    return (v.String(), default);
}

internal static nint compareSegment(uint64 v, uint64 o) {
    if (v < o) {
        return -1;
    }
    if (v > o) {
        return 1;
    }

    return 0;
}

internal static nint comparePrerelease(@string v, @string o) {
    var sparts = strings.Split(v, ".");
    var oparts = strings.Split(o, ".");

    nint slen = len(sparts);
    nint olen = len(oparts);

    nint l = slen;
    if (olen > slen) {
        l = olen;
    }

    for (nint i = 0; i < l; i++) {
        @string stemp = "";
        if (i < slen) {
            stemp = sparts[i];
        }

        @string otemp = "";
        if (i < olen) {
            otemp = oparts[i];
        }

        nint d = comparePrePart(stemp, otemp);
        if (d != 0) {
            return d;
        }
    }

    return 0;
}

internal static nint comparePrePart(@string s, @string o) {
    if (s == o) {
        return 0;
    }

    if (s == ""u8) {
        if (o != ""u8) {
            return -1;
        }
        return 1;
    }

    if (o == ""u8) {
        if (s != ""u8) {
            return 1;
        }
        return -1;
    }

    var (oi, n1) = strconv.ParseUint(o, 10, 64);
    var (si, n2) = strconv.ParseUint(s, 10, 64);

    if (n1 != nil && n2 != nil) {
        if (s > o) {
            return 1;
        }
        return -1;
    } else if (n1 != nil) {
        return -1;
    } else if (n2 != nil) {
        return 1;
    }
    if (si > oi) {
        return 1;
    }
    return -1;
}

internal static bool containsOnly(@string s, @string comp) {
    return strings.IndexFunc(s, [GoFunc("containsOnly.func1")] (rune r) => !strings.ContainsRune(comp, r)) == -1;
}

internal static error validatePrerelease(@string p) {
    var eparts = strings.Split(p, ".");
    foreach (var (_, pΔ1) in range(eparts)) {
        if (pΔ1 == ""u8) {
            return ErrInvalidPrerelease;
        } else if (containsOnly(pΔ1, num)) {
            if (len(pΔ1) > 1 && pΔ1[0] == '0') {
                return ErrSegmentStartsZero;
            }
        } else if (!containsOnly(pΔ1, allowed)) {
            return ErrInvalidPrerelease;
        }
    }

    return default;
}

internal static error validateMetadata(@string m) {
    var eparts = strings.Split(m, ".");
    foreach (var (_, p) in range(eparts)) {
        if (p == ""u8) {
            return ErrInvalidMetadata;
        } else if (!containsOnly(p, allowed)) {
            return ErrInvalidMetadata;
        }
    }
    return default;
}

internal static error validateVersion(slice<@string> m) {
    error err = default;
    @string v = default;
    if (m[1] != "") {
        if (len(m[1]) > 1 && m[1][0] == '0') {
            return ErrSegmentStartsZero;
        }
        (_, err) = strconv.ParseUint(m[1], 10, 64);
        if (err != nil) {
            return fmt.Errorf("error parsing version segment: %w"u8, err);
        }
    }

    if (m[2] != "") {
        v = strings.TrimPrefix(m[2], ".");
        if (len(v) > 1 && v[0] == '0') {
            return ErrSegmentStartsZero;
        }
        (_, err) = strconv.ParseUint(v, 10, 64);
        if (err != nil) {
            return fmt.Errorf("error parsing version segment: %w"u8, err);
        }
    }

    if (m[3] != "") {
        v = strings.TrimPrefix(m[3], ".");
        if (len(v) > 1 && v[0] == '0') {
            return ErrSegmentStartsZero;
        }
        (_, err) = strconv.ParseUint(v, 10, 64);
        if (err != nil) {
            return fmt.Errorf("error parsing version segment: %w"u8, err);
        }
    }

    if (m[5] != "") {
        err = validatePrerelease(m[5]); if (err != nil) {
            return err;
        }
    }

    if (m[8] != "") {
        err = validateMetadata(m[8]); if (err != nil) {
            return err;
        }
    }

    return default;
}

} // end semver_package
