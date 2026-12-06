namespace go.PointerEmbedQualified.io;

using fs = go.io.fs_package;
using go.io;

partial class fsx_package {

partial struct Wrapped {
    /*embed*/ public ж<go.io.fs_package.PathError> PathError;
    public nint N;
}

public static Wrapped New(@string op) {
    return new Wrapped(Ꮡ(new fs.PathError(Op: op, Path: "fsx", Err: fs.ErrNotExist)), 1);
}

} // end fsx_package
