namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static partial void main() {
    ref var arr = ref heap<array<nint>>(array<nint>([10, 20, 30, 40]), out var Ꮡarr);
    var s = Ꮡarr.slice(0, 4);

    nint sum = 0;
    foreach (var i in range(len(s))) {
        sum += i;
    }

    nint total = 0;
    foreach (var (_, v) in range(s)) {
        total += v;
    }

    foreach (var i in range(len(s))) {
        var ps = Ꮡ(s, i);
        ps.Value += 1;
    }

    fmt.Println(sum, total, s[0]);

    ref var ip = ref heap<ж<array<nint>>>(Ꮡarr, out var Ꮡip);
    if (never) {
        var back = (~Ꮡip.Reinterpret<ж<array<nint>>, ж<array<int64>>>()).Value.Clone();
        _ = back;
    }

    [GoFunc("main.func1")] @unsafe.Pointer pick(bool u) {
        if (u) {
            return (@unsafe.Pointer)(uintptr)0;
        }
        return @unsafe.Pointer.FromPinnedBox(Ꮡip.ValueSlot);
    }
    _ = pick(true);

    var op = (opaque)@unsafe.Pointer.To<array<nint>>(@unsafe.Pointer.FromPinnedBox(ip));
    _ = op;
}

/*[4]*/ partial struct opaque /*ж<array<nint>>*/;

internal static bool never;

} // end main_package
