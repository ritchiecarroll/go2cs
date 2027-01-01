namespace go.github.com.mattn.go_isatty;

using unix = golang.org.x.sys.unix_package;
using golang.org.x.sys;

partial class isatty_package {

public static bool IsTerminal(uintptr fd) {
    var (_, err) = unix.IoctlGetWinsize((nint)fd, unix.TIOCGWINSZ);
    return err == nil;
}

public static bool IsCygwinTerminal(uintptr fd) {
    return false;
}

} // end isatty_package
