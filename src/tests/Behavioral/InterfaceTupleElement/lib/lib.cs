namespace go.InterfaceTupleElement;

using errors = errors_package;

partial class lib_package {

partial interface LongSealer {
    nint Overhead();
}

partial interface ShortSealer :
    LongSealer
{
    bool KeyPhase();
}

partial struct aead {
    internal nint n;
}

internal static nint Overhead⁔(/*this*/ ref aead a) { return a.n; }
internal static bool KeyPhase⁔(/*this*/ ref aead a) { return a.n % 2 == 0; }

public static error ErrNoKeys = errors.New("no keys");

public static (LongSealer, error) Initial() { return (new aeadжLongSealer(Ꮡ(new aead(1))), default); }

public static (ShortSealer, error) Short() { return (new aeadжShortSealer(Ꮡ(new aead(2))), default); }

public static (LongSealer, error) None() { return (default, ErrNoKeys); }

public static (LongSealer, LongSealer) Two() { return (new aeadжLongSealer(Ꮡ(new aead(3))), new aeadжLongSealer(Ꮡ(new aead(4)))); }

} // end lib_package
