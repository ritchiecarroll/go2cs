namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

[MethodImpl(MethodImplOptions.NoInlining)] internal static void initΔ3() {
    var (ready, done, @out) = (new channel<bool>(0), new channel<nint>(0), new channel<@string>(0));

    {
        nint each = default;
        foreach (var (_, vᴛ1) in range(slice<nint>([1, 2]))) {
            each = vᴛ1;

            if (each == 1) {
                var doneʗ1 = done;
                var outʗ1 = @out;
                var readyʗ1 = ready;
                goǃ([GoFunc("init.3.func1")] () => {
                    readyʗ1.ᐸꟷ(true);
                    var evalᴛ1 = ᐸꟷ(doneʗ1);
                    outʗ1.ᐸꟷ(fmt.Sprint(each, " ", evalᴛ1));
                });
                ᐸꟷ(ready);
            } else {
                done.ᐸꟷ(3);
                fmt.Println("one variable for the loop", ᐸꟷ(@out));
            }
        }
    }
}

} // end main_package
