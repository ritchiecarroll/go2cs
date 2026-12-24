namespace go.MethodTypeArrayLengths;

partial class lib_package {

partial struct Far {
    public nint Calls;
}

internal static error Grid⁔(/*this*/ ref Far f, /*[2][3]*/ ж<array<array<nint>>> Ꮡargs, /*[2]*/ ж<array<nint>> Ꮡreply) {
    ref var args = ref Ꮡargs.DerefOrNull();
    ref var reply = ref Ꮡreply.DerefOrNull();

    f.Calls++;
    foreach (var (i, vᴛ1) in range(args)) {
        var row = vᴛ1.Clone();

        foreach (var (_, v) in range(row.ΔRangeSnapshot())) {
            reply[i] += v;
        }
    }
    return default;
}

} // end lib_package
