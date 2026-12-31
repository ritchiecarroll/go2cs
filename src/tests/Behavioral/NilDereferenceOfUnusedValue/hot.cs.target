namespace go;

using time = time_package;

partial class main_package {

internal static void hotEmpty(ref node n) {
    switch (builtin.nonnil(ref n).v) {
}

    steps++;
}

internal static void hotMethod⁔(/*this*/ ref node n) {
    switch (builtin.nonnil(ref n).w) {
}

    steps++;
}

internal static void hot() {
    var n = Ꮡ(new node(v: 1, w: 2));
    for (nint i = 0; i < 20; i++) {
        for (nint j = 0; j < 20000; j++) {
            hotEmpty(ref (n).DerefOrNull());
            n.hotMethod();
        }
        time.Sleep(20 * time.Millisecond);
    }
    @try("hot empty", [GoFunc("hot.func1")] () => {
        hotEmpty(ref ((ж<node>)default).DerefOrNull());
    });
    @try("hot method", [GoFunc("hot.func2")] () => {
        (((ж<node>)nil)).hotMethod();
    });
}

} // end main_package
