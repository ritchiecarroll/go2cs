namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using time = time_package;

partial class main_package {

partial struct job {
    internal @string name;
    internal Δsync.WaitGroup wg;
}

internal static uint64 word(ж<Δsync.WaitGroup> wg) {
    return reflect.ValueOf(wg.OrTypedNil()).Elem().FieldByName("state").FieldByName("v").Uint();
}

internal static partial bool ends(ж<Δsync.WaitGroup> wg) {
    var done = new channel<bool>(1);

    var doneʗ1 = done;
    goǃ([GoFunc("ends.func1")] () => {
        wg.Wait();
        doneʗ1.ᐸꟷ(true);
    });

    var doneᴛ1 = done;
    var selᴛ2 = time.After(200 * time.Millisecond);
    switch (select(ᐸꟷ(doneᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when doneᴛ1.ꟷᐳ(out _): {
        return true;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        return false;
    }}
    return default;
}

internal static void waiting(ж<Δsync.WaitGroup> wg, uint64 n) {
    for (nint i = 0; i < 10000 && (word(wg) & 0x7fffffff) != n; i++) {
        time.Sleep(time.Millisecond);
    }
}

internal static partial void caught(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("caught.func1")] () => {
        fmt.Println(what, "->", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    ref var a = ref heap(new Δsync.WaitGroup(), out var Ꮡa);
    Ꮡa.Add(2);
    ref var b = ref heap<Δsync.WaitGroup>(a, out var Ꮡb);
    Ꮡb.Done();
    fmt.Println("copy:", word(Ꮡa) >> 32, word(Ꮡb) >> 32);
    Ꮡb.Done();
    fmt.Println("copy ends:", ends(Ꮡb), "original ends:", ends(Ꮡa));
    Ꮡa.Add(-2);
    fmt.Println("original ends after its own Done:", ends(Ꮡa));

    ref var j = ref heap<job>(new job(name: "j"), out var Ꮡj);
    Ꮡj.Ꮡwg.Add(1);
    ref var k = ref heap<job>(j, out var Ꮡk);
    Ꮡk.Ꮡwg.Done();
    fmt.Println("struct copy:", word(Ꮡj.Ꮡwg) >> 32, word(Ꮡk.Ꮡwg) >> 32, j == k);
    Ꮡj.Ꮡwg.Done();
    fmt.Println("struct ==:", j == k, j == new job(name: "j"));

    ref var c = ref heap(new Δsync.WaitGroup(), out var Ꮡc);
    ref var d = ref heap(new Δsync.WaitGroup(), out var Ꮡd);
    fmt.Println("unused ==:", c == d, reflect.DeepEqual(c, d));
    Ꮡc.Add(1);
    fmt.Println("one used ==:", c == d, reflect.DeepEqual(c, d));
    Ꮡd.Add(1);
    fmt.Println("same count ==:", c == d, reflect.DeepEqual(c, d));
    Ꮡc.Done();
    Ꮡd.Done();
    fmt.Println("both done ==:", c == d, c == new Δsync.WaitGroup());

    ref var p = ref heap(new Δsync.WaitGroup(), out var Ꮡp);
    fmt.Printf("%v | %+v\n"u8, p, p);
    Ꮡp.Add(3);
    fmt.Printf("%v | %+v\n"u8, p, p);
    Ꮡp.Add(-3);
    var t = reflect.TypeOf(p);
    fmt.Println(t.Size(), t.NumField(), t.Field(0).Name, t.Field(1).Name, t.Field(2).Name);

    ref var w = ref heap(new Δsync.WaitGroup(), out var Ꮡw);
    Ꮡw.Add(1);
    var woke = new channel<bool>(1);

    var wokeʗ1 = woke;
    goǃ([GoFunc("main.func1")] () => {
        Ꮡw.Wait();
        wokeʗ1.ᐸꟷ(true);
    });

    waiting(Ꮡw, 1);
    ref var x = ref heap<Δsync.WaitGroup>(w, out var Ꮡx);
    fmt.Println("waited-on copy:", word(Ꮡx) >> 32, word(Ꮡx) & 0x7fffffff, x == w);
    Ꮡx.Done();

    var wokeᴛ1 = woke;
    var selᴛ4 = time.After(200 * time.Millisecond);
    switch (select(ᐸꟷ(wokeᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ4, ꓸꓸꓸ))) {
    case 0 when wokeᴛ1.ꟷᐳ(out _): {
        fmt.Println("the copy's Done woke the original's waiter");
        break;
    }
    case 1 when selᴛ4.ꟷᐳ(out _): {
        fmt.Println("the original still waits");
        break;
    }}

    Ꮡw.Done();
    ᐸꟷ(woke);
    fmt.Println("after both:", word(Ꮡw), word(Ꮡx));

    var s = new slice<Δsync.WaitGroup>(1, 1);
    Ꮡ(s, 0).Add(1);
    var old = Ꮡ(s, 0);
    s = append(s, new Δsync.WaitGroup());
    old.Done();
    fmt.Println("grown slice:", word(old) >> 32, word(Ꮡ(s, 0)) >> 32, ends(Ꮡ(s, 0)));
    Ꮡ(s, 0).Done();

    ref var g = ref heap(new Δsync.WaitGroup(), out var Ꮡg);
    var @out = new channel<nint>(0);

    for (nint round = 0; round < 3; round++) {
        Ꮡg.Add(1);

        for (nint i = 0; i < 50; i++) {
            var outʗ1 = @out;
            goǃ([GoFunc("main.func2")] () => {
                Ꮡg.Wait();
                outʗ1.ᐸꟷ(1);
            });
        }

        waiting(Ꮡg, 50);
        Ꮡg.Done();
        nint sum = 0;

        for (nint i = 0; i < 50; i++) {
            sum += ᐸꟷ(@out);
        }

        fmt.Println("round", round, sum, word(Ꮡg));
    }

    caught("below zero", [GoFunc("main.func3")] () => {
        ref var n = ref heap(new Δsync.WaitGroup(), out var Ꮡn);
        Ꮡn.Add(1);
        Ꮡn.Add(-2);
    });

    ref var tasks = ref heap(new Δsync.WaitGroup(), out var Ꮡtasks);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    nint total = 0;

    foreach (var i in range(10)) {
        Ꮡtasks.Go([GoFunc("main.func4")] () => {
            Ꮡmu.Lock();
            total += i;
            Ꮡmu.Unlock();
        });
    }

    Ꮡtasks.Wait();
    fmt.Println("tasks:", total, tasks == new Δsync.WaitGroup());
}

} // end main_package
