namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct cell {
    internal nint n;
}

internal static nint get(this cell c) { return c.n; }

internal static nint inc(this ref cell c) {
    c.n++;
    return c.n;
}

internal static partial slice<nint> /*out*/ calls(slice<Func<nint>> fs) {
    slice<nint> @out = default;

    foreach (var (_, f) in range(fs)) {
        @out = append(@out, f());
    }
    return @out;
}

internal static slice<nint> simple() {
    slice<Func<nint>> fs = default;
    nint i = 0;
again:
    {
        nint x = i;
        fs = append(fs, [GoFunc("simple.func1")] () => x);
        i++;
        if (i < 3) {
            goto again;
        }
        return calls(fs);
    }
}

internal static slice<nint> onLabel() {
    slice<Func<nint>> fs = default;
    nint i = 0;
again:
    fs = append(fs, [GoFunc("onLabel.func1")] () => i);
next:
    {
        nint x = i * 10;
        fs = append(fs, [GoFunc("onLabel.func2")] () => {
            x++;
            return x;
        });
        i++;
        if (i == 1) {
            goto next;
        }
        if (i < 3) {
            goto again;
        }
        x += 100;
        return append(calls(fs), x);
    }
}

internal static slice<nint> /*out*/ labelled() {
    slice<Func<nint>> fs = default;
    nint i = 0;
L:
    {
        nint x = i;
        ref var y = ref heap<nint>(out var Ꮡy);
        y = i + 1;
        ref var z = ref heap(new array<nint>(2), out var Ꮡz);

        z = array<nint>([x, y]);
        var p = Ꮡy;
        var pʗ1 = p;
        fs = append(fs, [GoFunc("labelled.func1")] () => {
            pʗ1.Value += 10;
            Ꮡz.Value[0]++;
            return x * 100 + Ꮡy.Value * 10 + Ꮡz.Value[0];
        });
        i++; if (i < 3) {
            goto L;
        }
        var pʗ2 = p;
        fs = append(fs, [GoFunc("labelled.func2")] () => x + pʗ2.Value);
        return calls(appendꓸꓸꓸ(fs, fs));
    }
}

internal static slice<nint> nestedLabels() {
    slice<Func<nint>> fs = default;
    nint i = 0;
    nint j = 0;
A:
    {
        nint x = i;
        fs = append(fs, [GoFunc("nestedLabels.func1")] () => x);
B:
        {
            nint y = j;
            fs = append(fs, [GoFunc("nestedLabels.func2")] () => {
                x++;
                return x * 10 + y;
            });
            j++;
            if (j % 3 != 0) {
                goto B;
            }
            i++;
            if (i < 3) {
                goto A;
            }
            return calls(fs);
        }
    }
}

internal static slice<nint> outerShared() {
    slice<Func<nint>> fs = default;
    ref var p = ref heap<ж<cell>>(out var Ꮡp);
    nint outer = 0;
    ref var i = ref heap<nint>(out var Ꮡi);
    i = 0;
again:
    outer = i * 7;
    p = Ꮡ(new cell(i));
    {
        nint x = i;
        fs = append(fs, [GoFunc("outerShared.func1")] () => outer * 100 + Ꮡp.ValueSlot.n * 10 + x);
        i++;
        if (i < 3) {
            goto again;
        }
        return calls(fs);
    }
}

internal static slice<nint> outerOnly() {
    slice<Func<nint>> fs = default;
    ref var p = ref heap<ж<cell>>(out var Ꮡp);
    ref var i = ref heap<nint>(0, out var Ꮡi);
again:
    p = Ꮡ(new cell(i));
    fs = append(fs, [GoFunc("outerOnly.func1")] () => Ꮡp.ValueSlot.n);
    i++;
    if (i < 3) {
        goto again;
    }
    return calls(fs);
}

internal static slice<nint> forwardIn() {
    slice<Func<nint>> fs = default;
    nint i = 0;
    if (i == 0) {
        goto M;
    }
L:
    i++;
M:
    i += 2;
    {
        nint x = i;
        fs = append(fs, [GoFunc("forwardIn.func1")] () => x);
        if (i < 9) {
            goto L;
        }
        if (i > 100) {
            goto end;
        }
        i = 50;
end:
        return append(calls(fs), i, x);
    }
}

internal static slice<nint> /*out*/ inner(nint n) {
    slice<nint> @out = default;

    slice<Func<nint>> fs = default;
    foreach (var k in range(n)) {
        nint i = 0;
again:
        {
            nint x = k * 10 + i;
            fs = append(fs, [GoFunc("inner.func1")] () => x);
            i++; if (i < 2) {
                goto again;
            }
            if (k == 1) {
                continue;
            }
            @out = append(@out, x);
        }
    }
    switch (n) {
    case 2: {
        nint iΔ1 = 0;
retry:
        {
            nint x = iΔ1;
            fs = append(fs, [GoFunc("inner.func2")] () => x);
            iΔ1++; if (iΔ1 < 2) {
                goto retry;
            }
            if (iΔ1 == 9) {
                break;
            }
            @out = append(@out, (nint)(-1));
        }
        break;
    }}

    switch (builtin.trySelect()) {
    default: {
        nint i = 0;
sel:
        {
            nint x = i;
            fs = append(fs, [GoFunc("inner.func3")] () => x);
            i++; if (i < 2) {
                goto sel;
            }
        }
        break;
    }}
    return appendꓸꓸꓸ(@out, calls(fs));
}

internal static slice<nint> methodValue() {
    slice<Func<nint>> fs = default;
    nint i = 0;
again:
    ref var c = ref heap<cell>(new cell(i), out var Ꮡc);
    {
        var cʗ1 = c;
        fs = append(fs, [GoWrapper("cell.get-fm")] () => cʗ1.get(), Ꮡc.inc);
    }
    c.n += 5;
    i++;
    if (i < 3) {
        goto again;
    }
    return calls(appendꓸꓸꓸ(fs, fs));
}

partial interface runner {
    nint get();
}

internal static slice<nint> outerMethods() {
    slice<Func<nint>> fs = default;
    cell c = default;
    runner r = default;
    var pc = Ꮡ(new cell());
    nint i = 0;
again:
    c.n = i;
    r = new cell(i * 2);
    {
        var cʗ1 = c;
        var recvʗ1 = ~pc;
        fs = append(fs, [GoWrapper("cell.get-fm")] () => cʗ1.get(), r.get, [GoWrapper("cell.get-fm")] () => recvʗ1.get());
    }
    {
        
        var cʗ2 = c;
        var g = [GoWrapper("cell.get-fm")] () => cʗ2.get();
        pc.n++;
        if (i == 1) {
            goto skip;
        }
        var cʗ3 = c;
        fs = append(fs, [GoWrapper("cell.get-fm")] () => cʗ3.get());
        var recvʗ2 = ~pc;
        fs = append(fs, [GoWrapper("cell.get-fm")] () => recvʗ2.get());
skip:
        i++;
        if (i < 3) {
            goto again;
        }
        return calls(append(fs, g));
    }
}

internal static slice<nint> labelledMethod() {
    slice<Func<nint>> fs = default;
    var c = new cell();
    nint i = 0;
again:
    {
        var cʗ1 = c;
        fs = append(fs, [GoWrapper("cell.get-fm")] () => cʗ1.get());
    }
    {
        {
            
            var cʗ2 = c;
            var h = [GoWrapper("cell.get-fm")] () => cʗ2.get(); if (i % 2 == 0) {
                fs = append(fs, h);
            }
        }
    }
    c.n += 3;
    i++; if (i < 3) {
        goto again;
    }
    return calls(fs);
}

internal static void show(this cell c) { fmt.Print("show ", c.n, "; "); }
internal static void pshow(this ref cell c) { fmt.Print("pshow ", c.n, "; "); }

internal static partial void outerDefers() { GoFrame ᒐ = default; try {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var c = ref heap(new cell(), out var Ꮡc);
    var p = Ꮡc;
    nint i = 0;
again:
    c.n = i;
    var cʗ1 = c;
    defer(ᴛ0 => ᴛ0.show(), cʗ1, ref ᒐ);
    p = Ꮡ(new cell(i + 10));
    var pʗ1 = p;
    defer(pʗ1.pshow, ref ᒐ);
    var pʗ2 = p;
    defer(ᴛ0 => ᴛ0.show(), (~pʗ2), ref ᒐ);
    {
        var cʗ3 = c;
        var recvʗ1 = c;
        
        var cʗ2 = c;
        var f = [GoWrapper("cell.get-fm")] () => recvʗ1.get();
        var fʗ1 = f;
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("outerDefers.func1")] (nint n) => {
            fmt.Print("lit ", n, fʗ1(), Ꮡc.Value.n, "; ");
        }, i, ref ᒐ);
        Ꮡwg.Add(1);
        goǃ(Ꮡwg.Done);
        i++; if (i < 3) {
            goto again;
        }
        Ꮡwg.Wait();
        c.n = 50;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<nint> inLoop() {
    slice<Func<nint>> fs = default;
    for (nint i = 0; i < 2; i++) {
        nint k = 0;
        nint last = default;
again:
        last = i * 10 + k;
        {
            nint iΔ1 = i;
            fs = append(fs, [GoFunc("inLoop.func1")] () => last * 100 + iΔ1);
            k++; if (k < 2) {
                goto again;
            }
        }
    }
    for (nint iᴛ1 = 0; iᴛ1 < 6; iᴛ1++) {
        var i = iᴛ1;
redo:
        i++;
        fs = append(fs, [GoFunc("inLoop.func2")] () => i);
        if (i % 3 != 0) {
            goto redo;
        }
        iᴛ1 = i;
    }
    return calls(fs);
}

internal static error /*err*/ deferred() { error err = default; GoFrame ᒐ = default; try {
    nint i = 0;
again:
    {
        nint x = i;
        ref var c = ref heap<cell>(new cell(i), out var Ꮡc);
        defer(ᴛ1 => fmt.Print("args ", ᴛ1, "; "), x, ref ᒐ);
        defer(() => Ꮡc.Value.inc(), ref ᒐ);
        defer([GoFunc("deferred.func1")] () => {
            fmt.Print("defer ", x, Ꮡc.Value.n, "; ");
            var evalᴛ1 = fmt.Errorf("e%d"u8, x);
            err = errors.Join(err, evalᴛ1);
        }, ref ᒐ);
        i++;
        if (i < 3) {
            goto again;
        }
        err = default;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static partial nint routines() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    nint sum = 0;
    nint i = 0;
spawn:
    {
        nint n = i;
        Ꮡwg.Add(1);
        goǃ([GoFunc("routines.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            Ꮡmu.Lock();
            sum = sum * 1 + ((nint)1).Lsh((int64)(4 * n));
            Ꮡmu.Unlock();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        i++;
        if (i < 5) {
            goto spawn;
        }
        Ꮡwg.Wait();
        return sum;
    }
}

internal static partial slice<nint> inLiteral() {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("inLiteral.func1")] () => {
        nint i = 0;
again:
        {
            ref var s = ref heap<slice<nint>>(slice<nint>([i]), out var Ꮡs);
            var add = [GoFunc("inLiteral.func1.1")] () => {
                Ꮡs.ValueSlot = append(Ꮡs.ValueSlot, len(Ꮡs.ValueSlot));
                return len(Ꮡs.ValueSlot) * 10 + Ꮡs.ValueSlot[0];
            };
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, add);
            i++;
            if (i < 3) {
                goto again;
            }
            add();
        }
    })();
    return calls(append(fs, fs[0]));
}

internal static slice<nint> loopLabel() {
    slice<Func<nint>> fs = default;
    nint i = 0;
L:
    for (nint k = 0; k < 3; k++) {
        if (k == 1) {
            goto continue_L;
        }
        if (i > 5) {
            goto break_L;
        }
        i++;
continue_L:;
    }
break_L:;
    {
        nint x = i;
        fs = append(fs, [GoFunc("loopLabel.func1")] () => x);
        if (i < 6) {
            goto L;
        }
        return calls(fs);
    }
}

internal static nint uncaptured() {
    nint i = 0;
again:
    nint x = i;
    i++;
    if (i < 3) {
        goto again;
    }
    return x;
}

internal static partial slice<nint> rangeFunc(Action<Func<nint, bool>> seq) {
    ref var fs = ref heap<slice<Func<nint>>>(out var Ꮡfs);
    nint i = 0;
again:
    {
        nint x = i;
        // for v := range seq
        var rangeᴛ1 = new golib.RangeFuncState();
        seq([GoFunc("rangeFunc-range1")] (nint v) => {
            rangeᴛ1.Enter();
            if (v > 1) {
                return rangeᴛ1.Break();
            }
            Ꮡfs.ValueSlot = append(Ꮡfs.ValueSlot, [GoFunc("rangeFunc.func1")] () => x * 10 + v);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        i++; if (i < 2) {
            goto again;
        }
        return calls(fs);
    }
}

internal static partial slice<T> /*out*/ gen<T>(slice<T> vs) {
    slice<T> @out = default;

    slice<Func<T>> fs = default;
    nint i = 0;
again:
    {
        var v = vs[i].ΔCopy();
        var vʗ1 = v;
        fs = append(fs, [GoFunc("gen[...].func1")] T () => vʗ1.ΔCopy());
        i++; if (i < len(vs)) {
            goto again;
        }
        foreach (var (_, f) in range(fs)) {
            @out = append(@out, f());
        }
        return @out;
    }
}

partial struct worker {
    /*embed*/ internal ж<cell> cell;
    internal ж<Δsync.Mutex> mu;
    internal ж<Δsync.WaitGroup> wg;
    internal ж<slice<nint>> o;
}

internal static void run(this worker w, nint k) {
    w.mu.Lock();
    w.o.ValueSlot = append(w.o.ValueSlot, w.n * 10 + k);
    w.mu.Unlock();
    w.wg.Done();
}

internal static partial void goMethods() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    ref var @out = ref heap<slice<nint>>(out var Ꮡout);
    ref var w = ref heap<worker>(new worker(Ꮡ(new cell()), Ꮡmu, Ꮡwg, Ꮡout), out var Ꮡw);
    ref var i = ref heap<nint>(0, out var Ꮡi);
again:
    w.cell = Ꮡ(new cell(n: i));
    Ꮡwg.Add(1);
    {
        var wʗ1 = w;
        goǃ(ᴛ1 => wʗ1.run(ᴛ1), i);
    }
    i++; if (i < 6) {
        goto again;
    }
    Ꮡwg.Wait();
    nint s = 0;
    foreach (var (_, v) in range(@out)) {
        s += v;
    }
    fmt.Println(len(@out), s);
}

internal static void main() {
    fmt.Println(simple());
    fmt.Println(onLabel());
    fmt.Println(labelled());
    fmt.Println(nestedLabels());
    fmt.Println(outerShared());
    fmt.Println(outerOnly());
    fmt.Println(forwardIn());
    fmt.Println(inner(2));
    fmt.Println(methodValue());
    fmt.Println(deferred());
    fmt.Println(outerMethods());
    fmt.Println(labelledMethod());
    outerDefers();
    fmt.Println();
    fmt.Println(inLoop());
    goMethods();
    fmt.Println(routines());
    fmt.Println(inLiteral());
    fmt.Println(loopLabel());
    fmt.Println(uncaptured());
    fmt.Println(rangeFunc([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (Func<nint, bool> y) => {
        _ = y(0) && y(1) && y(2);
    }));
    fmt.Println(gen(slice<@string>(["a", "b"])));
    labeledScopes();
}

} // end main_package
