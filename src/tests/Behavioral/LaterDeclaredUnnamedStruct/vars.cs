namespace go;

using lib = LaterDeclaredUnnamedStruct.lib_package;
using LaterDeclaredUnnamedStruct;

partial class main_package {

partial interface namer {
    @string Name();
}

partial interface sizer {
    nint Size();
}

partial interface both :
    namer,
    sizer
{
}


partial struct nopᴛ1 /*dyn*/ {
    /*embed*/ internal namer namer;
    /*embed*/ internal sizer sizer;
}
internal static readonly ж<nopᴛ1> Ꮡnop = new StaticBox<nopᴛ1>(new nopᴛ1(new item(1), new item(2)));
internal static ref nopᴛ1 nop => ref ((StaticBox<nopᴛ1>)Ꮡnop).ValueSlot;

internal static readonly ж<nopᴛ1> Ꮡlate = new StaticBox<nopᴛ1>(new nopᴛ1(new item(10), new item(11)));
internal static ref nopᴛ1 late => ref ((StaticBox<nopᴛ1>)Ꮡlate).ValueSlot;


partial struct tickᴛ1 /*dyn*/ {
    /*embed*/ internal ж<counter> counter;
}
internal static tickᴛ1 tick = new tickᴛ1(Ꮡ(new counter()));


partial struct farᴛ1 /*dyn*/ {
    /*embed*/ public LaterDeclaredUnnamedStruct.lib_package.Namer Namer;
    /*embed*/ public LaterDeclaredUnnamedStruct.lib_package.Sizer Sizer;
    internal nint id;
}
[GoLazy] partial class lazyᴛfar { internal static farᴛ1 far = new farᴛ1(new lib.Item(N: 7), new lib.Item(N: 8), 9); }

} // end main_package
