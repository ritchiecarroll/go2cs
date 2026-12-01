namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using context = context_package;
using fmt = fmt_package;
using Δio = io_package;
using iter = iter_package;
using Δnet = net_package;
using Δos = os_package;
using exec = go.os.exec_package;
using signal = go.os.signal_package;
using Δruntime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using go.os;
using go.sync;

partial class main_package {

internal static time.Duration wait => /* 1500 * time.Millisecond */ 1500000000;

partial struct payload {
    internal nint n, pad;
}

internal static partial void child(@string shape) {
    GoFrame ᒐ = default;
    try {
        switch (ᐧ) {
        case {} when shape == "ticker"u8: {
            var ticker = time.NewTicker(wait / 3);
            var tickerʗ1 = ticker;
            goǃ([GoFunc("child.func1")] () => {
                for (nint i = 1; ; i++) {
                    ᐸꟷ(tickerʗ1.C);
                    if (i == 3) {
                        fmt.Println("ticker: 3 ticks");
                        Δos.Exit(0);
                    }
                }
            });
            select();
            break;
        }
        case {} when shape == "afterfunc"u8: {
            var c = new channel<nint>(0);
            var cʗ1 = c;
            time.AfterFunc(wait, [GoFunc("child.func2")] () => {
                cʗ1.ᐸꟷ(1);
            });
            fmt.Println("afterfunc: received", ᐸꟷ(c));
            break;
        }
        case {} when shape == "sleep"u8: {
            ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
            Ꮡwg.Add(1);
            goǃ([GoFunc("child.func3")] () => {
                time.Sleep(wait);
                Ꮡwg.Done();
            });
            Ꮡwg.Wait();
            fmt.Println("sleep: done");
            break;
        }
        case {} when shape == "busy"u8: {
            var done = new channel<nint>(0);
            var doneʗ1 = done;
            goǃ([GoFunc("child.func4")] () => {
                spin(wait);
                doneʗ1.ᐸꟷ(1);
            });
            ᐸꟷ(done);
            fmt.Println("busy: done");
            break;
        }
        case {} when shape == "accept"u8: {
            var (l, err) = Δnet.Listen("tcp", "127.0.0.1:0");
            if (err != nil) {
                fmt.Println("accept:", err);
                return;
            }
            var done = new channel<bool>(0);
            var doneʗ2 = done;
            var lʗ1 = l;
            goǃ([GoFunc("child.func5")] () => {
                var (conn, errΔ1) = lʗ1.Accept();
                if (errΔ1 == nil) {
                    conn.Close();
                }
                doneʗ2.ᐸꟷ(errΔ1 == nil);
            });
            var dialer = exec.Command(Δos.Args[0]);
            dialer.Env = append(Δos.Environ(), (@string)"DEADLOCK_NEAR_CHILD=dial", "DEADLOCK_NEAR_ADDR=" + l.Addr().String());
            var errΔ2 = dialer.Start(); if (errΔ2 != nil) {
                fmt.Println("accept:", errΔ2);
                return;
            }
            var evalᴛ1 = ᐸꟷ(done);
            fmt.Println("accept: accepted", evalᴛ1);
            dialer.Wait();
            break;
        }
        case {} when shape == "dial"u8: {
            time.Sleep(wait);
            {
                var (conn, err) = Δnet.Dial("tcp", Δos.Getenv("DEADLOCK_NEAR_ADDR")); if (err == nil) {
                    conn.Close();
                }
            }
            break;
        }
        case {} when shape == "exec"u8: {
            var done = new channel<error>(0);
            var doneʗ3 = done;
            goǃ([GoFunc("child.func6")] () => {
                var pause = exec.Command(Δos.Args[0]);
                pause.Env = append(Δos.Environ(), (@string)"DEADLOCK_NEAR_CHILD=pause");
                var evalᴛ2 = pause.Run();
                doneʗ3.ᐸꟷ(evalᴛ2);
            });
            fmt.Println("exec: error", ᐸꟷ(done));
            break;
        }
        case {} when shape == "pause"u8: {
            time.Sleep(wait);
            break;
        }
        case {} when shape == "finalizer"u8: {
            var c = new channel<nint>(0);
            var cʗ2 = c;
            func([GoFunc("child.func7")] () => {
                var x = Ꮡ(new payload(n: 1));
                var cʗ3 = cʗ2;
                Δruntime.SetFinalizer(x.OrTypedNil(), [GoFunc("child.func7.1")] (ж<payload> _Δp0) => {
                    close(cʗ3);
                });
                _ = x.n;
            })();
            Δruntime.GC();
            ᐸꟷ(c);
            fmt.Println("finalizer: ran");
            break;
        }
        case {} when shape == "finalizer-slow"u8: {
            var c = new channel<nint>(0);
            ref var started = ref heap(new atomic.Bool(), out var Ꮡstarted);
            var cʗ4 = c;
            func([GoFunc("child.func8")] () => {
                var x = Ꮡ(new payload(n: 1));
                var cʗ5 = cʗ4;
                Δruntime.SetFinalizer(x.OrTypedNil(), [GoFunc("child.func8.1")] (ж<payload> _Δp0) => {
                    Ꮡstarted.Store(true);
                    spin(wait);
                    close(cʗ5);
                });
                _ = x.n;
            })();
            goǃ([GoFunc("child.func9")] () => {
                ref var deadline = ref heap<time.Time>(time.Now().Add((time.Duration)(10000000000L)), out var Ꮡdeadline);
                while (!Ꮡstarted.Load() && time.Now().Before(deadline)) {
                    sink = new slice<byte>((64 << 10));
                }
            });
            ᐸꟷ(c);
            fmt.Println("finalizer-slow: ran");
            break;
        }
        case {} when shape == "stdin"u8: {
            var c = new channel<@string>(0);
            var cʗ6 = c;
            goǃ([GoFunc("child.func10")] () => {
                var (line, _) = bufio.NewReader(new os_FileжReader(Δos.Stdin)).ReadString((byte)'\n');
                var evalᴛ3 = strings.TrimSpace(line);
                cʗ6.ᐸꟷ(evalᴛ3);
            });
            fmt.Println("stdin: read", ᐸꟷ(c));
            break;
        }
        case {} when shape == "iterpull"u8: {
            var (next, stop) = iter.Pull([GoFunc("child.func11")] (Func<nint, bool> yield) => {
                spin(wait);
                yield(1);
            });
            var stopʗ1 = stop;
            defer(stopʗ1, ref ᒐ);
            var (v, ok) = next();
            fmt.Println("iterpull:", v, ok);
            break;
        }
        case {} when shape == "notify"u8: {
            var c = new channel<Δos.Signal>(1);
            signal.Notify(c.AsSendOnly(), Δos.Interrupt);
            ᐸꟷ(c);
            break;
        }}

    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static slice<byte> sink;

internal static void spin(time.Duration d) {
    var start = time.Now();
    while (time.Since(start) < d) {
    }
}

internal static partial void main() {
    {
        @string shape = Δos.Getenv("DEADLOCK_NEAR_CHILD"); if (shape != ""u8) {
            child(shape);
            return;
        }
    }

    var shapes = slice<@string>(["ticker", "afterfunc", "sleep", "busy", "accept", "exec", "stdin", "iterpull", "finalizer", "finalizer-slow", "notify"]);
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
        var limit = (time.Duration)(20000000000L);
        if (shape == "notify"u8) {
            limit = (time.Duration)(4000000000L);
        }
        var (ctx, cancel) = context.WithTimeout(context.Background(), limit);
        var cancelʗ1 = cancel;
        defer(() => cancelʗ1(), ref ᒐ);

        var cmd = exec.CommandContext(ctx, Δos.Args[0]);
        cmd.Env = append(Δos.Environ(), "DEADLOCK_NEAR_CHILD="u8 + shape, (@string)"GO2CS_DEADLOCK_CENSUS=1",
            (@string)"GO2CS_DEADLOCK_GRACE_MS=300", (@string)"GO2CS_MN=0");
        ref var stdout = ref heap(new bytes.Buffer(), out var Ꮡstdout);
        ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
        cmd.Stdout = new bytes_BufferжWriter(Ꮡstdout);
        cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
        error err = default;
        if (shape == "stdin"u8) {
            var (@in, pipeErr) = cmd.StdinPipe();
            if (pipeErr != nil) {
                return fmt.Sprintln("== stdin:", pipeErr);
            }
            err = cmd.Start(); if (err == nil) {
                time.Sleep(wait);
                Δio.WriteString(@in, "hello\n");
                @in.Close();
                err = cmd.Wait();
            }
        } else {
            err = cmd.Run();
        }

        if (ctx.Err() != nil) {
            fmt.Fprintf(new strings_BuilderжWriter(Ꮡout), "== %s: did not finish in time\n"u8, shape);
            return @out.String();
        }

        nint code = 0;
        var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
            code = exit.Value.ProcessState.ExitCode();
        }
        fmt.Fprintf(new strings_BuilderжWriter(Ꮡout), "== %s: exit code %d\n"u8, shape, code);
        Ꮡout.WriteString(Ꮡstdout.String());

        var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr));
        while (scanner.Scan()) {
            @string line = scanner.Text();
            switch (ᐧ) {
            case {} when strings.HasPrefix(line, "fatal error: "): {
                fmt.Fprintln(new strings_BuilderжWriter(Ꮡout), line);
                break;
            }
            case {} when strings.HasPrefix(line, "go2cs deadlock census: unknown wakers ") && !strings.HasSuffix(line, " 0"): {
                fmt.Fprintln(new strings_BuilderжWriter(Ꮡout), line);
                break;
            }}

        }
        return @out.String();
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

} // end main_package
