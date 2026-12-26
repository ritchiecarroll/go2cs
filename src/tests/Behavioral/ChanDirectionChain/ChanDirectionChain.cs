namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

internal partial struct main_i /*dyn*/ {
    internal channel/*<-*/</*<-*/channel<nint>> x = channel/*<-*/</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null));
}

internal static partial void main() {
    var intT = reflect.TypeOf((nint)0);

    var both = reflect.ChanOf(reflect.BothDir, intT);
    var recv = reflect.ChanOf(reflect.RecvDir, intT);
    var send = reflect.ChanOf(reflect.SendDir, intT);

    fmt.Println("1 chan chan int    :", reflect.ChanOf(reflect.BothDir, both).String());
    fmt.Println("2 chan<- chan int  :", reflect.ChanOf(reflect.SendDir, both).String());
    fmt.Println("3 chan (<-chan int):", reflect.ChanOf(reflect.BothDir, recv).String());
    fmt.Println("4 chan chan<- int  :", reflect.ChanOf(reflect.BothDir, send).String());
    fmt.Println("5 <-chan chan int  :", reflect.ChanOf(reflect.RecvDir, both).String());
    fmt.Println("6 chan<- <-chan int:", reflect.ChanOf(reflect.SendDir, recv).String());
    fmt.Println("7 <-chan <-chan int:", reflect.ChanOf(reflect.RecvDir, recv).String());

    fmt.Println("elem of chan (<-chan int):", reflect.ChanOf(reflect.BothDir, recv).Elem().String());
    fmt.Println("elem dir                 :", reflect.ChanOf(reflect.BothDir, recv).Elem().ChanDir());

    channel<nint> nilChan = default;
    fmt.Println("identity ChanOf(Both,int) == TypeOf((chan int)(nil)):",
        AreEqual(reflect.ChanOf(reflect.BothDir, intT), reflect.TypeOf(nilChan)));

    channel<channel<nint>> nilNested = default;
    fmt.Println("identity ChanOf(Both,chan int) == TypeOf((chan chan int)(nil)):",
        AreEqual(reflect.ChanOf(reflect.BothDir, both), reflect.TypeOf(nilNested)));

    channel/*<-*/<channel<nint>> vLeft = channel/*<-*/<channel<nint>>.SendOnly;
    channel</*<-*/channel<nint>> vRight = channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    fmt.Println("value zero-var chan<- chan int   :", reflect.TypeOf(vLeft.AsSendOnly()).String());
    fmt.Println("value zero-var chan (<-chan int) :", reflect.TypeOf(vRight.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).String());
    fmt.Println("value == constructed, left       :", AreEqual(reflect.TypeOf(vLeft.AsSendOnly()), reflect.ChanOf(reflect.SendDir, both)));
    fmt.Println("value == constructed, right      :", AreEqual(reflect.TypeOf(vRight.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), reflect.ChanOf(reflect.BothDir, recv)));
    var mk = new channel<channel/*<-*/<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Send }, null));
    fmt.Println("value make chan chan<- int       :", reflect.TypeOf(mk.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Send }, null))).String());
    var nc = channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    fmt.Println("value nil-conv chan (<-chan int) :", reflect.TypeOf(nc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).String());
    fmt.Println("value field chan<- <-chan int    :", reflect.TypeOf(new main_i()).Field(0).Type.String());
    var p = Ꮡ(channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)));
    fmt.Println("value new(chan (<-chan int)).Elem:", reflect.TypeOf(p.OrTypedNil()).Elem().String());

    var ca = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 }));
    fmt.Println("value make chan [3]int           :", reflect.TypeOf(ca.WithCargo(ChanCargo.Of(null, new nint[] { 3 }))).String(), reflect.TypeOf(ca.WithCargo(ChanCargo.Of(null, new nint[] { 3 }))).Elem().Len());
    channel/*<-*/<array<array<byte>>> cb = channel/*<-*/<array<array<byte>>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2, 4 }));
    fmt.Println("value zero-var chan<- [2][4]byte :", reflect.TypeOf(cb.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2, 4 }))).String(), reflect.TypeOf(cb.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2, 4 }))).Elem().Len(), reflect.TypeOf(cb.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2, 4 }))).Elem().Elem().Len());
    var na = channel<array<nint>>.Nil(ChanCargo.Of(null, new nint[] { 5 }));
    fmt.Println("value nil-conv chan [5]int       :", reflect.TypeOf(na.WithCargo(ChanCargo.Of(null, new nint[] { 5 }))).String(), reflect.TypeOf(na.WithCargo(ChanCargo.Of(null, new nint[] { 5 }))).Elem().Len());

    var c3 = reflect.TypeOf(new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 })));
    fmt.Println("assignable chan [3]int -> chan [4]int:", c3.AssignableTo(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(4, intT))));
    fmt.Println("assignable chan [3]int -> chan [3]int:", c3.AssignableTo(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(3, intT))));
    fmt.Println("convertible chan [3]int -> chan [4]int:", c3.ConvertibleTo(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(4, intT))));

    fmt.Printf("zero new(cargoHolder).x          : %T\n"u8, (@new<cargoHolder>().x).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)));
    fmt.Printf("zero generic new(T).x            : %T\n"u8, (newOf<cargoHolder>().x).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)));
    fmt.Printf("zero generic var z T, z.x        : %T\n"u8, (zeroOf<cargoHolder>().x).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)));
    fmt.Printf("literal cargoHolder{}.x          : %T\n"u8, (new cargoHolder().x).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)));
    fmt.Printf("literal cargoHolder{x: nil}.x    : %T\n"u8, (new cargoHolder(x: default).x).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)));
}

partial struct cargoHolder {
    internal channel/*<-*/</*<-*/channel<@string>> x = channel/*<-*/</*<-*/channel<@string>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null));
}

internal static ж<T> newOf<T>() { return @new<T>(); }

internal static T zeroOf<T>() {
    T z = builtin.GoZero<T>();
    return z;
}

} // end main_package
