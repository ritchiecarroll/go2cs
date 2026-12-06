namespace go.TransitiveAliasCapture;

using osexec = os.exec_package;
using osuser = os.user_package;
using exec = os.exec_package;
using os = os_package;
using user = os.user_package;

partial class lib_package {

partial struct Account {
    /*embed*/ public ж<go.os.user_package.Group> Group;
}

partial struct Profile {
    /*embed*/ public go.os.user_package.Group Group;
}

internal static T id<T>(T x) {
    x = x.ΔCopy();

    return x;
}

public static (@string, @string, bool) Probe() {
    var a = new Account(Ꮡ(new osuser.Group(Name: "gophers")));
    var p = new Profile(new osuser.Group(Gid: "42"));
    var c = Ꮡ(new osexec.Cmd());
    var s = id(c.ProcessState);
    return (a.Name, p.Gid, s == nil);
}

} // end lib_package
