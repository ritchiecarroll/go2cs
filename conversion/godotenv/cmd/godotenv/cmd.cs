namespace go.github.com.joho.godotenv.cmd;

using flag = flag_package;
using fmt = fmt_package;
using log = log_package;
using strings = strings_package;
using godotenv = go.github.com.joho.godotenv_package;
using go.github.com.joho;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string runAProcessWithAnEnvˢ = """

Run a process with an env setup from a .env file

godotenv [-o] [-f ENV_FILE_PATHS] COMMAND_ARGS

ENV_FILE_PATHS: comma separated paths to .env files
COMMAND_ARGS: command and args you want to run

example
  godotenv -f /path/to/something/.env,/another/path/.env fortune

"""u8.Raw();

internal static void main() {
    ref var showHelp = ref heap(new bool(), out var ᏑshowHelp);
    flag.BoolVar(ᏑshowHelp, "h", false, "show help");
    ref var rawEnvFilenames = ref heap(new @string(), out var ᏑrawEnvFilenames);
    flag.StringVar(ᏑrawEnvFilenames, "f", "", "comma separated paths to .env files");
    ref var overload = ref heap(new bool(), out var Ꮡoverload);
    flag.BoolVar(Ꮡoverload, "o", false, "override existing .env variables");

    flag.Parse();

    @string usage = runAProcessWithAnEnvˢ;
    var args = flag.Args();
    if (showHelp || len(args) == 0) {
        fmt.Println(usage);
        return;
    }

    slice<@string> envFilenames = default;
    if (rawEnvFilenames != ""u8) {
        envFilenames = strings.Split(rawEnvFilenames, ",");
    }

    @string cmd = args[0];
    var cmdArgs = args[1..];

    var err = godotenv.Exec(envFilenames, cmd, cmdArgs, overload);
    if (err != nil) {
        log.Fatal(err);
    }
}

} // end main_package
