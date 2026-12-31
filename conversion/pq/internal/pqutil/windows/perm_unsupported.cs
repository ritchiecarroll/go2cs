namespace go.github.com.lib.pq.@internal;

using errors = errors_package;

partial class pqutil_package {

public static error ErrSSLKeyUnknownOwnership = errors.New("unused");
public static error ErrSSLKeyHasWorldPermissions = errors.New("unused");

public static error SSLKeyPermissions(@string sslkey) { return default; }

} // end pqutil_package
