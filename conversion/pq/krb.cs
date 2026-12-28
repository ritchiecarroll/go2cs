namespace go.github.com.lib;

partial class pq_package {

public delegate (GSS, error) NewGSSFunc();

internal static NewGSSFunc newGss;

public static void RegisterGSSProvider(NewGSSFunc newGssArg) {
    newGss = newGssArg;
}

partial interface GSS {
    (slice<byte>, error) GetInitToken(@string host, @string service);
    (slice<byte>, error) GetInitTokenFromSpn(@string spn);
    (bool done, slice<byte> outToken, error err) Continue(slice<byte> inToken);
}

} // end pq_package
