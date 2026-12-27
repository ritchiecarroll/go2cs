namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using strings = strings_package;
using syscall = syscall_package;
using go.os;

partial class main_package {

internal static readonly @string marker = "CHILD_NUL_TEXT"u8;

internal static void child() {
    var (dir, _) = Δos.Getwd();
    fmt.Printf("  started: args %q, marker %q, directory is root: %t\n"u8, Δos.Args[1..], Δos.Getenv(marker), dir == ((@string)(rune)Δos.PathSeparator));
}

internal static void answer(@string what, error err) {
    switch (ᐧ) {
    case {} when err == nil: {
        fmt.Printf("%s: no error\n"u8, what);
        break;
    }
    case {} when errors.Is(err, syscall.EINVAL): {
        fmt.Printf("%s: invalid argument\n"u8, what);
        break;
    }
    default: {
        fmt.Printf("%s: another error\n"u8, what);
        break;
    }}

}

internal static void startProcess(@string what, @string name, slice<@string> args, Δos.ProcAttr attrʗp) {
    ref var attr = ref heap(attrʗp, out var Ꮡattr);

    attr.Files = [default, Δos.Stdout, Δos.Stderr];
    var (p, err) = Δos.StartProcess(name, args, Ꮡattr);

    if (err == nil) {
        (_, err) = p.Wait();
    }

    answer("os.StartProcess, "u8 + what, err);
}

internal static void run(@string what, ж<exec.Cmd> Ꮡcmd) {
    ref var cmd = ref Ꮡcmd.DerefOrNull();

    (cmd.Stdout, cmd.Stderr) = (new Δos.FileжWriter(Δos.Stdout), new Δos.FileжWriter(Δos.Stderr));
    answer("exec.Cmd, "u8 + what, Ꮡcmd.Run());
}

internal static partial void main() {
    if (len(Δos.Args) > 1) {
        child();
        return;
    }

    var (self, err) = Δos.Executable();

    if (err != nil) {
        throw panic(err);
    }

    var env = append(Δos.Environ(), marker + "=whole");
    var args = slice<@string>([self, "one", "two"]);

    startProcess("no NUL", self, args, new Δos.ProcAttr(Env: env));
    startProcess("name", self + "\x00x"u8, args, new Δos.ProcAttr(Env: env));
    startProcess("argument", self, [self, "one", ((@string)(new byte[]{0x61, 0x00, 0x62}))], new Δos.ProcAttr(Env: env));
    startProcess("first argument", self, [self + "\x00x"u8, "one"], new Δos.ProcAttr(Env: env));
    startProcess("environment", self, args, new Δos.ProcAttr(Env: append(Δos.Environ(), marker + ((@string)(new byte[]{0x3d, 0x63, 0x00, 0x64})))));
    startProcess("directory", self, args, new Δos.ProcAttr(Env: env, Dir: "/\x00x"));

    startProcess("directory with Sys", self, args, new Δos.ProcAttr(Env: env, Dir: "/\x00x", Sys: Ꮡ(new syscall.SysProcAttr())));

    var cmd = exec.Command(self, "one", "two");
    cmd.Env = env;
    run("no NUL", cmd);

    cmd = exec.Command(self, "one", ((@string)(new byte[]{0x61, 0x00, 0x62})));
    cmd.Env = env;
    run("argument", cmd);

    cmd = exec.Command(self, "one", "two");
    (cmd.Env, cmd.Dir) = (env, "/\x00x");
    run("directory", cmd);

    cmd = exec.Command(self, "one", "two");
    cmd.Env = append(Δos.Environ(), marker + ((@string)(new byte[]{0x3d, 0x63, 0x00, 0x64})));
    err = cmd.Run();
    fmt.Println("exec.Cmd, environment:", err);

    cmd = exec.Command(self + "\x00x"u8, "one", "two");
    cmd.Stdout = new Δos.FileжWriter(Δos.Stdout);
    err = cmd.Run();
    fmt.Println("exec.Cmd, name: refused:", err != nil && !strings.Contains(err.Error(), "exit status"));
}

} // end main_package
