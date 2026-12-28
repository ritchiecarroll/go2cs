namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using Δsync = sync_package;

partial class main_package {

partial struct point {
    public float64 X, Y;
}

internal static void show(@string name, ж<Δsync.Map> m) {
    fmt.Print(name, ":");
    m.Range([GoFunc("show.func1")] (any k, any v) => {
        fmt.Print(" ", k, "=", v);
        return true;
    });
    fmt.Println();
}

internal static partial void main() {
    var nz = Δmath.Copysign(0D, -1D);
    ref var m = ref heap(new Δsync.Map(), out var Ꮡm);
    Ꮡm.Store(0.0D, (nint)1);
    Ꮡm.Store(nz, (nint)2);
    show("store", Ꮡm);
    var (ᴛ1, ᴛ2) = Ꮡm.Swap(0.0D, (nint)3);
    fmt.Println(ᴛ1, ᴛ2);
    show("swap", Ꮡm);
    fmt.Println(Ꮡm.CompareAndSwap(nz, (nint)3, (nint)4), Ꮡm.CompareAndSwap(0.0D, (nint)3, (nint)5));
    show("compare and swap", Ꮡm);
    var (ᴛ3, ᴛ4) = Ꮡm.LoadOrStore(0.0D, (nint)6);
    fmt.Println(ᴛ3, ᴛ4);
    show("load or store", Ꮡm);
    var (ᴛ5, ᴛ6) = Ꮡm.Load(0.0D);
    fmt.Println(ᴛ5, ᴛ6);
    Ꮡm.Delete(0.0D);
    show("delete", Ꮡm);

    ref var p = ref heap(new Δsync.Map(), out var Ꮡp);
    Ꮡp.Store(new point(0D, 1D), "a");
    Ꮡp.Store(new point(nz, 1D), "b");
    show("struct", Ꮡp);
    Ꮡp.Clear();
    Ꮡp.Store(new float32[]{}.array(2), "c");
    Ꮡp.Store(new array<float32>(2){[1] = (float32)nz}, "d");
    show("array", Ꮡp);
    Ꮡp.Clear();
    Ꮡp.Store(complex(nz, 0D), (nint)1);
    Ꮡp.Store(complex(0D, nz), (nint)2);
    show("complex", Ꮡp);
    Ꮡp.Clear();
    Ꮡp.Store((nint)0, "int");
    Ꮡp.Store((nint)0, "again");
    show("others", Ꮡp);

    ref var a = ref heap(new Δsync.Map(), out var Ꮡa);
    var k = array<float64>([nz, 2D]);
    Ꮡa.Store(array<float64>([0D, 2D]), (nint)1);
    Ꮡa.Store(k.Clone(), (nint)2);
    k[1] = 9D;
    show("copy", Ꮡa);

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var g in range(4)) {
        Ꮡwg.Add(1);
        goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            foreach (var i in range(1000)) {
                if (g % 2 == 0) {
                    Ꮡm.Store(0.0D, i);
                } else {
                    Ꮡm.Store(nz, i);
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    Ꮡm.Store(nz, "last");
    show("goroutines", Ꮡm);
}

} // end main_package
