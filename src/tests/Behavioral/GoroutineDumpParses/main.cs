namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using fmt = fmt_package;
using Δio = io_package;
using runtime = runtime_package;
using strconv = strconv_package;
using strings = strings_package;
using time = time_package;

partial class main_package {

partial struct worker {
    internal channel<EmptyStruct> stop;
}

internal static void loop(this ref worker w) { ᐸꟷ(w.stop); }
internal static void byValue(this worker w) { ᐸꟷ(w.stop); }
internal static void plain(channel<EmptyStruct> c) { ᐸꟷ(c); }

internal static void count(this ref worker w, nint n) { ᐸꟷ(w.stop); }
internal static void two(channel<EmptyStruct> c, nint n) { ᐸꟷ(c); }
internal static void generic<T>(channel<EmptyStruct> c, T v) { ᐸꟷ(c); }

partial interface valuer {
    void byValue();
}
partial struct embeds {
    /*embed*/ internal ж<worker> worker;
}

partial struct block {
    internal @string state;
    internal slice<@string> funcs;
    internal @string by;
}

internal static (slice<block> blocks, error err) parse(@string dump) {
    slice<block> blocks = default;

    var lines = strings.Split(dump, "\n");
    for (nint i = 0; i < len(lines); i++) {
        if (!strings.HasPrefix(lines[i], "goroutine ")) {
            continue;
        }
        var parts = strings.SplitN(strings.TrimSuffix(lines[i], ":"), " ", 3);
        if (len(parts) != 3) {
            return (default, fmt.Errorf("header %q"u8, lines[i]));
        }
        var b = new block(state: strings.Trim(parts[2], "[]"));
        for (i++; i < len(lines); i++) {
            @string line = lines[i];
            if (strings.HasPrefix(line, "goroutine ")) {
                i--;
                break;
            }
            if (line == ""u8) {
                continue;
            }
            var (after, creator) = strings.CutPrefix(line, "created by ");
            if (creator) {
                (b.by, _, _) = strings.Cut(after, " in goroutine");
            } else {
                nint at = strings.LastIndexByte(line, (byte)'('); if (at >= 0) {
                    b.funcs = append(b.funcs, line.slice(0, at));
                } else {
                    return (default, fmt.Errorf("no function found: %q"u8, line));
                }
            }
            if (i + 1 < len(lines) && strings.HasPrefix(lines[i + 1], "\t")) {
                i++;
            }
            if (creator) {
                break;
            }
        }
        blocks = append(blocks, b);
    }
    return (blocks, default);
}

internal static (nint goroutines, error err) read(@string dump) {
    nint goroutines = default;

    var r = bufio.NewReader(new strings_ReaderжReader(strings.NewReader(dump)));
    for (;;) {
        var (line, errΔ1) = r.ReadString((byte)'\n');
        if (AreEqual(errΔ1, Δio.EOF)) {
            return (goroutines, default);
        }
        line = strings.TrimSuffix(line, "\n"); if (line == ""u8) {
            continue;
        }
        if (strings.HasPrefix(line, "goroutine")) {
            goroutines++;
            continue;
        }
        (var position, errΔ1) = r.ReadString((byte)'\n');
        if (AreEqual(errΔ1, Δio.EOF)) {
            return (goroutines, fmt.Errorf("no file name and line number: %q"u8, line));
        }
        nint at = strings.LastIndexByte(position, (byte)':');
        if (at < 0) {
            return (goroutines, fmt.Errorf("position %q"u8, position));
        }
        var (number, _, _) = strings.Cut(strings.TrimSpace(position.slice(at + 1)), " ");
        var (_, errΔ2) = strconv.Atoi(number); if (errΔ2 != nil) {
            return (goroutines, errΔ2);
        }
    }
}

internal static partial @string dump() {
    var buf = new slice<byte>((1 << 20));
    return (@string)(buf.slice(0, runtime.Stack(buf, true)));
}

internal static void report(@string name, slice<block> blocks) {
    foreach (var (_, b) in range(blocks)) {
        foreach (var (_, f) in range(b.funcs)) {
            if (f == name) {
                fmt.Printf("%s [%s] created by %s\n"u8, f, b.state, b.by);
            }
        }
    }
}

internal static partial void main() {
    var w = Ꮡ(new worker(new channel<EmptyStruct>(0)));
    var wʗ1 = w;
    goǃ(wʗ1.loop);
    var wʗ2 = w;
    goǃ(ᴛ0 => ᴛ0.byValue(), (~wʗ2));
    goǃ(plain, w.stop);
    var wʗ3 = w;
    goǃ([GoFunc("main.func1")] () => {
        ᐸꟷ(wʗ3.stop);
    });
    var wʗ4 = w;
    [GoFunc("main.func2")] void f() {
        ᐸꟷ(wʗ4.stop);
    }
    var fʗ1 = f;
    goǃ(fʗ1);

    valuer v = new workerжvaluer(w);
    goǃ(v.byValue);
    var wʗ5 = w;
    goǃ(wʗ5.count, (nint)1);
    goǃ(ᴛ1 => two(ᴛ1, 2), w.stop);
    goǃ(ᴛ1 => generic(ᴛ1, (@string)"x"), w.stop);
    var wʗ6 = w;
    goǃ(new embeds(wʗ6).worker.count, (nint)3);
    var wʗ7 = w;
    goǃ([GoFunc("main.func3")] (nint n) => {
        ᐸꟷ(wʗ7.stop);
    }, (nint)4);
    goǃ(ᴛ1 => ((Action<worker>)(main_package.byValue))(ᴛ1), w.Value);
    foreach (var _ᴛ1 in range(200)) {
        if (strings.Count(dump(), "[chan receive]:") == 12) {
            break;
        }
        time.Sleep(5 * time.Millisecond);
    }

    var (blocks, err) = parse(dump());
    fmt.Println(len(blocks), err);
    var (ᴛ1, ᴛ2) = read(dump());
    fmt.Println(ᴛ1, ᴛ2);
    foreach (var (_, name) in range(slice<@string>(["main.(*worker).loop", "main.worker.byValue", "main.plain", "main.(*worker).count", "main.two",
        "main.generic[...]", "main.main.func1", "main.main.func2", "main.main.func3"]))) {
        report(name, blocks);
    }

    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("main.func4")] () => {
        @string d = dump();
        var (others, errΔ1) = parse(d);
        fmt.Println(len(others), errΔ1, strings.Count(d, "goroutine 1 ["), others[0].funcs[len(others[0].funcs) - 1]);
        foreach (var (_, vᴛ1) in range(others)) {
            ref var b = ref heap(new block(), out var Ꮡb);
            b = vᴛ1;

            if (b.by == ""u8) {
                fmt.Println("main:", b.state != ""u8, len(b.funcs) > 0, bytes.HasPrefix(slice<byte>(b.funcs[0]), slice<byte>("main.main"u8)));
            }
        }
        doneʗ1.ᐸꟷ(true);
    });
    ᐸꟷ(done);
    close(w.stop);
}

} // end main_package
