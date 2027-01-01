namespace go;

using fmt = fmt_package;
using path = path_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.runtime;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static partial slice<@string> /*names*/ frames(nint skip) {
    slice<@string> names = default;

    var pcs = new slice<uintptr>(32);
    var walk = Δruntime.CallersFrames(pcs.slice(0, Δruntime.Callers(skip + 2, pcs)));

    for (;;) {
        var (frame, more) = walk.Next();

        if (strings.HasPrefix(frame.Function, "runtime.")) {
            names = append(names, fmt.Sprintf("%s %s:%d"u8, frame.Function, path.Base(strings.Replace(frame.File, "asm_arm64", "asm_amd64", 1)), lineOf(frame)));
        } else {
            names = append(names, frame.Function);
        }

        if (!more) {
            return names;
        }
    }
}

internal static nint lineOf(Δruntime.Frame frame) {
    if (frame.Function == "runtime.goexit"u8) {
        return 0;
    }

    return frame.Line;
}

internal static partial @string caller(params ꓸꓸꓸstring ownʗp) {
    var own = ownʗp.sslice();

    var pcs = new slice<uintptr>(25);
    var walk = Δruntime.CallersFrames(pcs.slice(0, Δruntime.Callers(1, pcs)));

next:
    for (var (frame, more) = walk.Next(); more; (frame, more) = walk.Next()) {
        foreach (var (_, name) in range(own)) {
            if (frame.Function == name) {
                goto continue_next;
            }
        }

        return frame.Function;
continue_next:;
    }
break_next:;

    return "none";
}

internal static partial @string log() { return caller("runtime.Callers", "main.caller", "main.log"); }

internal static partial @string helper() { return log(); }

partial struct logger {
}

internal static partial slice<@string> frames⁔(/*this*/ logger _) { return frames(0); }

internal static slice<@string> atInit = frames(0);

internal static partial void main() {
    fmt.Println(log(), helper());
    fmt.Println(frames(0));
    fmt.Println(new logger().frames());
    fmt.Println(atInit);

    var done = new channel<slice<@string>>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        doneʗ1.ᐸꟷ(append(frames(0), log()));
    });
    fmt.Println(ᐸꟷ(done));

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2.1")] () => {
            recover();
            var names = frames(0);
            var evalᴛ1 = len(names);
            var evalᴛ2 = names.slice(evalᴛ1 - 3);
            var evalᴛ3 = log();
            fmt.Println(names[0], evalᴛ2, evalᴛ3);
        }, ref ᒐ);

        throw panic("x");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    foreach (var skip in range(5)) {
        var (pc, _, _, ok) = Δruntime.Caller(skip);
        @string name = "none";

        if (ok) {
            name = Δruntime.FuncForPC(pc).Name();
        }

        fmt.Println(skip, ok, name);
    }

    var pcs = new slice<uintptr>(32);
    fmt.Println(Δruntime.Callers(0, pcs), Δruntime.Callers(1, pcs[..2]), Δruntime.Callers(3, pcs), Δruntime.Callers(9, pcs));

    var stack = strings.Split(strings.TrimSpace((@string)debug.Stack()), "\n");
    var evalᴛ4 = len(stack);
    var evalᴛ5 = debug.Stack();
    var evalᴛ6 = strings.Contains((@string)evalᴛ5, "runtime.main");
    fmt.Println(stack[evalᴛ4 - 2], evalᴛ6);
}

} // end main_package
