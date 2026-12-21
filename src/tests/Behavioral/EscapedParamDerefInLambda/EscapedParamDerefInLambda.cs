namespace go;

using fmt = fmt_package;
using rand = math.rand_package;
using math;

partial class main_package {

internal static Action appendLater(ж<slice<nint>> Δslice, nint v) {
    return [GoFunc("appendLater.func1")] () => {
        Δslice.ValueSlot = append(Δslice.ValueSlot, v);
    };
}

internal static Action appendNowAndLater(ж<slice<nint>> Ꮡslice, nint v) {
    ref var Δslice = ref Ꮡslice.DerefOrNull();

    Δslice = append(Δslice, -v);
    return [GoFunc("appendNowAndLater.func1")] () => {
        Ꮡslice.ValueSlot = append(Ꮡslice.ValueSlot, v);
    };
}

internal static Func<Action> wrapper(ж<slice<nint>> Δslice, nint v) {
    return [GoFunc("wrapper.func1")] () => [GoFunc("wrapper.func1.1")] () => {
            Δslice.ValueSlot = append(Δslice.ValueSlot, v);
        };
}

internal static Func<nint> lengthLater(ж<slice<nint>> Δslice) {
    return [GoFunc("lengthLater.func1")] () => len(Δslice.ValueSlot);
}

internal static Func<nint> drawLater(ж<rand.Rand> randΔ1) {
    return [GoFunc("drawLater.func1")] () => {
        var r = randΔ1.Value;
        return r.Intn(1);
    };
}

internal static Func<nint> setRandLater(ж<rand.Rand> randΔ1)
    /* where P : *rand.Rand (erased: P renders as ж<rand.Rand>) */
{
    return [GoFunc("setRandLater[...].func1")] () => {
        var r = randΔ1.Value;
        return r.Intn(1);
    };
}

internal static partial void main() {
    ref var nums = ref heap<slice<nint>>(out var Ꮡnums);
    appendLater(Ꮡnums, 1)();
    appendNowAndLater(Ꮡnums, 2)();
    wrapper(Ꮡnums, 3)()();
    var evalᴛ1 = lengthLater(Ꮡnums);
    var evalᴛ2 = evalᴛ1();
    fmt.Println(nums, evalᴛ2);

    fmt.Println(drawLater(rand.New(rand.NewSource(1)))(), lengthLater(Ꮡnums)() == 4);
    fmt.Println(setRandLater(rand.New(rand.NewSource(2)))() + 5);
}

} // end main_package
