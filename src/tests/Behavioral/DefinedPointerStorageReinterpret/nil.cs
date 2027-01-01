namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using context = context_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using reflect = reflect_package;
using Δruntime = runtime_package;
using strings = strings_package;
using time = time_package;
using System.Runtime.CompilerServices;
using go.os;
using Δio = io_package;

partial class main_package {

partial struct holder {
    internal PT p;
}

internal static void nilArm() {
    PT z = default;
    ref var cells = ref heap(new array<PT>(2), out var Ꮡcells);
    ref var h = ref heap(new holder(), out var Ꮡh);
    var cellsʗ1 = cells;
    var hʗ1 = h;
    var zʗ1 = z;
    arm("nil zero", [GoFunc("nilArm.func1")] () => fmt.Sprint(zʗ1 == nil, cellsʗ1[1] == nil, hʗ1.p == nil, ((any)zʗ1) == nil, AreEqual(((any)zʗ1), ((any)((PT)nil)))));
    var zʗ2 = z;
    arm("nil print", [GoFunc("nilArm.func2")] () => fmt.Sprintf("%p %v %v"u8, zʗ2, zʗ2, (any)zʗ2));
    var zʗ3 = z;
    arm("nil reflect", [GoFunc("nilArm.func3")] () => {
        var v = reflect.ValueOf(zʗ3);
        return fmt.Sprint(v.Pointer(), v.IsNil(), v.Kind());
    });
    ref var x = ref heap<nint>(4, out var Ꮡx);
    arm("non-nil %p", [GoFunc("nilArm.func4")] () => fmt.Sprint(fmt.Sprintf("%p"u8, new PT(Ꮡx)) == fmt.Sprintf("%p"u8, Ꮡx)));
    ж<nint> q = default;
    var qʗ1 = q;
    var zʗ4 = z;
    arm("nil from a nil *int", [GoFunc("nilArm.func5")] () => fmt.Sprint(new PT(qʗ1) == nil, new PT(qʗ1) == zʗ4, AreEqual(((any)new PT(qʗ1)), ((any)zʗ4))));
    var qʗ2 = q;
    var zʗ5 = z;
    arm("nil switch", [GoFunc("nilArm.func6")] () => classify(zʗ5) + " "u8 + classify(new PT(qʗ2)) + " "u8 + classify(new PT(Ꮡx)));
    var zʗ6 = z;
    arm("nil write", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nilArm.func7")] () => {
        var zʗ7 = zʗ6;
        return recovered([GoFunc("nilArm.func7.1")] () => {
            zʗ7.Value = 1;
        });
    });
    var zʗ8 = z;
    arm("nil read", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nilArm.func8")] () => {
        var zʗ9 = zʗ8;
        return recovered([GoFunc("nilArm.func8.1")] () => {
            _ = zʗ9.Value;
        });
    });
    var zʗ10 = z;
    arm("nil generic write", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nilArm.func9")] () => {
        var zʗ11 = zʗ10;
        return recovered([GoFunc("nilArm.func9.1")] () => {
            setThrough<PT, nint>(zʗ11, 2);
        });
    });
    var zʗ12 = z;
    arm("nil after", [GoFunc("nilArm.func10")] () => fmt.Sprint(zʗ12 == nil, (new PT(Ꮡx)).Value));
}

internal static partial @string /*msg*/ recovered(Action f) { @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("recovered.func1")] () => {
        msg = fmt.Sprint(recover());
    }, ref ᒐ);
    f();
    msg = "no panic";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static @string classify(PT p) {
    switch (p) {
    case var ᴛ when ᴛ == default: {
        return "nil";
    }
    default: {
        return fmt.Sprint("live ", p.Value);
    }}

}

public partial struct big {
    internal nint v;
    internal array<nint> pad = new(8);
}

partial struct PB /*ж<big>*/;

internal static void finalizerChild(@string shape) {
    switch (ᐧ) {
    case {} when shape == "nil"u8: {
        fmt.Println("setting a finalizer on a nil PT");
        Δruntime.SetFinalizer((PT)nil, [GoFunc("finalizerChild.func1")] (PT _) => {
        });
        break;
    }
    case {} when shape == "twice"u8: {
        var c = @new<big>();
        fmt.Println("setting a finalizer through PB, then through *big");
        Δruntime.SetFinalizer(new PB(c), [GoFunc("finalizerChild.func2")] (PB _) => {
        });
        Δruntime.SetFinalizer(c.OrTypedNil(), [GoFunc("finalizerChild.func3")] (ж<big> _) => {
        });
        Δruntime.KeepAlive(c.OrTypedNil());
        break;
    }}

    fmt.Println("returned");
}

internal static partial void childArm(@string shape) { GoFrame ᒐ = default; try {
    var (ctx, cancel) = context.WithTimeout(context.Background(), (time.Duration)(60000000000L));
    defer(ᴛ0 => ᴛ0(), cancel, ref ᒐ);
    var cmd = exec.CommandContext(ctx, Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "DEFINED_PTR_CHILD="u8 + shape);
    ref var stdout = ref heap(new bytes.Buffer(), out var Ꮡstdout);
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    (cmd.Stdout, cmd.Stderr) = (new bytes_BufferжWriter(Ꮡstdout), new bytes_BufferжWriter(Ꮡstderr));
    var err = cmd.Run();
    if (ctx.Err() != nil) {
        fmt.Println("==", shape, "did not finish in time");
        return;
    }
    nint code = 0;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    }
    fmt.Println("==", shape, "exit code", code);
    fmt.Print(Ꮡstdout.String());
    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr));
    while (scanner.Scan()) {
        @string line = scanner.Text(); if (strings.HasPrefix(line, "fatal error: ")) {
            fmt.Println(line);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static channel<nint> collected = new channel<nint>(1);

internal static void collectArm() {
    func([GoFunc("collectArm.func1")] () => {
        var c = @new<big>();
        c.v = 42;
        Δruntime.SetFinalizer(new PB(c), [GoFunc("collectArm.func1.1")] (PB p) => {
            collected.ᐸꟷ(p.v);
        });
    })();
    foreach (var _ᴛ1 in range(100)) {
        Δruntime.GC();
        var collectedᴛ1 = collected;
        var selᴛ2 = time.After(20 * time.Millisecond);
        switch (select(ᐸꟷ(collectedᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
        case 0 when collectedᴛ1.ꟷᐳ(out var v): {
            fmt.Println("collected, finalizer ran with", v);
            return;
        }
        case 1 when selᴛ2.ꟷᐳ(out _): {
            break;
        }}
    }
    fmt.Println("collected, finalizer did not run");
}

} // end main_package
