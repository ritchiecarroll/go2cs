// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using rand = math.rand_package;
using time = time_package;
using flags = go.github.com.google.go_cmp.cmp.@internal.flags_package;
using go.github.com.google.go_cmp.cmp.@internal;
using math;

partial class diff_package {

partial struct EditType /*num:uint8*/;

public static EditType Identity => /* iota */ 0;
public static EditType UniqueX => 1;
public static EditType UniqueY => 2;
public static EditType Modified => 3;

partial struct EditScript /*[]EditType*/;

internal static @string String⁔(/*this*/ EditScript es) {
    var b = new slice<byte>(len(es));
    foreach (var (i, e) in range<EditType>(es)) {
        switch (e) {
        case var ᴛ when ᴛ == Identity: {
            b[i] = (byte)'.';
            break;
        }
        case var ᴛ when ᴛ == UniqueX: {
            b[i] = (byte)'X';
            break;
        }
        case var ᴛ when ᴛ == UniqueY: {
            b[i] = (byte)'Y';
            break;
        }
        case var ᴛ when ᴛ == Modified: {
            b[i] = (byte)'M';
            break;
        }
        default: {
            throw panic("invalid edit-type");
            break;
        }}

    }
    return (@string)b;
}

internal partial struct stats_s /*dyn*/ {
    public nint NI, NX, NY, NM;
}

internal static stats_s /*s*/ stats⁔(/*this*/ EditScript es) {
    stats_s s = default;

    foreach (var (_, e) in range<EditType>(es)) {
        switch (e) {
        case var ᴛ when ᴛ == Identity: {
            s.NI++;
            break;
        }
        case var ᴛ when ᴛ == UniqueX: {
            s.NX++;
            break;
        }
        case var ᴛ when ᴛ == UniqueY: {
            s.NY++;
            break;
        }
        case var ᴛ when ᴛ == Modified: {
            s.NM++;
            break;
        }
        default: {
            throw panic("invalid edit-type");
            break;
        }}

    }
    return s;
}

internal static nint Dist⁔(/*this*/ EditScript es) { return len(es) - es.stats().NI; }

internal static nint LenX⁔(/*this*/ EditScript es) { return len(es) - es.stats().NY; }

internal static nint LenY⁔(/*this*/ EditScript es) { return len(es) - es.stats().NX; }

public delegate Result EqualFunc(nint ix, nint iy);

partial struct Result {
    public nint NumSame, NumDiff;
}

public static Result BoolResult(bool b) {
    if (b) {
        return new Result(NumSame: 1);
    } else {
        return new Result(NumDiff: 2);
    }
}

internal static bool Equal⁔(/*this*/ Result r) { return r.NumDiff == 0; }

internal static bool Similar⁔(/*this*/ Result r) {
    return r.NumSame + 1 >= r.NumDiff;
}

internal static bool randBool = rand.New(rand.NewSource(time.Now().Unix())).Intn(2) == 0;

public static EditScript /*es*/ Difference(nint nx, nint ny, EqualFunc f) {
    ref var fwdPath = ref heap<path>(new path(+1, new point(0, 0), new EditScript(0, (nx + ny) / 2)), out var ᏑfwdPath);
    ref var revPath = ref heap<path>(new path(-1, new point(nx, ny), new EditScript(0)), out var ᏑrevPath);
    var fwdFrontier = fwdPath.point;
    var revFrontier = revPath.point;

    nint searchBudget = 4 * (nx + ny);

    f = debug.Begin(nx, ny, f, ᏑfwdPath.Ꮡes, ᏑrevPath.Ꮡes);

    if (flags.Deterministic || randBool) {
        goto forwardSearch;
    } else {
        goto reverseSearch;
    }

forwardSearch:
    {
        if (fwdFrontier.X >= revFrontier.X || fwdFrontier.Y >= revFrontier.Y || searchBudget == 0) {
            goto finishSearch;
        }
        for ((var stop1, var stop2, nint i) = (false, false, 0); !(stop1 && stop2) && searchBudget > 0; i++) {
            nint z = zigzag(i);
            var p = new point(fwdFrontier.X + z, fwdFrontier.Y - z);
            switch (ᐧ) {
            case {} when p.X >= revPath.X || p.Y < fwdPath.Y: {
                stop1 = true;
                break;
            }
            case {} when p.Y >= revPath.Y || p.X < fwdPath.X: {
                stop2 = true;
                break;
            }
            case {} when f(p.X, p.Y).Equal(): {
                fwdPath.connect(p, f);
                fwdPath.append(Identity);
                while (fwdPath.X < revPath.X && fwdPath.Y < revPath.Y) {
                    if (!f(fwdPath.X, fwdPath.Y).Equal()) {
                        break;
                    }
                    fwdPath.append(Identity);
                }
                fwdFrontier = fwdPath.point;
                (stop1, stop2) = (true, true);
                break;
            }
            default: {
                searchBudget--;
                break;
            }}

            debug.Update();
        }
        if (revPath.X - fwdFrontier.X >= revPath.Y - fwdFrontier.Y) {
            fwdFrontier.X++;
        } else {
            fwdFrontier.Y++;
        }
        goto reverseSearch;
    }

reverseSearch:
    {
        if (fwdFrontier.X >= revFrontier.X || fwdFrontier.Y >= revFrontier.Y || searchBudget == 0) {
            goto finishSearch;
        }
        for ((var stop1, var stop2, nint i) = (false, false, 0); !(stop1 && stop2) && searchBudget > 0; i++) {
            nint z = zigzag(i);
            var p = new point(revFrontier.X - z, revFrontier.Y + z);
            switch (ᐧ) {
            case {} when fwdPath.X >= p.X || revPath.Y < p.Y: {
                stop1 = true;
                break;
            }
            case {} when fwdPath.Y >= p.Y || revPath.X < p.X: {
                stop2 = true;
                break;
            }
            case {} when f(p.X - 1, p.Y - 1).Equal(): {
                revPath.connect(p, f);
                revPath.append(Identity);
                while (fwdPath.X < revPath.X && fwdPath.Y < revPath.Y) {
                    if (!f(revPath.X - 1, revPath.Y - 1).Equal()) {
                        break;
                    }
                    revPath.append(Identity);
                }
                revFrontier = revPath.point;
                (stop1, stop2) = (true, true);
                break;
            }
            default: {
                searchBudget--;
                break;
            }}

            debug.Update();
        }
        if (revFrontier.X - fwdPath.X >= revFrontier.Y - fwdPath.Y) {
            revFrontier.X--;
        } else {
            revFrontier.Y--;
        }
        goto forwardSearch;
    }

finishSearch:
    fwdPath.connect(revPath.point, f);
    for (nint i = len(revPath.es) - 1; i >= 0; i--) {
        var t = revPath.es[i];
        revPath.es = revPath.es.slice(0, i);
        fwdPath.append(t);
    }
    debug.Finish();
    return fwdPath.es;
}

partial struct path {
    internal nint dir;
    /*embed*/ internal point point;
    internal EditScript es;
}

internal static void connect⁔(/*this*/ ref path p, point dst, EqualFunc f) {
    if (p.dir > 0) {
        while (dst.X > p.X && dst.Y > p.Y) {
            var r = f(p.X, p.Y);
            switch (ᐧ) {
            case {} when r.Equal(): {
                p.append(Identity);
                break;
            }
            case {} when r.Similar(): {
                p.append(Modified);
                break;
            }
            case {} when dst.X - p.X >= dst.Y - p.Y: {
                p.append(UniqueX);
                break;
            }
            default: {
                p.append(UniqueY);
                break;
            }}

        }
        while (dst.X > p.X) {
            p.append(UniqueX);
        }
        while (dst.Y > p.Y) {
            p.append(UniqueY);
        }
    } else {
        while (p.X > dst.X && p.Y > dst.Y) {
            var r = f(p.X - 1, p.Y - 1);
            switch (ᐧ) {
            case {} when r.Equal(): {
                p.append(Identity);
                break;
            }
            case {} when r.Similar(): {
                p.append(Modified);
                break;
            }
            case {} when p.Y - dst.Y >= p.X - dst.X: {
                p.append(UniqueY);
                break;
            }
            default: {
                p.append(UniqueX);
                break;
            }}

        }
        while (p.X > dst.X) {
            p.append(UniqueX);
        }
        while (p.Y > dst.Y) {
            p.append(UniqueY);
        }
    }
}

internal static void append⁔(/*this*/ ref path p, EditType t) {
    p.es = append(p.es, t);
    switch (t) {
    case var ᴛ when ᴛ == Identity || ᴛ == Modified: {
        p.point.add(p.dir, p.dir);
        break;
    }
    case var ᴛ when ᴛ == UniqueX: {
        p.point.add(p.dir, 0);
        break;
    }
    case var ᴛ when ᴛ == UniqueY: {
        p.point.add(0, p.dir);
        break;
    }}

    debug.Update();
}

partial struct point {
    public nint X, Y;
}

internal static void add⁔(/*this*/ ref point p, nint dx, nint dy) {
    p.X += dx;
    p.Y += dy;
}

internal static nint zigzag(nint x) {
    if ((x & 1) != 0) {
        x = ~x;
    }
    return x >> 1;
}

} // end diff_package
