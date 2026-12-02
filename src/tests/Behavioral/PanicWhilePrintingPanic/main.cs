namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using go.os;
using Δio = io_package;

partial class main_package {

partial struct badErr {
}

internal static @string Error(this badErr _) { throw panic("inside Error"); }

partial struct nilErr {
    internal @string msg;
}

internal static @string Error(this ref nilErr e) { return e.msg; }

partial struct badStringer {
}

internal static @string String(this badStringer _) { throw panic(errors.New("inside String")); }

internal static void main() {
    var exprᴛ1 = Δos.Getenv("PANIC_PRINT_CHILD");
    switch (ᐧ) {
    case {} when exprᴛ1 == "bad-error"u8: {
        throw panic(new badErr());
        break;
    }
    case {} when exprᴛ1 == "nil-pointer-error"u8: {
        ж<nilErr> e = default;
        throw panic(e.OrTypedNil());
        break;
    }
    case {} when exprᴛ1 == "bad-stringer"u8: {
        throw panic(new badStringer());
        break;
    }
    case {} when exprᴛ1 == "control"u8: {
        throw panic(errors.New("an ordinary error"));
        break;
    }
    case {} when exprᴛ1 == ""u8: {
        foreach (var (_, c) in range(slice<@string>(["bad-error", "nil-pointer-error", "bad-stringer", "control"]))) {
            run(c);
        }
        break;
    }}

}

internal static void run(@string c) {
    var cmd = exec.Command(Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "PANIC_PRINT_CHILD="u8 + c, (@string)"GOTRACEBACK=single");
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
    var err = cmd.Run();
    nint code = -1;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    }
    @string first = "";
    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr)); if (scanner.Scan()) {
        first = scanner.Text();
    }
    fmt.Printf("%s: exit %d: %s\n"u8, c, code, first);
}

} // end main_package
