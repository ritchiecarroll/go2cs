namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

internal static partial @string describe(any v) {
    var t = reflect.TypeOf(v);
    return fmt.Sprintf("%T %v"u8, v, t.ChanDir());
}

internal static void main() {
    var c = new channel<nint>(4);
    var r = (/*<-*/channel<nint>)(c);
    var s = (channel/*<-*/<nint>)(c);

    fmt.Printf("%T %T %T\n"u8, c, r, s);
    fmt.Println(reflect.TypeOf(r).ChanDir(), reflect.TypeOf(s).ChanDir(), reflect.TypeOf(c).ChanDir());

    fmt.Println(describe((/*<-*/channel<nint>)(c)), "|", describe((channel/*<-*/<nint>)(c)), "|", describe(c));

    var bidiT = reflect.TypeOf(c);
    fmt.Println("assignable r->bidi:", reflect.TypeOf(r).AssignableTo(bidiT), "bidi->r:", bidiT.AssignableTo(reflect.TypeOf(r)));
    fmt.Println("assignable s->r:", reflect.TypeOf(s).AssignableTo(reflect.TypeOf(r)));

    ref var dst = ref heap<channel<nint>>(out var Ꮡdst);
    var rʗ1 = r;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("set recv into bidi panics:", recover() != nil);
        }, ref ᒐ);
        reflect.ValueOf(Ꮡdst).Elem().Set(reflect.ValueOf(rʗ1));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var cv = reflect.ValueOf(c).Convert(reflect.TypeOf(r));
    fmt.Println("convert:", cv.Type(), cv.Type().ChanDir());

    s.ᐸꟷ(7);
    fmt.Println("recv:", ᐸꟷ(r), "same channel:", reflect.ValueOf(r).Pointer() == reflect.ValueOf(c).Pointer());
}

} // end main_package
