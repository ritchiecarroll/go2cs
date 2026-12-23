namespace go.ForeignValueTypeConstraint.lib;

using fmt = fmt_package;
using io = io_package;

partial class named_package {

partial interface Namer {
    @string String();
}

public static partial @string Own<S>(S s)
    where S : Namer
{
    s = s.ΔCopy();

    return fmt.Sprintf("own %s %T"u8, s.String(), (s).OrTypedNilOf());
}

public static partial @string Read<S>(S s)
    where S : io.Reader
{
    s = s.ΔCopy();

    var b = new slice<byte>(8);
    var (n, err) = s.Read(b);
    return fmt.Sprintf("%q %v %T"u8, b.slice(0, n), err, (s).OrTypedNilOf());
}

} // end named_package
