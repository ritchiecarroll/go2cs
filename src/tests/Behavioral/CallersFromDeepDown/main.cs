namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using path = path_package;
using runtime = runtime_package;
using sort = sort_package;
using strings = strings_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial void show(@string where, nint skip, nint room) {
    var pcs = new slice<uintptr>(room);
    nint n = runtime.Callers(skip, pcs);

    ref var lines = ref heap<slice<@string>>(out var Ꮡlines);
    @string last = "";
    nint times = 0;

    [GoFunc("show.func1")] void flush() {
        if (times > 1) {
            last = fmt.Sprintf("%s x%d"u8, last, times);
        }
        if (times > 0) {
            Ꮡlines.ValueSlot = append(Ꮡlines.ValueSlot, last);
        }
    }

    if (n > 0) {
        for (var frames = runtime.CallersFrames(pcs.slice(0, n)); ; ) {
            var (frame, more) = frames.Next();
            @string line = fmt.Sprintf("%s:%d"u8, frame.Function, frame.Line);

            if (strings.HasPrefix(frame.Function, "runtime.")) {
                line = frame.Function;
            } else if (path.Base(frame.File) != "main.go"u8) {
                line = frame.Function + " in "u8 + path.Base(frame.File);
            }

            if (line == last) {
                times++;
            } else {
                flush();
                (last, times) = (line, 1);
            }

            if (!more) {
                break;
            }
        }
        flush();
    }

    fmt.Printf("%s, skip %d, room %d: %d frames: %s\n"u8, where, skip, room, n, strings.Join(lines, " < "));
}

internal static partial void look(@string where) {
    foreach (var (_, skip) in range(slice<nint>([0, 1, 2, 5, 13, 60, 900, 2400, 5000]))) {
        foreach (var (_, room) in range(slice<nint>([1, 2, 7, 50, 4000]))) {
            show(where, skip, room);
        }
    }

    var (_, @file, line, ok) = runtime.Caller(1);
    fmt.Println(where, "caller:", path.Base(@file), line, ok);
    (_, _, _, ok) = runtime.Caller(100000);
    fmt.Println(where, "caller beyond the stack:", ok);
}

internal static partial nint down(nint n, Action bottom) {
    if (n == 0) {
        bottom();
        return 0;
    }
    return down(n - 1, bottom) + 1;
}

internal static void sorting(Action once) {
    var data = slice<nint>([2, 1]);
    var done = false;
    var dataʗ1 = data;
    sort.Slice(data, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("sorting.func1")] (nint i, nint j) => {
        if (!done) {
            done = true;
            once();
        }
        return dataʗ1[i] < dataʗ1[j];
    });
}

internal static void fail(nint n) { GoFrame ᒐ = default; try {
    defer([GoFunc("fail.func1")] () => {
    }, ref ᒐ);
    if (n == 0) {
        throw panic("bottom");
    }
    fail(n - 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void handled(nint n, Action handler) { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("handled.func1")] () => {
        handler();
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    fail(n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct walker {
    internal nint depth;
}

internal static partial void Walk(this ref walker w) {
    down(w.depth, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*walker).Walk.func1")] () => {
        look("a method through an interface");
    });
}

internal partial interface main_w /*dyn*/ {
    void Walk();
}

internal static partial void main() {
    look("plain");
    foreach (var (_, skip) in range(slice<nint>([-1, -2, unchecked((nint)(-4611686018427387904L)), Δmath.MaxInt32, unchecked((nint)(9223372036854775806L)), Δmath.MaxInt64]))) {
        show("plain", skip, 3);
        show("plain", skip, 2000);
        var (pc, _, _, ok) = runtime.Caller(skip);
        fmt.Println("Caller", skip, runtime.FuncForPC(pc).Name(), ok);
    }
    down(2500, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        look("2500 deep");
    });
    sorting([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        look("a literal called by sort");
    });
    down(300, [GoFunc("main.func3")] () => {
        sorting([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3.1")] () => {
            look("a literal called by sort, 300 deep");
        });
    });

    foreach (var (_, depth) in range(slice<nint>([0, 4, 60, 1500]))) {
        handled(depth, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
            look(fmt.Sprintf("a panic from %d deep"u8, depth));
        });
        handled(depth, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
            down(40, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5.1")] () => {
                look(fmt.Sprintf("a panic from %d deep, 40 calls into its handler"u8, depth));
            });
        });
    }

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        down(20, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6.1")] () => {
            look("a goroutine");
        });
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();

    main_w w = new walkerжmain_w(Ꮡ(new walker(70)));
    w.Walk();
}

} // end main_package
