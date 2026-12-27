namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using myerr = PredeclaredNameFolder.error_package;
using code = PredeclaredNameFolder.Δerror.code_package;
using anym = PredeclaredNameFolder.Δmap.any_package;
using conv = PredeclaredNameFolder.Δstring.conv_package;
using PredeclaredNameFolder.Δerror;
using PredeclaredNameFolder.Δstring;
using error = PredeclaredNameFolder.error_package;
using Δany = PredeclaredNameFolder.Δmap.any_package;

partial class main_package {

internal static partial void main() {
    var err = myerr.New(code.NotFound);
    ref var e = ref heap<ж<myerr.E>>(out var Ꮡe);
    fmt.Println(err, errors.As(err, Ꮡe), e.C == code.NotFound);
    (var s, err) = conv.Up("a");
    var (m, err2) = anym.Make((nint)3);
    fmt.Println(s, err, m, err2);
    fmt.Printf("%T %T %T\n"u8, s, m, e.C);
    fmt.Println(reflect.TypeOf(s).PkgPath(), reflect.TypeOf(m).PkgPath(), reflect.TypeOf(e.C).PkgPath(), reflect.TypeOf(e.Value).PkgPath());
}

} // end main_package
