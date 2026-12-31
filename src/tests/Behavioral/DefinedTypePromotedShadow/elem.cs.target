namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Elem {
    internal nint v;
}

partial struct elemInner {
    internal Elem e;
}

internal static Elem Elem⁔(/*this*/ elemInner i) { return i.e; }

partial struct elemBase {
    /*embed*/ internal elemInner elemInner;
    internal @string tag;
}

partial struct elemDefined /*elemBase*/;

// Go method set entry for 'elemDefined.Elem()', which elemBase promotes from an embedded field; elemDefined is defined over it.
internal static Elem Elem⁔(/*this*/ elemDefined recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<elemDefined, elemBase>(ref recvᴛ).elemInner.Elem();

partial interface elemer {
    Elem Elem();
}

internal static partial void elemShape() {
    elemDefined d = new(nil);
    d.e = new Elem(7);
    d.tag = "t";
    
    var dʗ1 = d;
    var f = [GoWrapper("elemInner.Elem-fm")] () => dʗ1.Elem();
    elemer x = d;
    fmt.Println(d.Elem().v, f().v, x.Elem().v, ((Func<elemDefined, Elem>)(mainᴛelemDefined.Elem))(d).v, d.tag);
}

} // end main_package
