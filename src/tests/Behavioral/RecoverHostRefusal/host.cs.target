// Written by hand in place of host.go's conversion: each function raises what .NET raises where Go has nothing to refuse.
// The program's own recover must catch each one, and an unrecovered one must end it as a panic does.
[module: go.GoManualConversion]

namespace go;

partial class main_package {

private static class Unsupported {
    internal static readonly nint Value = unsupported();
}

private static class Refused {
    internal static readonly nint Value = refuse();
}

private static nint refuse() => throw panic("go2cs: a named refusal, found while a type starts");

internal static nint unsupported() => throw new NotSupportedException("stand-in: not supported");

internal static nint unsupportedOnSystem() => throw new PlatformNotSupportedException("stand-in: not supported on this system");

internal static nint unsupportedInInitializer() => Unsupported.Value;

internal static nint refusedInInitializer() => Refused.Value;

// Native AOT holds no code for a method closed over a value type it never saw; the JIT makes the code, so the refusal is
// raised here.
internal static nint noCode() {
    typeof(main_package).GetMethod(nameof(sizeOf), System.Reflection.BindingFlags.NonPublic | System.Reflection.BindingFlags.Static)!
        .MakeGenericMethod(typeof((byte, decimal, char))).Invoke(null, null);

    throw new NotSupportedException("stand-in: no code for a type");
}

private static nint sizeOf<T>() => System.Runtime.CompilerServices.Unsafe.SizeOf<T>();

} // end main_package
