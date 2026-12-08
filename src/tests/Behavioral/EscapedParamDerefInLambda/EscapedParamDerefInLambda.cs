namespace go;

using fmt = fmt_package;
using rand = math.rand_package;
using math;

partial class main_package {

internal static Action appendLater(ж<slice<nint>> Δslice, nint v) {
    return [GoFunc("appendLater.func1")] () => {
        ᏑΔslice.ValueSlot = append(Δslice.ValueSlot, v);
    };
}

internal static Action appendNowAndLater(ж<slice<nint>> Ꮡslice, nint v) {
    ref var Δslice = ref Ꮡslice.DerefOrNull();

    Δslice = append(Δslice, -v);
    return [GoFunc("appendNowAndLater.func1")] () => {
        ᏑΔslice.ValueSlot = append(Ꮡslice.ValueSlot, v);
    };
}

internal static Func<Action> wrapper(ж<slice<nint>> Δslice, nint v) {
    return [GoFunc("wrapper.func1")] () => [GoFunc("wrapper.func1.1")] () => {
            ᏑΔslice.ValueSlot = append(Δslice.ValueSlot, v);
        };
}

internal static Func<nint> lengthLater(ж<slice<nint>> Δslice) {
    return [GoFunc("lengthLater.func1")] () => len(Δslice.ValueSlot);
}

internal static Action bumpLater(ж<nint> rand) {
    return [GoFunc("bumpLater.func1")] () => {
        rand.Value += 10;
    };
}

internal static void main() {
    ref var nums = ref heap<slice<nint>>(out var Ꮡnums);
    appendLater(Ꮡnums, 1)();
    appendNowAndLater(Ꮡnums, 2)();
    wrapper(Ꮡnums, 3)()();
    var evalᴛ1 = lengthLater(Ꮡnums);
    var evalᴛ2 = evalᴛ1();
    fmt.Println(nums, evalᴛ2);

    ref var n = ref heap<nint>(5, out var Ꮡn);
    bumpLater(Ꮡn)();
    var evalᴛ3 = rand.NewSource(1);
    var evalᴛ4 = rand.New(evalᴛ3);
    var evalᴛ5 = evalᴛ4.Intn(1);
    fmt.Println(n, evalᴛ5 == 0);
}

} // end main_package
