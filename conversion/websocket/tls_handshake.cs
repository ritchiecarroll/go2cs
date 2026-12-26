namespace go.github.com.gorilla;

using context = context_package;
using tls = crypto.tls_package;
using crypto;

partial class websocket_package {

internal static error doHandshake(context.Context ctx, ж<tls.Conn> tlsConn, ref tls.Config cfg) {
    {
        var err = tlsConn.HandshakeContext(ctx); if (err != nil) {
            return err;
        }
    }
    if (!cfg.InsecureSkipVerify) {
        var err = tlsConn.VerifyHostname(cfg.ServerName); if (err != nil) {
            return err;
        }
    }
    return default;
}

} // end websocket_package
