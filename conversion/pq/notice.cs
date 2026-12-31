namespace go.github.com.lib;

using context = context_package;
using driver = database.sql.driver_package;
using database.sql;

partial class pq_package {

public static Action<ж<Error>> NoticeHandler(driver.Conn c) {
    return c._<ж<conn>>().noticeHandler;
}

public static void SetNoticeHandler(driver.Conn c, Action<ж<Error>> handler) {
    c._<ж<conn>>().noticeHandler = handler;
}

partial struct NoticeHandlerConnector {
    /*embed*/ public database.sql.driver_package.Connector Connector;
    internal Action<ж<Error>> noticeHandler;
}

// Go method set entry for the promoted 'Connector.Driver()' - provided ONLY by the embedded
// interface field in *NoticeHandlerConnector's method set; see the pointer-only satisfaction record.
internal static driver.Driver Driver⁔(/*this*/ NoticeHandlerConnector recvᴛ) => recvᴛ.Connector.Driver();

internal static partial (driver.Conn, error) Connect⁔(/*this*/ ref NoticeHandlerConnector n, context.Context ctx) {
    var (c, err) = n.Connector.Connect(ctx);
    if (err == nil) {
        SetNoticeHandler(c, n.noticeHandler);
    }
    return (c, err);
}

public static Action<ж<Error>> ConnectorNoticeHandler(driver.Connector c) {
    var (cΔ1, ok) = c._<ж<NoticeHandlerConnector>>(ᐧ); if (ok) {
        return cΔ1.noticeHandler;
    }
    return default;
}

public static ж<NoticeHandlerConnector> ConnectorWithNoticeHandler(driver.Connector c, Action<ж<Error>> handler) {
    var (cΔ1, ok) = c._<ж<NoticeHandlerConnector>>(ᐧ); if (ok) {
        cΔ1.noticeHandler = handler;
        return cΔ1;
    }
    return Ꮡ(new NoticeHandlerConnector(Connector: c, noticeHandler: handler));
}

} // end pq_package
