namespace go.github.com.lib.pq.@internal;

using errors = errors_package;
using os = os_package;
using syscall = syscall_package;
using fs = go.io.fs_package;
using go.io;

partial class pqutil_package {

public static error ErrSSLKeyUnknownOwnership = errors.New("pq: could not get owner information for private key, may not be properly protected");
public static error ErrSSLKeyHasWorldPermissions = errors.New("pq: private key has world access; permissions should be u=rw,g=r (0640) if owned by root, or u=rw (0600), or less");

public static error SSLKeyPermissions(@string sslkey) {
    var (fi, err) = os.Stat(sslkey);
    if (err != nil) {
        return err;
    }

    return CheckPermissions(fi);
}

public static partial error CheckPermissions(fs.FileInfo fi) {
    if ((fs.FileMode)(fi.Mode().Perm() & ~((fs.FileMode)384)) == 0) {
        return default;
    }

    var (sys, ok) = fi.Sys()._<ж<syscall.Stat_t>>(ᐧ);
    if (!ok) {
        return ErrSSLKeyUnknownOwnership;
    }

    if (sys.Uid == 0) {
        if ((fs.FileMode)(fi.Mode().Perm() & ~((fs.FileMode)416)) != 0) {
            return ErrSSLKeyHasWorldPermissions;
        }
        return default;
    }

    return ErrSSLKeyHasWorldPermissions;
}

} // end pqutil_package
