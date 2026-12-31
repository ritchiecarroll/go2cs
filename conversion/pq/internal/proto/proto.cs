namespace go.github.com.lib.pq.@internal;

using fmt = fmt_package;
using strconv = strconv_package;

partial class proto_package {

public static UntypedInt ProtocolVersion30 => /* (3 << 16) | 0 */ 196608;
public static UntypedInt ProtocolVersion32 => /* (3 << 16) | 2 */ 196610;
public static UntypedInt CancelRequestCode => /* (1234 << 16) | 5678 */ 80877102;
public static UntypedInt NegotiateSSLCode => /* (1234 << 16) | 5679 */ 80877103;
public static UntypedInt NegotiateGSSCode => /* (1234 << 16) | 5680 */ 80877104;

public static UntypedInt MaxErrlen => 30_000;

partial struct RequestCode /*num:byte*/;

public static RequestCode Bind => /* RequestCode('B') */ 66;
public static RequestCode Close => /* RequestCode('C') */ 67;
public static RequestCode Describe => /* RequestCode('D') */ 68;
public static RequestCode Execute => /* RequestCode('E') */ 69;
public static RequestCode FunctionCall => /* RequestCode('F') */ 70;
public static RequestCode Flush => /* RequestCode('H') */ 72;
public static RequestCode Parse => /* RequestCode('P') */ 80;
public static RequestCode Query => /* RequestCode('Q') */ 81;
public static RequestCode Sync => /* RequestCode('S') */ 83;
public static RequestCode Terminate => /* RequestCode('X') */ 88;
public static RequestCode CopyFail => /* RequestCode('f') */ 102;
public static RequestCode GSSResponse => /* RequestCode('p') */ 112;
public static RequestCode PasswordMessage => /* RequestCode('p') */ 112;
public static RequestCode SASLInitialResponse => /* RequestCode('p') */ 112;
public static RequestCode SASLResponse => /* RequestCode('p') */ 112;
public static RequestCode CopyDoneRequest => /* RequestCode('c') */ 99;
public static RequestCode CopyDataRequest => /* RequestCode('d') */ 100;

internal static @string String⁔(/*this*/ RequestCode r) {
    var (s, ok) = new map<RequestCode, @string>{
        [Bind] = "Bind",
        [Close] = "Close",
        [Describe] = "Describe",
        [Execute] = "Execute",
        [FunctionCall] = "FunctionCall",
        [Flush] = "Flush",
        [Parse] = "Parse",
        [Query] = "Query",
        [Sync] = "Sync",
        [Terminate] = "Terminate",
        [CopyFail] = "CopyFail",
        [PasswordMessage] = "PasswordMessage",
        [CopyDoneRequest] = "CopyDone",
        [CopyDataRequest] = "CopyData"
    }[r, ꟷ];
    if (!ok) {
        s = "<unknown>";
    }
    @string c = (@string)(byte)r;
    if (r <= 0x1f || r == 0x7f) {
        c = fmt.Sprintf("0x%x"u8, (@string)(byte)r);
    }
    return "("u8 + c + ") "u8 + s;
}

partial struct ResponseCode /*num:byte*/;

public static ResponseCode ParseComplete => /* ResponseCode('1') */ 49;
public static ResponseCode BindComplete => /* ResponseCode('2') */ 50;
public static ResponseCode CloseComplete => /* ResponseCode('3') */ 51;
public static ResponseCode NotificationResponse => /* ResponseCode('A') */ 65;
public static ResponseCode CommandComplete => /* ResponseCode('C') */ 67;
public static ResponseCode DataRow => /* ResponseCode('D') */ 68;
public static ResponseCode ErrorResponse => /* ResponseCode('E') */ 69;
public static ResponseCode CopyInResponse => /* ResponseCode('G') */ 71;
public static ResponseCode CopyOutResponse => /* ResponseCode('H') */ 72;
public static ResponseCode EmptyQueryResponse => /* ResponseCode('I') */ 73;
public static ResponseCode BackendKeyData => /* ResponseCode('K') */ 75;
public static ResponseCode NoticeResponse => /* ResponseCode('N') */ 78;
public static ResponseCode AuthenticationRequest => /* ResponseCode('R') */ 82;
public static ResponseCode ParameterStatus => /* ResponseCode('S') */ 83;
public static ResponseCode RowDescription => /* ResponseCode('T') */ 84;
public static ResponseCode FunctionCallResponse => /* ResponseCode('V') */ 86;
public static ResponseCode CopyBothResponse => /* ResponseCode('W') */ 87;
public static ResponseCode ReadyForQuery => /* ResponseCode('Z') */ 90;
public static ResponseCode NoData => /* ResponseCode('n') */ 110;
public static ResponseCode PortalSuspended => /* ResponseCode('s') */ 115;
public static ResponseCode ParameterDescription => /* ResponseCode('t') */ 116;
public static ResponseCode NegotiateProtocolVersion => /* ResponseCode('v') */ 118;
public static ResponseCode CopyDoneResponse => /* ResponseCode('c') */ 99;
public static ResponseCode CopyDataResponse => /* ResponseCode('d') */ 100;

internal static @string String⁔(/*this*/ ResponseCode r) {
    var (s, ok) = new map<ResponseCode, @string>{
        [ParseComplete] = "ParseComplete",
        [BindComplete] = "BindComplete",
        [CloseComplete] = "CloseComplete",
        [NotificationResponse] = "NotificationResponse",
        [CommandComplete] = "CommandComplete",
        [DataRow] = "DataRow",
        [ErrorResponse] = "ErrorResponse",
        [CopyInResponse] = "CopyInResponse",
        [CopyOutResponse] = "CopyOutResponse",
        [EmptyQueryResponse] = "EmptyQueryResponse",
        [BackendKeyData] = "BackendKeyData",
        [NoticeResponse] = "NoticeResponse",
        [AuthenticationRequest] = "AuthRequest",
        [ParameterStatus] = "ParamStatus",
        [RowDescription] = "RowDescription",
        [FunctionCallResponse] = "FunctionCallResponse",
        [CopyBothResponse] = "CopyBothResponse",
        [ReadyForQuery] = "ReadyForQuery",
        [NoData] = "NoData",
        [PortalSuspended] = "PortalSuspended",
        [ParameterDescription] = "ParamDescription",
        [NegotiateProtocolVersion] = "NegotiateProtocolVersion",
        [CopyDoneResponse] = "CopyDone",
        [CopyDataResponse] = "CopyData"
    }[r, ꟷ];
    if (!ok) {
        s = "<unknown>";
    }
    @string c = (@string)(byte)r;
    if (r <= 0x1f || r == 0x7f) {
        c = fmt.Sprintf("0x%x"u8, (@string)(byte)r);
    }
    return "("u8 + c + ") "u8 + s;
}

partial struct AuthCode /*num:int32*/;

public static AuthCode AuthReqOk => /* AuthCode(0) */ 0;
public static AuthCode AuthReqKrb4 => /* AuthCode(1) */ 1;
public static AuthCode AuthReqKrb5 => /* AuthCode(2) */ 2;
public static AuthCode AuthReqPassword => /* AuthCode(3) */ 3;
public static AuthCode AuthReqCrypt => /* AuthCode(4) */ 4;
public static AuthCode AuthReqMD5 => /* AuthCode(5) */ 5;
internal static AuthCode _ᴛ1ʗ => /* AuthCode(6) */ 6;
public static AuthCode AuthReqGSS => /* AuthCode(7) */ 7;
public static AuthCode AuthReqGSSCont => /* AuthCode(8) */ 8;
public static AuthCode AuthReqSSPI => /* AuthCode(9) */ 9;
public static AuthCode AuthReqSASL => /* AuthCode(10) */ 10;
public static AuthCode AuthReqSASLCont => /* AuthCode(11) */ 11;
public static AuthCode AuthReqSASLFin => /* AuthCode(12) */ 12;

internal static @string String⁔(/*this*/ AuthCode a) {
    var (s, ok) = new map<AuthCode, @string>{
        [AuthReqOk] = "ok",
        [AuthReqKrb4] = "krb4",
        [AuthReqKrb5] = "krb5",
        [AuthReqPassword] = "password",
        [AuthReqCrypt] = "crypt",
        [AuthReqMD5] = "md5",
        [AuthReqGSS] = "GDD",
        [AuthReqGSSCont] = "GSSCont",
        [AuthReqSSPI] = "SSPI",
        [AuthReqSASL] = "SASL",
        [AuthReqSASLCont] = "SASLCont",
        [AuthReqSASLFin] = "SASLFin"
    }[a, ꟷ];
    if (!ok) {
        s = "<unknown>";
    }
    return s + " ("u8 + strconv.Itoa((nint)a) + ")"u8;
}

} // end proto_package
