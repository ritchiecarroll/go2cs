namespace go.github.com.lib.pq.@internal;

using os = os_package;
using user = go.os.user_package;
using runtime = runtime_package;
using go.os;

partial class pqutil_package {

public static (@string, error) User() {
    @string env = "USER";
    if (runtime.GOOS == "plan9"u8) {
        env = "user";
    }
    @string n = os.Getenv(env); if (n != ""u8) {
        return (n, default);
    }

    var (u, err) = user.Current();
    if (err != nil) {
        return ("", err);
    }
    return (u.Username, default);
}

} // end pqutil_package
