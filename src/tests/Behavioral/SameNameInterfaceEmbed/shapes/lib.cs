namespace go.SameNameInterfaceEmbed;

using errors = errors_package;

partial class shapes_package {

public static error ErrClosed = errors.New("shapes: use of closed connection");

partial interface Conn {
    (nint n, error err) Read(slice<byte> b);
    (nint n, error err) Write(slice<byte> b);
    error Close();
    @string LocalAddr();
    @string RemoteAddr();
}

partial struct Pipe {
    public @string Name;
    internal slice<byte> buf;
    internal bool closed;
}

public static ж<Pipe> NewPipe(@string name) {
    return Ꮡ(new Pipe(Name: name));
}

internal static (nint, error) Read⁔(/*this*/ ref Pipe p, slice<byte> b) {
    if (p.closed) {
        return (0, ErrClosed);
    }

    nint n = copy(b, p.buf);
    p.buf = p.buf.slice(n);
    return (n, default);
}

internal static (nint, error) Write⁔(/*this*/ ref Pipe p, slice<byte> b) {
    if (p.closed) {
        return (0, ErrClosed);
    }

    p.buf = appendꓸꓸꓸ(p.buf, b);
    return (len(b), default);
}

internal static error Close⁔(/*this*/ ref Pipe p) {
    if (p.closed) {
        return ErrClosed;
    }

    p.closed = true;
    return default;
}

internal static @string LocalAddr⁔(/*this*/ ref Pipe p) { return "local:"u8 + p.Name; }

internal static @string RemoteAddr⁔(/*this*/ ref Pipe p) { return "remote:"u8 + p.Name; }

} // end shapes_package
