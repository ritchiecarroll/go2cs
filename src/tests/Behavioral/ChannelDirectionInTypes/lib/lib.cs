namespace go.ChannelDirectionInTypes;

partial class lib_package {

[GoType("[]/*<-*/channel<nint>")] partial struct Done;

public static @string Kind(any v) {
    switch (v.type()) {
    case slice<channel<nint>> vΔ1: {
        return "both";
    }
    case {} ΔvΔ1 when ΔvΔ1.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<nint>>))._<slice</*<-*/channel<nint>>>(out var vΔ1): {
        return "receive";
    }
    case {} ΔvΔ1 when ΔvΔ1.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<nint>>))._<slice<channel/*<-*/<nint>>>(out var vΔ1): {
        return "send";
    }
    case Done vΔ1: {
        return "Done";
    }
    case {} ΔvΔ1 when ΔvΔ1.AsGoType(typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))._<map<@string, /*<-*/channel<nint>>>(out var vΔ1): {
        if (vΔ1 == nil) {
            return "nil map";
        }
        return "map";
    }}
    return "other";
}

} // end lib_package
