namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using context = context_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using Δruntime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;
using go.os;
using Δio = io_package;

partial class main_package {

[GoInit] internal static void init() {
    if (Δos.Getenv("DEADLOCK_ASLEEP_CHILD") == "init"u8) {
        ᐸꟷ(new channel<nint>(0));
    }
}

internal static partial void child(@string shape) {
    switch (ᐧ) {
    case {} when shape == "send"u8: {
        var c = new channel<nint>(0);
        c.ᐸꟷ(1);
        break;
    }
    case {} when shape == "receive"u8: {
        ᐸꟷ(new channel<nint>(0));
        break;
    }
    case {} when shape == "select"u8: {
        var (a, b) = (new channel<nint>(0), new channel<nint>(0));
        var aᴛ1 = a;
        var bᴛ1 = b.ᐸꟷ(1, ꓸꓸꓸ);
        switch (select(ᐸꟷ(aᴛ1, ꓸꓸꓸ), bᴛ1)) {
        case 0 when aᴛ1.ꟷᐳ(out _): {
            break;
        }
        case 1: {
            break;
        }}
        break;
    }
    case {} when shape == "goroutines"u8: {
        var (a, b) = (new channel<nint>(0), new channel<nint>(0));
        var aʗ1 = a;
        goǃ([GoFunc("child.func1")] () => {
            ᐸꟷ(aʗ1);
        });
        ᐸꟷ(b);
        break;
    }
    case {} when shape == "waitgroup"u8: {
        ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
        Ꮡwg.Add(1);
        Ꮡwg.Wait();
        break;
    }
    case {} when shape == "cond"u8: {
        ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
        var cond = Δsync.NewCond(new Δsync.MutexжLocker(Ꮡmu));
        Ꮡmu.Lock();
        cond.Wait();
        break;
    }
    case {} when shape == "rlock"u8: {
        ref var rw = ref heap(new Δsync.RWMutex(), out var Ꮡrw);
        Ꮡrw.Lock();
        Ꮡrw.RLock();
        break;
    }
    case {} when shape == "lock"u8: {
        ref var rw = ref heap(new Δsync.RWMutex(), out var Ꮡrw);
        Ꮡrw.RLock();
        Ꮡrw.Lock();
        break;
    }
    case {} when shape == "selectnone"u8: {
        select();
        break;
    }
    case {} when shape == "goexit"u8: {
        goǃ([GoFunc("child.func2")] () => {
            ᐸꟷ(new channel<nint>(0));
        });
        Δruntime.Goexit();
        break;
    }
    case {} when shape == "mutex"u8: {
        ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
        var done = new channel<nint>(0);
        Ꮡmu.Lock();
        var doneʗ1 = done;
        goǃ([GoFunc("child.func3")] () => {
            Ꮡmu.Lock();
            doneʗ1.ᐸꟷ(1);
        });
        time.Sleep(50 * time.Millisecond);
        Ꮡmu.Unlock();
        ᐸꟷ(done);
        fmt.Println("mutex: finished");
        break;
    }}

}

internal static ж<Δregexp.Regexp> goroutineID = Δregexp.MustCompile(@"goroutine (\d+)");

internal static partial void main() {
    {
        @string shape = Δos.Getenv("DEADLOCK_ASLEEP_CHILD"); if (shape != ""u8) {
            child(shape);
            return;
        }
    }

    var shapes = slice<@string>(["send", "receive", "select", "goroutines", "waitgroup", "cond", "rlock", "lock", "init", "selectnone", "goexit", "mutex"]);
    var reports = new slice<@string>(len(shapes));
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var (i, shape) in range(shapes)) {
        Ꮡwg.Add(1);
        var reportsʗ1 = reports;
        goǃ([GoFunc("main.func1")] () => {
            GoFrame ᒐ = default;
            try {
                defer(Ꮡwg.Done, ref ᒐ);
                var evalᴛ1 = report(shape);
                reportsʗ1[i] = evalᴛ1;
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        });
    }
    Ꮡwg.Wait();
    foreach (var (_, r) in range(reports)) {
        fmt.Print(r);
    }
}

internal static @string report(@string shape) {
    GoFrame ᒐ = default;
    try {
        ref var @out = ref heap(new strings.Builder(), out var Ꮡout);
        var (ctx, cancel) = context.WithTimeout(context.Background(), (time.Duration)(20000000000L));
        var cancelʗ1 = cancel;
        defer(() => cancelʗ1(), ref ᒐ);

        var cmd = exec.CommandContext(ctx, Δos.Args[0]);
        cmd.Env = append(Δos.Environ(), "DEADLOCK_ASLEEP_CHILD="u8 + shape, (@string)"GO2CS_MN=0");
        ref var stdout = ref heap(new bytes.Buffer(), out var Ꮡstdout);
        ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
        cmd.Stdout = new bytes_BufferжWriter(Ꮡstdout);
        cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
        var err = cmd.Run();

        if (ctx.Err() != nil) {
            fmt.Fprintf(new strings_BuilderжWriter(Ꮡout), "== %s: did not finish or report in time\n"u8, shape);
            return @out.String();
        }

        nint code = 0;
        var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
            code = exit.Value.ProcessState.ExitCode();
        }
        fmt.Fprintf(new strings_BuilderжWriter(Ꮡout), "== %s: exit code %d\n"u8, shape, code);
        Ꮡout.WriteString(Ꮡstdout.String());

        var ids = new map<@string, nint>{};
        var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr));
        while (scanner.Scan()) {
            @string line = scanner.Text();
            if (!strings.HasPrefix(line, "fatal error: ") && !strings.HasPrefix(line, "goroutine ")) {
                continue;
            }
            line = strings.Replace(line, ", locked to thread", "", 1);
            var idsʗ1 = ids;
            line = goroutineID.ReplaceAllStringFunc(line, [GoFunc("report.func1")] (@string m) => {
                @string id = goroutineID.FindStringSubmatch(m)[1];
                var (_, seen) = idsʗ1[id, ꟷ]; if (!seen) {
                    idsʗ1[id] = len(idsʗ1) + 1;
                }
                return fmt.Sprintf("goroutine #%d"u8, idsʗ1[id]);
            });
            fmt.Fprintln(new strings_BuilderжWriter(Ꮡout), line);
        }
        return @out.String();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

} // end main_package
