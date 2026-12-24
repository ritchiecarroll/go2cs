namespace go.BoxedForeignDefinedEmbed;

partial class lib_package {

partial struct Base {
    public @string Name;
}

partial struct Def /*Base*/;

partial struct DefDef /*Def*/;

partial struct Mid {
    /*embed*/ public Def Def;
}

partial struct In {
    public @string Tag;
}

partial struct Wrap {
    /*embed*/ public In In;
}

partial struct DefWrap /*Wrap*/;

partial struct Gen<T> {
    public T Item;
}

partial struct DefGen /*Gen<@string>*/;

partial struct far1 {
    /*embed*/ public Base Base;
}
partial struct far2 {
    /*embed*/ internal far1 far1;
}
partial struct Far {
    /*embed*/ internal far2 far2;
}

} // end lib_package
