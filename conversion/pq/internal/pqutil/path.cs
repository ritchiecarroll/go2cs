namespace go.github.com.lib.pq.@internal;

using errors = errors_package;
using fmt = fmt_package;
using io = io_package;
using os = os_package;
using user = go.os.user_package;
using filepath = path.filepath_package;
using runtime = runtime_package;
using syscall = syscall_package;
using fs = go.io.fs_package;
using go.io;
using go.os;
using path;

partial class pqutil_package {

public static @string Home(bool subdir) {
    if (runtime.GOOS == "windows"u8) {
        @string ad = os.Getenv("APPDATA");
        if (ad == ""u8) {
            return "";
        }
        return filepath.Join(ad, "postgresql");
    }

    var (home, _) = os.UserHomeDir();
    if (home == ""u8) {
        var (u, err) = user.Current();
        if (err != nil) {
            return "";
        }
        home = u.HomeDir;
    }
    if (subdir) {
        home = filepath.Join(home, ".postgresql");
    }
    return home;
}

public static bool ErrNotExists(error err) {
    ref var perr = ref heap<ж<fs.PathError>>(@new<fs.PathError>(), out var Ꮡperr);
    if (errors.As(err, Ꮡperr) && (AreEqual(perr.Err, syscall.ENOENT) || AreEqual(perr.Err, syscall.ENOTDIR))) {
        return true;
    }
    return false;
}

public static io.Writer WarnFD = new os.FileжWriter(os.Stderr);

public static partial @string Pgpass(@string passfile) {
    if (passfile == ""u8) {
        @string home = Home(false);
        if (home == ""u8) {
            return "";
        }
        passfile = filepath.Join(home, ".pgpass");
    }

    if (runtime.GOOS != "windows"u8) {
        var (fi, err) = os.Stat(passfile);
        if (err != nil) {
            return "";
        }
        if ((fs.FileMode)(fi.Mode().Perm() & (0x77)) != 0) {
            fmt.Fprintf(WarnFD,
                "WARNING: password file %q has group or world access; permissions should be u=rw (0600) or less\n"u8,
                passfile);
            return "";
        }
    }
    return passfile;
}

} // end pqutil_package
