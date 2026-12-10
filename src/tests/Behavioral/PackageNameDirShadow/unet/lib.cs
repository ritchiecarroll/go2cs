namespace go.pkgdirshadow.unet;

using net = net_package;

partial class net_package {

public static net.IP Loopback() {
    return net.IPv4(127, 0, 0, 1);
}

public static @string Describe(net.IP ip) {
    if (ip.IsLoopback()) {
        return ip.String() + " is loopback"u8;
    }

    return ip.String() + " is not loopback"u8;
}

} // end net_package
