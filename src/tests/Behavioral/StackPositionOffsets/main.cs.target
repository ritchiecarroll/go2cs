namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.os;
using go.runtime;

partial class main_package {

internal static ж<Δregexp.Regexp> position = Δregexp.MustCompile(@"^\t.+\.go:[0-9]+ \+0x[0-9a-f]+$");

internal static void report(@string name, @string stack) {
    fmt.Println(name);
    var lines = strings.Split(strings.TrimSpace(stack), "\n");

    foreach (var (i, line) in range(lines)) {
        var created = strings.HasPrefix(line, "created by ");
        @string function = strings.TrimPrefix(line, "created by ");

        if (!strings.HasPrefix(function, "main.") && !strings.HasPrefix(function, "panic(")) {
            continue;
        }

        if (created) {
            (function, _, _) = strings.Cut(function, " in goroutine");
        } else {
            function = function.slice(0, strings.LastIndex(function, "("));
        }

        fmt.Printf("  %s created=%t offset=%t\n"u8, function, created, i + 1 < len(lines) && position.MatchString(lines[i + 1]));
    }
}

internal static partial @string outer() { return inner() + ""u8; }

internal static partial @string inner() {
    var buf = new slice<byte>((1 << 16));
    return (@string)(buf.slice(0, Δruntime.Stack(buf, false)));
}

partial struct reader {
    internal @string text;
}

internal static partial void read(this ref reader r) { r.text = (@string)debug.Stack(); }

internal static partial void depth(nint n, ж<reader> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    if (n > 0) {
        depth(n - 1, Ꮡr);
        return;
    }
    r.read();
}

internal static partial void fails() { throw panic(errors.New("failed")); }

internal static partial @string /*stack*/ recovers() { @string stack = default; GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recovers.func1")] () => {
        stack = (@string)debug.Stack();
        recover();
    }, ref ᒐ);
    fails();
    stack = "";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return stack; }

internal static partial void starts(channel<@string> done) {
    var doneʗ1 = done;
    goǃ([GoFunc("starts.func1")] () => {
        doneʗ1.ᐸꟷ(outer());
    });
}

internal static partial void cleanup() { throw panic("second"); }

internal static partial void crashes() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("crashes.func1")] () => {
        cleanup();
    }, ref ᒐ);
    fails();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    if (len(Δos.Args) > 1) {
        crashes();
    }

    report("runtime.Stack", outer());

    ref var r = ref heap(new reader(), out var Ꮡr);
    depth(3, Ꮡr);
    report("debug.Stack", r.text);

    report("in a deferred call", recovers());

    var done = new channel<@string>(0);
    starts(done);
    report("in a goroutine", ᐸꟷ(done));

    var (@out, err) = exec.Command(Δos.Args[0], "crash").CombinedOutput();
    fmt.Println(err);
    report("in a crash", (@string)@out);
}

} // end main_package
