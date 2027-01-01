namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using filepath = path.filepath_package;
using Δregexp = regexp_package;
using sort = sort_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;
using go.os;
using path;
using Δio = io_package;

partial class main_package {

internal static partial nint inner(slice<nint> xs, nint i) { return xs[i]; }

internal static partial nint middle(slice<nint> xs, nint i) { return inner(xs, i) + 1; }

internal static partial nint outer() { return middle(new slice<nint>(1), 3) + 1; }

internal static partial void again() { GoFrame ᒐ = default; try {
    defer([GoFunc("again.func1")] () => {
        var r = recover();
        throw panic(fmt.Sprint("second after ", r));
    }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void inDefer() { GoFrame ᒐ = default; try {
    defer([GoFunc("inDefer.func1")] () => {
        throw panic("in the defer");
    }, ref ᒐ);
    throw panic("before the defer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void wrapped() {
    throw panic(fmt.Errorf("outer: %w"u8, errors.New("inner")));
}

internal static partial void callback() {
    var xs = slice<nint>([3, 1, 2]);
    var xsʗ1 = xs;
    sort.Slice(xs, [GoFunc("callback.func1")] (nint i, nint j) => xsʗ1[i + 10] < xsʗ1[j]);
}

internal static partial void worker(channel<nint> ch) {
    var xs = slice<nint>([1, 2, 3]);
    nint v = ᐸꟷ(ch);
    fmt.Println(xs[v]);
}

internal static partial void spawn() {
    var ch = new channel<nint>(1);
    ch.ᐸꟷ(5);
    goǃ(worker, ch);
    time.Sleep(time.Minute);
}

internal static partial nint down(nint n) {
    if (n == 0) {
        map<@string, nint> m = default;
        m["a"] = 1;
        return 0;
    }
    return down(n - 1) + 1;
}

internal static partial void index() { fmt.Println(outer()); }

internal static partial void deep() { fmt.Println(down(120)); }


partial struct shapesᴛ1 /*dyn*/ {
    internal @string name;
    internal Action run;
}
[GoLazy] partial class lazyᴛshapes { internal static slice<shapesᴛ1> shapes = [
    new("index", index),
    new("again", again),
    new("in a defer", inDefer),
    new("wrapped", wrapped),
    new("callback", callback),
    new("goroutine", spawn),
    new("deep", deep)
]; }

internal static partial void main() {
    {
        @string shape = Δos.Getenv("CRASH_FRAMES_CHILD"); if (shape != ""u8) {
            foreach (var (_, s) in range(shapes)) {
                if (s.name == shape) {
                    s.run();
                }
            }
            return;
        }
    }

    var results = new slice<slice<result>>(len(shapes));
    var limit = new channel<EmptyStruct>(4);
    ref var children = ref heap(new Δsync.WaitGroup(), out var Ꮡchildren);
    foreach (var (i, vᴛ1) in range(shapes)) {
        ref var s = ref heap(new shapesᴛ1(), out var Ꮡs);
        s = vᴛ1;

        results[i] = new slice<result>(len(tracebacks));
        foreach (var (j, traceback) in range(tracebacks)) {
            Ꮡchildren.Add(1);
            var limitʗ1 = limit;
            goǃ([GoFunc("main.func1")] (ж<result> r, @string shape, @string tracebackΔ1) => { GoFrame ᒐ = default; try {
                defer(Ꮡchildren.Done, ref ᒐ);
                limitʗ1.ᐸꟷ(new EmptyStruct());
                var limitʗ2 = limitʗ1;
                defer([GoFunc("main.func1.1")] () => {
                    ᐸꟷ(limitʗ2);
                }, ref ᒐ);
                (r.code, r.panics, r.frames) = crash(shape, tracebackΔ1);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, Ꮡ(results[i], j), s.name, traceback);
        }
    }
    Ꮡchildren.Wait();

    foreach (var (i, s) in range(shapes)) {
        fmt.Println("==", s.name);
        var single = results[i][0];
        var (panics, frames) = (single.panics, single.frames);
        fmt.Println("single: exit code", single.code);
        foreach (var (_, line) in range(panics)) {
            fmt.Println(" ", line);
        }
        for (nint iΔ1 = 0; iΔ1 < len(frames); iΔ1++) {
            nint times = 1;
            for (; iΔ1 + 1 < len(frames) && frames[iΔ1 + 1] == frames[iΔ1]; iΔ1++) {
                times++;
            }
            if (times > 1) {
                fmt.Println("   ", frames[iΔ1], "x", times);
            } else {
                fmt.Println("   ", frames[iΔ1]);
            }
        }

        var named = new map<@string, bool>();
        foreach (var (_, frame) in range(frames)) {
            named[frame] = true;
        }

        foreach (var (j, traceback) in range(tracebacks[1..])) {
            var other = results[i][j + 1];
            nint extra = 0;
            foreach (var (_, frame) in range(other.frames)) {
                if (!named[frame]) {
                    extra++;
                }
            }
            fmt.Printf("%s: exit code %d, the panic lines are the same: %v, frames single did not name: %d\n"u8,
                traceback, other.code, strings.Join(other.panics, "\n") == strings.Join(panics, "\n"), extra);
        }
    }
}

partial struct result {
    internal nint code;
    internal slice<@string> panics;
    internal slice<@string> frames;
}

internal static slice<@string> tracebacks = ["single", "none", "all"];

internal static ж<Δregexp.Regexp> header = Δregexp.MustCompile(@"^goroutine \d+ \[");
internal static ж<Δregexp.Regexp> offset = Δregexp.MustCompile(@" \+0x[0-9a-f]+$");
internal static ж<Δregexp.Regexp> inGo = Δregexp.MustCompile(@" in goroutine \d+$");

internal static (nint code, slice<@string> panics, slice<@string> frames) crash(@string shape, @string traceback) {
    nint code = default;
    slice<@string> panics = default;
    slice<@string> frames = default;

    var cmd = exec.Command(Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "CRASH_FRAMES_CHILD="u8 + shape, "GOTRACEBACK=" + traceback);
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
    var err = cmd.Run();

    code = -1;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    }

    slice<@string> lines = default;
    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr));
    scanner.Buffer(new slice<byte>((1 << 20)), 1 << 20);
    while (scanner.Scan()) {
        lines = append(lines, scanner.Text());
    }

    nint i = 0;
    for (; i < len(lines) && lines[i] != ""; i++) {
        if (!strings.HasPrefix(lines[i], "[signal ")) {
            panics = append(panics, lines[i]);
        }
    }
    for (; i < len(lines) && !header.MatchString(lines[i]); i++) {
    }
    for (i++; i < len(lines) && lines[i] != ""; i++) {
        @string frame = lines[i];
        nint open = strings.IndexByte(frame, (byte)'('); if (open >= 0 && strings.HasSuffix(frame, ")")) {
            frame = frame.slice(0, open);
        }
        frame = inGo.ReplaceAllString(frame, " in goroutine N");
        if (i + 1 < len(lines) && strings.HasPrefix(lines[i + 1], "\t")) {
            i++;
            var evalᴛ1 = strings.TrimSpace(lines[i]);
            @string position = filepath.Base(offset.ReplaceAllString(evalᴛ1, ""));
            if (strings.HasPrefix(position, "main.go:")) {
                frame += " "u8 + position;
            }
        }
        frames = append(frames, frame);
    }
    return (code, panics, frames);
}

} // end main_package
