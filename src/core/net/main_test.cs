// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using flag = flag_package;
using fmt = fmt_package;
using socktest = net.@internal.socktest_package;
using Δos = os_package;
using Δruntime = runtime_package;
using slices = slices_package;
using strings = strings_package;
using Δsync = sync_package;
using testing = testing_package;
using time = time_package;
using iter = iter_package;
using net.@internal;
using static go.net_package;
using syscall = syscall_package;
using Δio = io_package;

partial class net_internal_test_package {

internal static readonly ж<socktest.Switch> Ꮡsw = new StaticBox<socktest.Switch>(default(socktest.Switch));
internal static ref socktest.Switch sw => ref ((StaticBox<socktest.Switch>)Ꮡsw).ValueSlot;

// uninstallTestHooks runs just before a run of benchmarks.
internal static readonly ж<Δsync.Once> ᏑtestHookUninstaller = new StaticBox<Δsync.Once>(default(Δsync.Once));
internal static ref Δsync.Once testHookUninstaller => ref ((StaticBox<Δsync.Once>)ᏑtestHookUninstaller).ValueSlot;

internal static ж<bool> testTCPBig = flag.Bool("tcpbig", false, "whether to test massive size of data per read or write call on TCP connection");

internal static ж<bool> testDNSFlood = flag.Bool("dnsflood", false, "whether to test DNS query flooding");

// If external IPv4 connectivity exists, we can try dialing
// non-node/interface local scope IPv4 addresses.
// On Windows, Lookup APIs may not return IPv4-related
// resource records when a node has no external IPv4
// connectivity.
internal static ж<bool> testIPv4 = flag.Bool("ipv4", true, "assume external IPv4 connectivity exists");

// If external IPv6 connectivity exists, we can try dialing
// non-node/interface local scope IPv6 addresses.
// On Windows, Lookup APIs may not return IPv6-related
// resource records when a node has no external IPv6
// connectivity.
internal static ж<bool> testIPv6 = flag.Bool("ipv6", false, "assume external IPv6 connectivity exists");

public static void TestMain(ж<testing.M> m) {
    setupTestData();
    installTestHooks();

    nint st = m.Run();

    ᏑtestHookUninstaller.Do(uninstallTestHooks);
    if (testing.Verbose()) {
        printRunningGoroutines();
        printInflightSockets();
        printSocketStats();
    }
    forceCloseSockets();
    Δos.Exit(st);
}

// mustSetDeadline calls the bound method m to set a deadline on a Conn.
// If the call fails, mustSetDeadline skips t if the current GOOS is believed
// not to support deadlines, or fails the test otherwise.
internal static void mustSetDeadline(testing.TB t, Func<time.Time, error> m, time.Duration d) {
    var err = m(time.Now().Add(d));
    if (err != nil) {
        t.Helper();
        if (Δruntime.GOOS == "plan9"u8) {
            t.Skipf("skipping: %s does not support deadlines", Δruntime.GOOS);
        }
        t.Fatal(err);
    }
}

internal partial struct ipv6LinkLocalUnicastTest {
    internal @string network, address;
    internal bool nameLookup;
}

internal static slice<ipv6LinkLocalUnicastTest> ipv6LinkLocalUnicastTCPTests;
internal static slice<ipv6LinkLocalUnicastTest> ipv6LinkLocalUnicastUDPTests;

internal static void setupTestData() {
    if (supportsIPv4()) {
        var evalᴛ1 = IPv4(127, 0, 0, 1);
        var evalᴛ2 = IPv4(127, 0, 0, 1);
        resolveTCPAddrTests = appendꓸꓸꓸ(resolveTCPAddrTests, slice<resolveTCPAddrTest>([
            new("tcp", "localhost:1", Ꮡ(new TCPAddr(IP: evalᴛ1, Port: 1)), default),
            new("tcp4", "localhost:2", Ꮡ(new TCPAddr(IP: evalᴛ2, Port: 2)), default)
        ]));
        var evalᴛ3 = IPv4(127, 0, 0, 1);
        var evalᴛ4 = IPv4(127, 0, 0, 1);
        resolveUDPAddrTests = appendꓸꓸꓸ(resolveUDPAddrTests, slice<resolveUDPAddrTest>([
            new("udp", "localhost:1", Ꮡ(new UDPAddr(IP: evalᴛ3, Port: 1)), default),
            new("udp4", "localhost:2", Ꮡ(new UDPAddr(IP: evalᴛ4, Port: 2)), default)
        ]));
        var evalᴛ5 = IPv4(127, 0, 0, 1);
        var evalᴛ6 = IPv4(127, 0, 0, 1);
        resolveIPAddrTests = appendꓸꓸꓸ(resolveIPAddrTests, slice<resolveIPAddrTest>([
            new("ip", "localhost", Ꮡ(new IPAddr(IP: evalᴛ5)), default),
            new("ip4", "localhost", Ꮡ(new IPAddr(IP: evalᴛ6)), default)
        ]));
    }

    if (supportsIPv6()) {
        resolveTCPAddrTests = append(resolveTCPAddrTests, new resolveTCPAddrTest("tcp6", "localhost:3", Ꮡ(new TCPAddr(IP: IPv6loopback, Port: 3)), default));
        resolveUDPAddrTests = append(resolveUDPAddrTests, new resolveUDPAddrTest("udp6", "localhost:3", Ꮡ(new UDPAddr(IP: IPv6loopback, Port: 3)), default));
        resolveIPAddrTests = append(resolveIPAddrTests, new resolveIPAddrTest("ip6", "localhost", Ꮡ(new IPAddr(IP: IPv6loopback)), default));

        // Issue 20911: don't return IPv4 addresses for
        // Resolve*Addr calls of the IPv6 unspecified address.
        resolveTCPAddrTests = append(resolveTCPAddrTests, new resolveTCPAddrTest("tcp", "[::]:4", Ꮡ(new TCPAddr(IP: IPv6unspecified, Port: 4)), default));
        resolveUDPAddrTests = append(resolveUDPAddrTests, new resolveUDPAddrTest("udp", "[::]:4", Ꮡ(new UDPAddr(IP: IPv6unspecified, Port: 4)), default));
        resolveIPAddrTests = append(resolveIPAddrTests, new resolveIPAddrTest("ip", "::", Ꮡ(new IPAddr(IP: IPv6unspecified)), default));
    }

    var ifi = loopbackInterface();
    if (ifi != nil) {
        ref var index = ref heap<@string>(fmt.Sprintf("%v"u8, ifi.Index), out var Ꮡindex);
        var evalᴛ7 = ParseIP(fe801ˢ);
        var evalᴛ8 = zoneCache.name(ifi.Index);
        var evalᴛ9 = ParseIP(fe801ˢ);
        resolveTCPAddrTests = appendꓸꓸꓸ(resolveTCPAddrTests, slice<resolveTCPAddrTest>([
            new("tcp6", "[fe80::1%"u8 + ifi.Name + "]:1"u8, Ꮡ(new TCPAddr(IP: evalᴛ7, Port: 1, Zone: evalᴛ8)), default),
            new("tcp6", "[fe80::1%"u8 + index + "]:2"u8, Ꮡ(new TCPAddr(IP: evalᴛ9, Port: 2, Zone: index)), default)
        ]));
        var evalᴛ10 = ParseIP(fe801ˢ);
        var evalᴛ11 = zoneCache.name(ifi.Index);
        var evalᴛ12 = ParseIP(fe801ˢ);
        resolveUDPAddrTests = appendꓸꓸꓸ(resolveUDPAddrTests, slice<resolveUDPAddrTest>([
            new("udp6", "[fe80::1%"u8 + ifi.Name + "]:1"u8, Ꮡ(new UDPAddr(IP: evalᴛ10, Port: 1, Zone: evalᴛ11)), default),
            new("udp6", "[fe80::1%"u8 + index + "]:2"u8, Ꮡ(new UDPAddr(IP: evalᴛ12, Port: 2, Zone: index)), default)
        ]));
        var evalᴛ13 = ParseIP(fe801ˢ);
        var evalᴛ14 = zoneCache.name(ifi.Index);
        var evalᴛ15 = ParseIP(fe801ˢ);
        resolveIPAddrTests = appendꓸꓸꓸ(resolveIPAddrTests, slice<resolveIPAddrTest>([
            new("ip6", "fe80::1%"u8 + ifi.Name, Ꮡ(new IPAddr(IP: evalᴛ13, Zone: evalᴛ14)), default),
            new("ip6", "fe80::1%"u8 + index, Ꮡ(new IPAddr(IP: evalᴛ15, Zone: index)), default)
        ]));
    }

    @string addr = ipv6LinkLocalUnicastAddr(ifi);
    if (addr != ""u8) {
        if (Δruntime.GOOS != "dragonfly"u8) {
            ipv6LinkLocalUnicastTCPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastTCPTests, slice<ipv6LinkLocalUnicastTest>([
                new("tcp", "["u8 + addr + "%"u8 + ifi.Name + "]:0"u8, false)
            ]));
            ipv6LinkLocalUnicastUDPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastUDPTests, slice<ipv6LinkLocalUnicastTest>([
                new("udp", "["u8 + addr + "%"u8 + ifi.Name + "]:0"u8, false)
            ]));
        }
        ipv6LinkLocalUnicastTCPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastTCPTests, slice<ipv6LinkLocalUnicastTest>([
            new("tcp6", "["u8 + addr + "%"u8 + ifi.Name + "]:0"u8, false)
        ]));
        ipv6LinkLocalUnicastUDPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastUDPTests, slice<ipv6LinkLocalUnicastTest>([
            new("udp6", "["u8 + addr + "%"u8 + ifi.Name + "]:0"u8, false)
        ]));
        var exprᴛ1 = Δruntime.GOOS;
        switch (ᐧ) {
        case {} when exprᴛ1 == "darwin"u8 || exprᴛ1 == "ios"u8 || exprᴛ1 == "dragonfly"u8 || exprᴛ1 == "freebsd"u8 || exprᴛ1 == "openbsd"u8 || exprᴛ1 == "netbsd"u8: {
            ipv6LinkLocalUnicastTCPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastTCPTests, slice<ipv6LinkLocalUnicastTest>([
                new("tcp", "[localhost%"u8 + ifi.Name + "]:0"u8, true),
                new("tcp6", "[localhost%"u8 + ifi.Name + "]:0"u8, true)
            ]));
            ipv6LinkLocalUnicastUDPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastUDPTests, slice<ipv6LinkLocalUnicastTest>([
                new("udp", "[localhost%"u8 + ifi.Name + "]:0"u8, true),
                new("udp6", "[localhost%"u8 + ifi.Name + "]:0"u8, true)
            ]));
            break;
        }
        case {} when exprᴛ1 == "linux"u8: {
            ipv6LinkLocalUnicastTCPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastTCPTests, slice<ipv6LinkLocalUnicastTest>([
                new("tcp", "[ip6-localhost%"u8 + ifi.Name + "]:0"u8, true),
                new("tcp6", "[ip6-localhost%"u8 + ifi.Name + "]:0"u8, true)
            ]));
            ipv6LinkLocalUnicastUDPTests = appendꓸꓸꓸ(ipv6LinkLocalUnicastUDPTests, slice<ipv6LinkLocalUnicastTest>([
                new("udp", "[ip6-localhost%"u8 + ifi.Name + "]:0"u8, true),
                new("udp6", "[ip6-localhost%"u8 + ifi.Name + "]:0"u8, true)
            ]));
            break;
        }}
    }
}

internal static void printRunningGoroutines() {
    var gss = runningGoroutines();
    if (len(gss) == 0) {
        return;
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "Running goroutines:\n"u8);
    foreach (var (_, gs) in range(gss)) {
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "%v\n"u8, gs);
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "\n"u8);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string createdByNetˢ => ref createdByNetˢᵇ;
private static readonly @string createdByNetˢᵇ = "created by net"u8;

// runningGoroutines returns a list of remaining goroutines.
internal static partial slice<@string> runningGoroutines() {
    ref var gss = ref heap<slice<@string>>(out var Ꮡgss);
    var b = new slice<byte>((2 << 20));
    b = b.slice(0, Δruntime.Stack(b, true));
    // for s := range strings.SplitSeq(string(b), "\n\n")
    var seqᴛ1 = strings.SplitSeq((@string)b, "\n\n");
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("runningGoroutines-range1")] (@string s) => {
        rangeᴛ1.Enter();
        var (_, stack, _) = strings.Cut(s, "\n");
        stack = strings.TrimSpace(stack);
        if (!strings.Contains(stack, createdByNetˢ)) {
            return rangeᴛ1.Continue();
        }
        Ꮡgss.ValueSlot = append(Ꮡgss.ValueSlot, stack);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    slices.Sort<slice<@string>, @string>(gss);
    return gss;
}

internal static void printInflightSockets() {
    var sos = Ꮡsw.Sockets();
    if (len(sos) == 0) {
        return;
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "Inflight sockets:\n"u8);
    foreach (var (s, so) in sos) {
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "%v: %v\n"u8, s, so);
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "\n"u8);
}

internal static void printSocketStats() {
    var sts = Ꮡsw.Stats();
    if (len(sts) == 0) {
        return;
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "Socket statistical information:\n"u8);
    foreach (var (_, st) in range(sts)) {
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "%v\n"u8, st);
    }
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "\n"u8);
}

} // end net_internal_test_package
