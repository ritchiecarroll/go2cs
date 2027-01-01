// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.go_version;

using driver = database.sql.driver_package;
using fmt = fmt_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using sync = sync_package;
using database.sql;
using ꓸꓸꓸOption = variadic<version_package.Option>;

partial class version_package {

internal static ж<regexp.Regexp> versionRegexp;
internal static readonly ж<sync.Once> ᏑversionRegexpOnce = new StaticBox<sync.Once>(default(sync.Once));
internal static ref sync.Once versionRegexpOnce => ref ((StaticBox<sync.Once>)ᏑversionRegexpOnce).ValueSlot;
internal static ж<regexp.Regexp> semverRegexp;
internal static readonly ж<sync.Once> ᏑsemverRegexpOnce = new StaticBox<sync.Once>(default(sync.Once));
internal static ref sync.Once semverRegexpOnce => ref ((StaticBox<sync.Once>)ᏑsemverRegexpOnce).ValueSlot;

internal static ж<regexp.Regexp> getVersionRegexp() {
    ᏑversionRegexpOnce.Do([GoFunc("getVersionRegexp.func1")] () => {
        versionRegexp = regexp.MustCompile("^"u8 + VersionRegexpRaw + "$"u8);
    });
    return versionRegexp;
}

internal static ж<regexp.Regexp> getSemverRegexp() {
    ᏑsemverRegexpOnce.Do([GoFunc("getSemverRegexp.func1")] () => {
        semverRegexp = regexp.MustCompile("^"u8 + SemverRegexpRaw + "$"u8);
    });
    return semverRegexp;
}

public static readonly @string VersionRegexpRaw = "v?([0-9]+(\\.[0-9]+)*?)(-([0-9]+[0-9A-Za-z\\-~]*(\\.[0-9A-Za-z\\-~]+)*)|(-?([A-Za-z\\-~]+[0-9A-Za-z\\-~]*(\\.[0-9A-Za-z\\-~]+)*)))?(\\+([0-9A-Za-z\\-~]+(\\.[0-9A-Za-z\\-~]+)*))??";
public static readonly @string SemverRegexpRaw = "v?([0-9]+(\\.[0-9]+)*?)(-([0-9]+[0-9A-Za-z\\-~]*(\\.[0-9A-Za-z\\-~]+)*)|(-([A-Za-z\\-~]+[0-9A-Za-z\\-~]*(\\.[0-9A-Za-z\\-~]+)*)))?(\\+([0-9A-Za-z\\-~]+(\\.[0-9A-Za-z\\-~]+)*))??";

public partial struct options {
    internal @string prefix;
}

public delegate void Option(ж<options> _);

public static Option WithPrefix(@string prefix) {
    return [GoFunc("WithPrefix.func1")] (ж<options> o) => {
        o.prefix = prefix;
    };
}

partial struct Version {
    internal @string metadata;
    internal @string pre;
    internal slice<int64> segments;
    internal nint si;
    internal @string original;
    internal @string prefix;
}

public static (ж<Version>, error) NewVersion(@string v, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    var options = Ꮡ(new options());
    foreach (var (_, opt) in range(opts)) {
        if (opt != nil) {
            opt(options);
        }
    }

    @string vToParse = v;
    if (options.prefix != ""u8) {
        if (!strings.HasPrefix(v, options.prefix)) {
            return (default, fmt.Errorf("version %q does not have prefix %q"u8, v, options.prefix));
        }
        vToParse = strings.TrimPrefix(v, options.prefix);
    }

    var (ver, err) = newVersion(vToParse, getVersionRegexp());
    if (err != nil) {
        return (default, err);
    }
    ver.prefix = options.prefix;
    ver.original = v;
    return (ver, default);
}

public static (ж<Version>, error) NewSemver(@string v) {
    return newVersion(v, getSemverRegexp());
}

internal static (ж<Version>, error) newVersion(@string v, ж<regexp.Regexp> pattern) {
    var matches = pattern.FindStringSubmatch(v);
    if (matches == nil) {
        return (default, fmt.Errorf("malformed version: %s"u8, v));
    }
    var segmentsStr = strings.Split(matches[1], ".");
    var segments = new slice<int64>(len(segmentsStr));
    foreach (var (i, str) in range(segmentsStr)) {
        var (val, err) = strconv.ParseInt(str, 10, 64);
        if (err != nil) {
            return (default, fmt.Errorf(
                "error parsing version: %s"u8, err));
        }

        segments[i] = val;
    }

    for (nint i = len(segments); i < 3; i++) {
        segments = append(segments, (int64)0);
    }

    ref var pre = ref heap<@string>(matches[7], out var Ꮡpre);
    if (pre == ""u8) {
        pre = matches[4];
    }

    return (Ꮡ(new Version(
        metadata: matches[10],
        pre: pre,
        segments: segments,
        si: len(segmentsStr),
        original: v
    )), default);
}

public static ж<Version> Must(ж<Version> v, error err) {
    if (err != nil) {
        throw panic(err);
    }

    return v;
}

internal static nint Compare⁔(/*this*/ ref Version v, ж<Version> Ꮡother) {
    ref var other = ref Ꮡother.DerefOrNull();

    if (v.String() == other.String()) {
        return 0;
    }

    if (v.equalSegments(Ꮡother)) {
        @string preSelf = v.Prerelease();
        @string preOther = other.Prerelease();
        if (preSelf == ""u8 && preOther == ""u8) {
            return 0;
        }
        if (preSelf == ""u8) {
            return 1;
        }
        if (preOther == ""u8) {
            return -1;
        }

        return comparePrereleases(preSelf, preOther);
    }

    var segmentsSelf = v.Segments64();
    var segmentsOther = other.Segments64();
    nint lenSelf = len(segmentsSelf);
    nint lenOther = len(segmentsOther);
    nint hS = lenSelf;
    if (lenSelf < lenOther) {
        hS = lenOther;
    }
    for (nint i = 0; i < hS; i++) {
        if (i > lenSelf - 1) {
            if (!allZero(segmentsOther.slice(i))) {
                return -1;
            }
            break;
        } else if (i > lenOther - 1) {
            if (!allZero(segmentsSelf.slice(i))) {
                return 1;
            }
            break;
        }
        var lhs = segmentsSelf[i];
        var rhs = segmentsOther[i];
        if (lhs == rhs) {
            continue;
        } else if (lhs < rhs) {
            return -1;
        }
        return 1;
    }

    return 0;
}

internal static bool equalSegments⁔(/*this*/ ref Version v, ж<Version> Ꮡother) {
    ref var other = ref Ꮡother.DerefOrNull();

    var segmentsSelf = v.Segments64();
    var segmentsOther = other.Segments64();

    if (len(segmentsSelf) != len(segmentsOther)) {
        return false;
    }
    foreach (var (i, vΔ1) in range(segmentsSelf)) {
        if (vΔ1 != segmentsOther[i]) {
            return false;
        }
    }
    return true;
}

internal static bool allZero(slice<int64> segs) {
    foreach (var (_, s) in range(segs)) {
        if (s != 0) {
            return false;
        }
    }
    return true;
}

internal static nint comparePart(@string preSelf, @string preOther) {
    if (preSelf == preOther) {
        return 0;
    }

    int64 selfInt = default;
    var selfNumeric = true;
    (selfInt, var err) = strconv.ParseInt(preSelf, 10, 64);
    if (err != nil) {
        selfNumeric = false;
    }

    int64 otherInt = default;
    var otherNumeric = true;
    (otherInt, err) = strconv.ParseInt(preOther, 10, 64);
    if (err != nil) {
        otherNumeric = false;
    }

    if (preSelf == ""u8) {
        if (otherNumeric) {
            return -1;
        }
        return 1;
    }

    if (preOther == ""u8) {
        if (selfNumeric) {
            return 1;
        }
        return -1;
    }

    if (selfNumeric && !otherNumeric) {
        return -1;
    } else if (!selfNumeric && otherNumeric) {
        return 1;
    } else if (!selfNumeric && !otherNumeric && preSelf > preOther) {
        return 1;
    } else if (selfInt > otherInt) {
        return 1;
    }

    return -1;
}

internal static nint comparePrereleases(@string v, @string other) {
    if (v == other) {
        return 0;
    }

    var selfPreReleaseMeta = strings.Split(v, ".");
    var otherPreReleaseMeta = strings.Split(other, ".");

    nint selfPreReleaseLen = len(selfPreReleaseMeta);
    nint otherPreReleaseLen = len(otherPreReleaseMeta);

    nint biggestLen = otherPreReleaseLen;
    if (selfPreReleaseLen > otherPreReleaseLen) {
        biggestLen = selfPreReleaseLen;
    }

    for (nint i = 0; i < biggestLen; i = i + 1) {
        @string partSelfPre = "";
        if (i < selfPreReleaseLen) {
            partSelfPre = selfPreReleaseMeta[i];
        }

        @string partOtherPre = "";
        if (i < otherPreReleaseLen) {
            partOtherPre = otherPreReleaseMeta[i];
        }

        nint compare = comparePart(partSelfPre, partOtherPre);
        if (compare != 0) {
            return compare;
        }
    }

    return 0;
}

internal static ж<Version> Core⁔(/*this*/ ref Version v) {
    var segments = v.Segments64();
    @string segmentsOnly = fmt.Sprintf("%d.%d.%d"u8, segments[0], segments[1], segments[2]);
    var (ᴛ1, ᴛ2) = NewVersion(segmentsOnly);
    return Must(ᴛ1, ᴛ2);
}

internal static bool Equal⁔(/*this*/ ж<Version> Ꮡv, ж<Version> o) {
    ref var v = ref Ꮡv.DerefOrNull();

    if (Ꮡv == nil || o == nil) {
        return Ꮡv == o;
    }

    return v.Compare(o) == 0;
}

internal static bool GreaterThan⁔(/*this*/ ref Version v, ж<Version> o) {
    return v.Compare(o) > 0;
}

internal static bool GreaterThanOrEqual⁔(/*this*/ ref Version v, ж<Version> o) {
    return v.Compare(o) >= 0;
}

internal static bool LessThan⁔(/*this*/ ref Version v, ж<Version> o) {
    return v.Compare(o) < 0;
}

internal static bool LessThanOrEqual⁔(/*this*/ ref Version v, ж<Version> o) {
    return v.Compare(o) <= 0;
}

internal static @string Metadata⁔(/*this*/ ref Version v) {
    return v.metadata;
}

internal static @string Prerelease⁔(/*this*/ ref Version v) {
    return v.pre;
}

internal static slice<nint> Segments⁔(/*this*/ ref Version v) {
    var segmentSlice = new slice<nint>(len(v.segments));
    foreach (var (i, vΔ1) in range(v.segments)) {
        segmentSlice[i] = (nint)vΔ1;
    }
    return segmentSlice;
}

internal static slice<int64> Segments64⁔(/*this*/ ref Version v) {
    var result = new slice<int64>(len(v.segments));
    copy(result, v.segments);
    return result;
}

internal static @string String⁔(/*this*/ ref Version v) {
    return (@string)v.bytes();
}

internal static slice<byte> bytes⁔(/*this*/ ref Version v) {
    slice<byte> buf = default;
    foreach (var (i, s) in range(v.segments)) {
        if (i > 0) {
            buf = append(buf, (byte)'.');
        }
        buf = strconv.AppendInt(buf, s, 10);
    }

    if (v.pre != ""u8) {
        buf = append(buf, (byte)'-');
        buf = append(buf, v.pre.ꓸꓸꓸ);
    }

    if (v.metadata != ""u8) {
        buf = append(buf, (byte)'+');
        buf = append(buf, v.metadata.ꓸꓸꓸ);
    }

    return buf;
}

internal static @string Original⁔(/*this*/ ref Version v) {
    return v.original;
}

internal static @string Prefix⁔(/*this*/ ref Version v) {
    return v.prefix;
}

internal static error UnmarshalText⁔(/*this*/ ref Version v, slice<byte> b) {
    var (temp, err) = NewVersion((@string)b);
    if (err != nil) {
        return err;
    }

    v = temp.Value;

    return default;
}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ ref Version v) {
    return (slice<byte>(v.String()), default);
}

internal static error Scan⁔(/*this*/ ref Version v, any src) {
    switch (src.type()) {
    case @string srcΔ1: {
        return v.UnmarshalText(slice<byte>(srcΔ1));
    }
    case null: {
        return default;
    }
    default: {
        var srcΔ1 = src;
        return fmt.Errorf("cannot scan %T as Version"u8, srcΔ1);
    }}
}

internal static (driverꓸValue, error) Value⁔(/*this*/ ref Version v) {
    return (v.String(), default);
}

} // end version_package
