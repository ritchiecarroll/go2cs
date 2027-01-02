namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct pnode {
    internal nint n;
    internal ж<pnode> next;
}

partial struct pname /*@string*/;

partial struct pcode /*num:int32*/;

partial interface pshape {
    nint Area();
}

internal static @string pdigits(nint n) {
    if (n < 10) {
        return (@string)(rune)('0' + n);
    }
    return pdigits(n / 10) + ((@string)(rune)('0' + n % 10));
}

internal static partial @string /*out*/ pcallers(nint skip) {
    @string @out = default;

    var pcs = new slice<uintptr>(64);
    var frames = runtime.CallersFrames(pcs.slice(0, runtime.Callers(skip + 2, pcs)));
    for (;;) {
        var (f, more) = frames.Next();
        if (len(f.Function) > 5 && f.Function[..5] == "main.") {
            @out += " " + f.Function[5..] + ":" + pdigits(f.Line);
        } else if (len(f.Function) > 8 && f.Function[..8] == "runtime." && f.Function != "runtime.main"u8 && f.Function != "runtime.goexit"u8) {
            @out += " " + f.Function[8..];
        }
        if (!more) {
            return @out;
        }
    }
}

internal static @string /*out*/ pprinted() {
    @string @out = default;

    @string text = stackText();
    @string line = "";
    @string name = "";
    for (nint i = 0; i < len(text); i++) {
        if (text[i] != '\n') {
            line += ((@string)text[i]);
            continue;
        }
        if (len(line) > 0 && line[0] == '\t' && name != ""u8) {
            nint from = 0;
            nint to = len(line);
            foreach (var j in range(len(line))) {
                if (line[j] == ':') {
                    from = j;
                } else if (line[j] == ' ' && to == len(line) && from > 0) {
                    to = j;
                }
            }
            @out += " " + name + line.slice(from, to);
        } else if (len(line) > 5 && line[..5] == "main." && !hasSub(line, "main.stackText(") && !hasSub(line, "main.pprinted(")) {
            name = line[5..];
            for (nint j = len(name) - 1; j > 0; j--) {
                if (name[j] == '(') {
                    name = name.slice(0, j);
                    break;
                }
            }
            line = "";
            continue;
        } else if (len(line) > 6 && line[..6] == "panic(") {
            @out += " panic"u8;
        }
        (line, name) = ("", "");
    }
    return @out;
}

internal static partial void pshow(@string what, any r) {
    fmt.Println(what + ":", r);
    fmt.Println("  callers:" + pcallers(1));
    fmt.Println("  printed:" + pprinted());
}

internal static partial void pkind(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("pkind.func1")] () => {
        pshow(what, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint pwalk(this ref pnode p, nint depth) {
    if (depth == 0) {
        return slice<nint>([1])[p.n];
    }
    return p.pwalk(depth - 1);
}

internal static void pset<K, V>(map<K, V> m, K k, V v) {
    k = k.ΔCopy();

    m[k] = v.ΔCopy();
}

internal static partial void ptwice() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("ptwice.func1")] () => {
        pshow("second panic", recover());
    }, ref ᒐ);
    defer([GoFunc("ptwice.func2")] () => {
        slice<nint> s = default;
        _ = s[3];
    }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pagain() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("pagain.func1")] () => {
        pshow("raised again", recover());
    }, ref ᒐ);
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("pagain.func2")] () => {
        var r = recover();
        pshow("recovered first", r);
        throw panic(r);
    }, ref ᒐ);
    (Ꮡ(new pnode(n: 5))).pwalk(2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pstill() { GoFrame ᒐ = default; try {
    defer([GoFunc("pstill.func1")] () => {
        recover();
    }, ref ᒐ);
    defer(ᴛ1 => pshow("not recovered yet", ᴛ1), (any)(default), ref ᒐ);
    any x = 1.5D;
    _ = x._<pshape>();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pafter() { GoFrame ᒐ = default; try {
    func([GoFunc("pafter.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("pafter.func1.1")] () => {
            recover();
        }, ref ᒐ);
        channel<nint> c = default;
        close(c);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    pshow("after the recovery", default);
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("pafter.func2")] () => {
        pshow("no panic", recover());
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void phelper(any r) {
    if (r != nil) {
        pshow("in a helper", r);
    }
}

internal static partial void pviaHelper() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("pviaHelper.func1")] () => {
        phelper(recover());
    }, ref ᒐ);
    (Ꮡ(new pnode())).next.n++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void prec(this ref pnode p) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    pshow("in a method", recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pmethod() { GoFrame ᒐ = default; try {
    var p = Ꮡ(new pnode(n: 7));
    var pʗ1 = p;
    defer(pʗ1.prec, ref ᒐ, recovers: true);
    p.pwalk(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void panicFrames() {
    var s = slice<nint>([1, 2]);
    ref var a = ref heap<array<nint>>(out var Ꮡa);
    a = new nint[]{}.array(3);
    @string str = "abc";
    ref var n = ref heap<nint>(out var Ꮡn);
    n = 5;
    nint neg = -1;
    any x = (nint)1, nx = default;
    error e = fmt.Errorf("x"u8), ne = default;

    var sʗ1 = s;
    pkind("index", [GoFunc("panicFrames.func1")] () => {
        fmt.Println(sʗ1[Ꮡn.Value]);
    });
    var sʗ2 = s;
    pkind("negative index", [GoFunc("panicFrames.func2")] () => {
        sʗ2[neg] = 1;
    });
    var aʗ1 = a;
    pkind("array index", [GoFunc("panicFrames.func3")] () => {
        fmt.Println(aʗ1[Ꮡn.Value]);
    });
    pkind("string index", [GoFunc("panicFrames.func4")] () => {
        fmt.Println(str[Ꮡn.Value]);
    });
    var sʗ3 = s;
    pkind("slice bound", [GoFunc("panicFrames.func5")] () => {
        fmt.Println(sʗ3.slice(0, Ꮡn.Value));
    });
    var sʗ4 = s;
    pkind("slice order", [GoFunc("panicFrames.func6")] () => {
        fmt.Println(sʗ4.slice(Ꮡn.Value - 3, Ꮡn.Value - 4));
    });
    pkind("string bound", [GoFunc("panicFrames.func7")] () => {
        fmt.Println(str.slice(Ꮡn.Value));
    });
    var sʗ5 = s;
    pkind("slice to array", [GoFunc("panicFrames.func8")] () => {
        fmt.Println(new array<nint>(sʗ5, 3));
    });
    pkind("shift", [GoFunc("panicFrames.func9")] () => {
        fmt.Println(((nint)1).Lsh((int64)(neg)));
    });
    var xʗ1 = x;
    pkind("assertion", [GoFunc("panicFrames.func10")] () => {
        fmt.Println(xʗ1._<@string>());
    });
    var nxʗ1 = nx;
    pkind("assertion of nil", [GoFunc("panicFrames.func11")] () => {
        fmt.Println(nxʗ1._<@string>());
    });
    var eʗ1 = e;
    pkind("assertion of an error", [GoFunc("panicFrames.func12")] () => {
        fmt.Println(eʗ1._<ж<pfail>>().OrTypedNil());
    });
    var xʗ2 = x;
    pkind("assertion to an interface", [GoFunc("panicFrames.func13")] () => {
        fmt.Println(xʗ2._<pshape>());
    });
    var neʗ1 = ne;
    pkind("nil to an interface", [GoFunc("panicFrames.func14")] () => {
        fmt.Println(neʗ1._<pshape>());
    });
    pkind("map of strings", [GoFunc("panicFrames.func15")] () => {
        map<pname, nint> m = default;
        m[(@string)"a"] = 1;
    });
    pkind("map of ints", [GoFunc("panicFrames.func16")] () => {
        map<nint, @string> m = default;
        m[1] += "a"u8;
    });
    pkind("map of codes", [GoFunc("panicFrames.func17")] () => {
        map<pcode, bool> m = default;
        m[1] = true;
    });
    pkind("map of pointers", [GoFunc("panicFrames.func18")] () => {
        map<ж<nint>, nint> m = default;
        m[Ꮡn] = 1;
    });
    pkind("map of floats", [GoFunc("panicFrames.func19")] () => {
        map<float64, nint> m = default;
        m[1D] = 1;
    });
    pkind("map of any", [GoFunc("panicFrames.func20")] () => {
        map<any, nint> m = default;
        m[(nint)1] = 1;
    });
    pkind("generic map", [GoFunc("panicFrames.func21")] () => {
        pset<@string, nint>(default, (@string)"k", 1);
    });
    pkind("close", [GoFunc("panicFrames.func22")] () => {
        var c = new channel<nint>(0);
        close(c);
        close(c);
    });
    pkind("close of nil", [GoFunc("panicFrames.func23")] () => {
        channel<nint> c = default;
        close(c);
    });
    pkind("send", [GoFunc("panicFrames.func24")] () => {
        var c = new channel<nint>(0);
        close(c);
        c.ᐸꟷ(1);
    });
    pkind("make", [GoFunc("panicFrames.func25")] () => {
        fmt.Println(len(new slice<nint>(neg)));
    });
    pkind("make a capacity", [GoFunc("panicFrames.func26")] () => {
        fmt.Println(len(new slice<nint>(1, neg)));
    });
    pkind("make a channel", [GoFunc("panicFrames.func27")] () => {
        fmt.Println(len(new channel<nint>(neg)));
    });
    pkind("nil pointer", [GoFunc("panicFrames.func28")] () => {
        ж<pnode> p = default;
        fmt.Println(p.next.OrTypedNil());
    });
    pkind("division", [GoFunc("panicFrames.func29")] () => {
        fmt.Println(quo(Ꮡn.Value, (neg + 1)));
    });
    var eʗ2 = e;
    pkind("explicit", [GoFunc("panicFrames.func30")] () => {
        throw panic(eʗ2);
    });
    pkind("three calls down", [GoFunc("panicFrames.func31")] () => {
        (Ꮡ(new pnode(n: 9))).pwalk(3);
    });
    ptwice();
    pagain();
    pstill();
    pafter();
    pviaHelper();
    pmethod();
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicFrames.func32")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
        pagain();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
}

partial struct pfail {
}

internal static @string Error(this ref pfail _) { return "fail"; }

} // end main_package
