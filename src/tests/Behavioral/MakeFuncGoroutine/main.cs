namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using time = time_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial void main() {
    var c = new channel<nint>(0);

    var cʗ1 = c;
    var send = reflect.MakeFunc(reflect.TypeFor<Action>(), [GoFunc("main.func1")] (slice<reflect.Value> _) => {
        cʗ1.ᐸꟷ(1);
        return default;
    }).Interface()._ᶠ<Action>();

    var sendʗ1 = send;
    goǃ(sendʗ1);
    time.Sleep(10 * time.Millisecond);
    fmt.Println(ᐸꟷ(c));

    var cʗ2 = c;
    var add = reflect.MakeFunc(reflect.TypeFor<Action<nint, nint>>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] (slice<reflect.Value> args) => {
        var argsʗ1 = args;
        var cʗ3 = cʗ2;
        goǃ([GoFunc("main.func2.1")] () => {
            time.Sleep(10 * time.Millisecond);
            var evalᴛ1 = argsʗ1[0].Int();
            var evalᴛ2 = argsʗ1[1].Int();
            cʗ3.ᐸꟷ((nint)(evalᴛ1 + evalᴛ2));
        });
        return default;
    }).Interface()._ᶠ<Action<nint, nint>>();

    var addʗ1 = add;
    goǃ(addʗ1, (nint)2, (nint)3);
    fmt.Println(ᐸꟷ(c));

    ref var wait = ref heap(new Δsync.WaitGroup(), out var Ꮡwait);
    Ꮡwait.Add(1);
    var sendʗ2 = send;
    goǃ([GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwait.Done, ref ᒐ);
        var sendʗ3 = sendʗ2;
        defer(sendʗ3, ref ᒐ);
        time.Sleep(10 * time.Millisecond);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    fmt.Println(ᐸꟷ(c));
    Ꮡwait.Wait();
}

} // end main_package
