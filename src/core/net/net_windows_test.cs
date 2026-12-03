// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using fmt = fmt_package;
using testenv = @internal.testenv_package;
using Δio = io_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using slices = slices_package;
using strings = strings_package;
using syscall = syscall_package;
using testing = testing_package;
using time = time_package;
using @internal;
using go.os;
using iter = iter_package;
using static go.net_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class net_internal_test_package {

internal static (syscall.Errno, bool) toErrno(error err) {
    var (operr, ok) = err._<ж<global::go.net_package.OpError>>(ᐧ);
    if (!ok) {
        return (0, false);
    }
    (var syserr, ok) = operr.Err._<ж<Δos.SyscallError>>(ᐧ);
    if (!ok) {
        return (0, false);
    }
    (var errno, ok) = syserr.Err._<syscall.Errno>(ᐧ);
    if (!ok) {
        return (0, false);
    }
    return (errno, true);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string gotestDialAddrˢ => ref gotestDialAddrˢᵇ;
private static readonly @string gotestDialAddrˢᵇ = "GOTEST_DIAL_ADDR"u8;
internal static ref readonly @string testRunˢ => ref testRunˢᵇ;
private static readonly @string testRunˢᵇ = "-test.run=^TestAcceptIgnoreSomeErrors$"u8;
internal static ref readonly @string abcˢ => ref abcˢᵇ;
private static readonly @string abcˢᵇ = "abc"u8;

// TestAcceptIgnoreSomeErrors tests that windows TCPListener.AcceptTCP
// handles broken connections. It verifies that broken connections do
// not affect future connections.
public static partial void TestAcceptIgnoreSomeErrors(ж<testing.T> t) { GoFrame ᒐ = default; try {
    [GoFunc("TestAcceptIgnoreSomeErrors.func1")] (@string, error) recv(global::go.net_package.Listener lnΔ1, bool ignoreSomeReadErrors) { GoFrame ᒐ = default; try {
        var (c, errΔ1) = lnΔ1.Accept();
        if (errΔ1 != nil) {
            // Display windows errno in error message.
            var (errnoΔ1, okΔ1) = toErrno(errΔ1);
            if (!okΔ1) {
                return ("", errΔ1);
            }
            return ("", fmt.Errorf("%v (windows errno=%d)"u8, errΔ1, errnoΔ1));
        }
        var cʗ1 = c;
        defer(() => cʗ1.Close(), ref ᒐ);

        var b = new slice<byte>(100);
        (var n, errΔ1) = c.Read(b);
        if (errΔ1 == nil || AreEqual(errΔ1, Δio.EOF)) {
            return ((@string)(b.slice(0, n)), default);
        }
        var (errno, ok) = toErrno(errΔ1);
        if (ok && ignoreSomeReadErrors && (errno == syscall.ERROR_NETNAME_DELETED || errno == syscall.WSAECONNRESET)) {
            return ("", default);
        }
        return ("", errΔ1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

    [GoFunc("TestAcceptIgnoreSomeErrors.func2")] error send(@string addr, @string data) { GoFrame ᒐ = default; try {
        var (c, errΔ2) = Dial(tcpˢ, addr);
        if (errΔ2 != nil) {
            return errΔ2;
        }
        var cʗ2 = c;
        defer(() => cʗ2.Close(), ref ᒐ);

        var b = slice<byte>(data);
        (var n, errΔ2) = c.Write(b);
        if (errΔ2 != nil) {
            return errΔ2;
        }
        if (n != len(b)) {
            return fmt.Errorf(@"Only %d chars of string ""%s"" sent"u8, n, data);
        }
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

    @string envaddr = Δos.Getenv(gotestDialAddrˢ); if (envaddr != ""u8) {
        // In child process.
        var (c, errΔ3) = Dial(tcpˢ, envaddr);
        if (errΔ3 != nil) {
            t.Fatal(errΔ3);
        }
        fmt.Printf("sleeping\n"u8);
        time.Sleep(time.Minute); // process will be killed here
        c.Close();
    }

    var (ln, err) = Listen(tcpˢ, "127.0.0.1:0");
    if (err != nil) {
        t.Fatal(err);
    }
    var lnʗ1 = ln;
    defer(() => lnʗ1.Close(), ref ᒐ);

    // Start child process that connects to our listener.
    var cmd = exec.Command(testenv.Executable(new net_test_package.testing_TжTB(t)), testRunˢ);
    cmd.Env = append(Δos.Environ(), "GOTEST_DIAL_ADDR="u8 + ln.Addr().String());
    (var stdout, err) = cmd.StdoutPipe();
    if (err != nil) {
        t.Fatalf("cmd.StdoutPipe failed: %v", err);
    }
    err = cmd.Start();
    if (err != nil) {
        t.Fatalf("cmd.Start failed: %v\n", err);
    }
    var outReader = bufio.NewReader(stdout);
    for (;;) {
        var (sΔ1, errΔ4) = outReader.ReadString((byte)'\n');
        if (errΔ4 != nil) {
            t.Fatalf("reading stdout failed: %v", errΔ4);
        }
        if (sΔ1 == "sleeping\n"u8) {
            break;
        }
    }
    var cmdʗ1 = cmd;
    defer(() => cmdʗ1.Wait(), ref ᒐ); // ignore error - we know it is getting killed

    time.Duration alittle = /* 100 * time.Millisecond */ 100000000;
    time.Sleep(alittle);
    cmd.Process.Kill(); // the only way to trigger the errors
    time.Sleep(alittle);

    // Send second connection data (with delay in a separate goroutine).
    var result = new channel<error>(0);
    var lnʗ2 = ln;
    var resultʗ1 = result;
    var sendʗ1 = send;
    goǃ([GoFunc("TestAcceptIgnoreSomeErrors.func3")] () => {
        time.Sleep(alittle);
        var errΔ5 = sendʗ1(lnʗ2.Addr().String(), abcˢ);
        if (errΔ5 != nil) {
            resultʗ1.ᐸꟷ(errΔ5);
        }
        resultʗ1.ᐸꟷ(default);
    });
    var resultʗ2 = result;
    defer([GoFunc("TestAcceptIgnoreSomeErrors.func4")] () => {
        var errΔ6 = ᐸꟷ(resultʗ2);
        if (errΔ6 != nil) {
            t.Fatalf("send failed: %v", errΔ6);
        }
    }, ref ᒐ);

    // Receive first or second connection.
    (var s, err) = recv(ln, true);
    if (err != nil) {
        t.Fatalf("recv failed: %v", err);
    }
    switch (ᐧ) {
    case {} when s == ""u8: {
        // First connection data is received, let's get second connection data.
        break;
    }
    case {} when s == "abc"u8: {
        // First connection is lost forever, but that is ok.
        return;
    }
    default: {
        t.Fatalf(@"""%s"" received from recv, but """" or ""abc"" expected", s);
        break;
    }}

    // Get second connection data.
    (s, err) = recv(ln, false);
    if (err != nil) {
        t.Fatalf("recv failed: %v", err);
    }
    if (s != "abc"u8) {
        t.Fatalf(@"""%s"" received from recv, but ""abc"" expected", s);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string netcmdˢ => ref netcmdˢᵇ;
private static readonly @string netcmdˢᵇ = "netcmd"u8;
internal static ref readonly @string powershellˢ => ref powershellˢᵇ;
private static readonly @string powershellˢᵇ = "powershell"u8;
internal static ref readonly @string commandˢ => ref commandˢᵇ;
private static readonly @string commandˢᵇ = "-Command"u8;

internal static (slice<byte>, error) runCmd(params ꓸꓸꓸstring argsʗp) { GoFrame ᒐ = default; try {
    var args = argsʗp.slice();

    [GoFunc("runCmd.func1")] slice<byte> removeUTF8BOM(slice<byte> b) {
        if (len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF) {
            return b[3..];
        }
        return b;
    }
    var (f, err) = Δos.CreateTemp(""u8, netcmdˢ);
    if (err != nil) {
        return (default, err);
    }
    f.Close();
    defer(Δos.Remove, f.Name(), ref ᒐ);
    @string cmd = fmt.Sprintf(@"%s | Out-File ""%s"" -encoding UTF8"u8, strings.Join(args, " "), f.Name());
    (var @out, err) = exec.Command(powershellˢ, commandˢ, cmd).CombinedOutput();
    if (err != nil) {
        if (len(@out) != 0) {
            var evalᴛ1 = removeUTF8BOM(@out);
            return (default, fmt.Errorf("%s failed: %v: %q"u8, args[0], err, (@string)evalᴛ1));
        }
        error err2 = default;
        (@out, err2) = Δos.ReadFile(f.Name());
        if (err2 != nil) {
            return (default, err2);
        }
        if (len(@out) != 0) {
            var evalᴛ2 = removeUTF8BOM(@out);
            return (default, fmt.Errorf("%s failed: %v: %q"u8, args[0], err, (@string)evalᴛ2));
        }
        return (default, fmt.Errorf("%s failed: %v"u8, args[0], err));
    }
    (@out, err) = Δos.ReadFile(f.Name());
    if (err != nil) {
        return (default, err);
    }
    return (removeUTF8BOM(@out), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string netshˢ => ref netshˢᵇ;
private static readonly @string netshˢᵇ = "netsh"u8;
internal static ref readonly @string helpˢ => ref helpˢᵇ;
private static readonly @string helpˢᵇ = "help"u8;

internal static void checkNetsh(ж<testing.T> t) {
    if (testenv.Builder() == "windows-arm64-10"u8) {
        // netsh was observed to sometimes hang on this builder.
        // We have not observed failures on windows-arm64-11, so for the
        // moment we are leaving the test enabled elsewhere on the theory
        // that it may have been a platform bug fixed in Windows 11.
        testenv.SkipFlaky(new net_test_package.testing_TжTB(t), 52082);
    }
    var (@out, err) = runCmd(netshˢ, helpˢ);
    if (err != nil) {
        t.Fatal(err);
    }
    if (bytes.Contains(@out, slice<byte>("The following helper DLL cannot be loaded"u8))) {
        t.Skipf("powershell failure:\n%s", err);
    }
    if (!bytes.Contains(@out, slice<byte>("The following commands are available:"u8))) {
        t.Skipf("powershell does not speak English:\n%s", @out);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string interfaceˢ => ref interfaceˢᵇ;
private static readonly @string interfaceˢᵇ = "interface"u8;
internal static ref readonly @string showˢ => ref showˢᵇ;
private static readonly @string showˢᵇ = "show"u8;
internal static ref readonly @string levelVerboseˢ => ref levelVerboseˢᵇ;
private static readonly @string levelVerboseˢᵇ = "level=verbose"u8;

internal static error netshInterfaceIPShowInterface(@string ipver, map<@string, bool> ifaces) {
    ref var retᴛ1 = ref heap<error>(out var Ꮡretᴛ1);
    var (@out, err) = runCmd(netshˢ, interfaceˢ, ipver, showˢ, interfaceˢ, levelVerboseˢ);
    if (err != nil) {
        return err;
    }
    // interface information is listed like:
    //
    //Interface Local Area Connection Parameters
    //----------------------------------------------
    //IfLuid                             : ethernet_6
    //IfIndex                            : 11
    //State                              : connected
    //Metric                             : 10
    //...
    @string name = default;
    // for line := range bytes.SplitSeq(out, []byte{…})
    var seqᴛ1 = bytes.SplitSeq(@out, [(byte)'\r', (byte)'\n']);
    var rangeᴛ1 = new golib.RangeFuncState();
    nint nextᴛ1 = default;
    var ifacesʗ1 = ifaces;
    seqᴛ1([GoFunc("netshInterfaceIPShowInterface-range1")] (slice<byte> line) => {
        rangeᴛ1.Enter();
        if (bytes.HasPrefix(line, slice<byte>("Interface "u8)) && bytes.HasSuffix(line, slice<byte>(" Parameters"u8))) {
            var f = line[(int)(len("Interface "))..];
            f = f.slice(0, len(f) - len(" Parameters"));
            name = (@string)f;
            return rangeᴛ1.Continue();
        }
        bool isup = default;
        var exprᴛ1 = ((sstring)line);
        switch (ᐧ) {
        case {} when exprᴛ1 == "State                              : connected"u8: {
            isup = true;
            break;
        }
        case {} when exprᴛ1 == "State                              : disconnected"u8: {
            isup = false;
            break;
        }
        default: {
            return rangeᴛ1.Continue();
        }}
        if (name != ""u8) {
            var (v, ok) = ifacesʗ1[name, ꟷ]; if (ok && v != isup) {
                Ꮡretᴛ1.ValueSlot = fmt.Errorf("%s:%s isup=%v: ipv4 and ipv6 report different interface state"u8, ipver, name, isup);
                nextᴛ1 = -1;
                return rangeᴛ1.Break();
            }
            ifacesʗ1[name] = isup;
            name = ""u8;
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    if (nextᴛ1 == -1) {
        return retᴛ1;
    }
    return default;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string ipv6ˢ => ref ipv6ˢᵇ;
private static readonly @string ipv6ˢᵇ = "ipv6"u8;
internal static ref readonly @string ipv4ˢ => ref ipv4ˢᵇ;
private static readonly @string ipv4ˢᵇ = "ipv4"u8;

public static void TestInterfacesWithNetsh(ж<testing.T> t) {
    checkNetsh(t);

    [GoFunc("TestInterfacesWithNetsh.func1")] @string toString(@string name, bool isup) {
        if (isup) {
            return name + ":up"u8;
        }
        return name + ":down"u8;
    }

    var (ift, err) = Interfaces();
    if (err != nil) {
        t.Fatal(err);
    }
    var have = new slice<@string>(0);
    foreach (var (_, ifi) in range(ift)) {
        have = append(have, toString(ifi.Name, (global::go.net_package.Flags)(ifi.Flags & FlagUp) != 0));
    }
    slices.Sort<slice<@string>, @string>(have);

    var ifaces = new map<@string, bool>();
    err = netshInterfaceIPShowInterface(ipv6ˢ, ifaces);
    if (err != nil) {
        t.Fatal(err);
    }
    err = netshInterfaceIPShowInterface(ipv4ˢ, ifaces);
    if (err != nil) {
        t.Fatal(err);
    }
    var want = new slice<@string>(0);
    foreach (var (name, isup) in ifaces) {
        want = append(want, toString(name, isup));
    }
    slices.Sort<slice<@string>, @string>(want);

    if (!slices.Equal<slice<@string>, @string>(want, have)) {
        t.Fatalf("unexpected interface list %q, want %q", have, want);
    }
}

internal static slice<@string> netshInterfaceIPv4ShowAddress(@string name, slice<byte> netshOutput) {
    // Address information is listed like:
    //
    //Configuration for interface "Local Area Connection"
    //    DHCP enabled:                         Yes
    //    IP Address:                           10.0.0.2
    //    Subnet Prefix:                        10.0.0.0/24 (mask 255.255.255.0)
    //    IP Address:                           10.0.0.3
    //    Subnet Prefix:                        10.0.0.0/24 (mask 255.255.255.0)
    //    Default Gateway:                      10.0.0.254
    //    Gateway Metric:                       0
    //    InterfaceMetric:                      10
    //
    //Configuration for interface "Loopback Pseudo-Interface 1"
    //    DHCP enabled:                         No
    //    IP Address:                           127.0.0.1
    //    Subnet Prefix:                        127.0.0.0/8 (mask 255.0.0.0)
    //    InterfaceMetric:                      50
    //
    ref var addrs = ref heap<slice<@string>>(new slice<@string>(0), out var Ꮡaddrs);
    @string addr = default, subnetprefix = default;
    bool processingOurInterface = default;
    // for line := range bytes.SplitSeq(netshOutput, []byte{…})
    var seqᴛ1 = bytes.SplitSeq(netshOutput, [(byte)'\r', (byte)'\n']);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("netshInterfaceIPv4ShowAddress-range1")] (slice<byte> line) => {
        rangeᴛ1.Enter();
        if (!processingOurInterface) {
            if (!bytes.HasPrefix(line, slice<byte>("Configuration for interface"u8))) {
                return rangeᴛ1.Continue();
            }
            if (!bytes.Contains(line, slice<byte>(@"""" + name + @""""))) {
                return rangeᴛ1.Continue();
            }
            processingOurInterface = true;
            return rangeᴛ1.Continue();
        }
        if (len(line) == 0) {
            return rangeᴛ1.Break();
        }
        if (bytes.Contains(line, slice<byte>("Subnet Prefix:"u8))) {
            var f = bytes.Split(line, [(byte)':']);
            if (len(f) == 2) {
                f = bytes.Split(f[1], [(byte)'(']);
                if (len(f) == 2) {
                    f = bytes.Split(f[0], [(byte)'/']);
                    if (len(f) == 2) {
                        subnetprefix = (@string)bytes.TrimSpace(f[1]);
                        if (addr != ""u8 && subnetprefix != ""u8) {
                            Ꮡaddrs.ValueSlot = append(Ꮡaddrs.ValueSlot, addr + "/"u8 + subnetprefix);
                        }
                    }
                }
            }
        }
        addr = ""u8;
        if (bytes.Contains(line, slice<byte>("IP Address:"u8))) {
            var f = bytes.Split(line, [(byte)':']);
            if (len(f) == 2) {
                addr = (@string)bytes.TrimSpace(f[1]);
            }
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return addrs;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string dDDDˢ => ref dDDDˢᵇ;
private static readonly @string dDDDˢᵇ = @":\d+\.\d+\.\d+\.\d+$"u8;

internal static slice<@string> netshInterfaceIPv6ShowAddress(@string name, slice<byte> netshOutput) {
    // Address information is listed like:
    //
    //Address ::1 Parameters
    //---------------------------------------------------------
    //Interface Luid     : Loopback Pseudo-Interface 1
    //Scope Id           : 0.0
    //Valid Lifetime     : infinite
    //Preferred Lifetime : infinite
    //DAD State          : Preferred
    //Address Type       : Other
    //Skip as Source     : false
    //
    //Address XXXX::XXXX:XXXX:XXXX:XXXX%11 Parameters
    //---------------------------------------------------------
    //Interface Luid     : Local Area Connection
    //Scope Id           : 0.11
    //Valid Lifetime     : infinite
    //Preferred Lifetime : infinite
    //DAD State          : Preferred
    //Address Type       : Other
    //Skip as Source     : false
    //

    // TODO: need to test ipv6 netmask too, but netsh does not outputs it
    @string addr = default;
    ref var addrs = ref heap<slice<@string>>(new slice<@string>(0), out var Ꮡaddrs);
    // for line := range bytes.SplitSeq(netshOutput, []byte{…})
    var seqᴛ1 = bytes.SplitSeq(netshOutput, [(byte)'\r', (byte)'\n']);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("netshInterfaceIPv6ShowAddress-range1")] (slice<byte> line) => {
        rangeᴛ1.Enter();
        if (addr != ""u8) {
            if (len(line) == 0) {
                addr = ""u8;
                return rangeᴛ1.Continue();
            }
            if (((@string)line) != "Interface Luid     : "u8 + name) {
                return rangeᴛ1.Continue();
            }
            Ꮡaddrs.ValueSlot = append(Ꮡaddrs.ValueSlot, addr);
            addr = ""u8;
            return rangeᴛ1.Continue();
        }
        if (!bytes.HasPrefix(line, slice<byte>("Address"u8))) {
            return rangeᴛ1.Continue();
        }
        if (!bytes.HasSuffix(line, slice<byte>("Parameters"u8))) {
            return rangeᴛ1.Continue();
        }
        var f = bytes.Split(line, [(byte)' ']);
        if (len(f) != 3) {
            return rangeᴛ1.Continue();
        }
        // remove scope ID if present
        f = bytes.Split(f[1], [(byte)'%']);

        // netsh can create IPv4-embedded IPv6 addresses, like fe80::5efe:192.168.140.1.
        // Convert these to all hexadecimal fe80::5efe:c0a8:8c01 for later string comparisons.
        var ipv4Tail = Δregexp.MustCompile(dDDDˢ);
        if (ipv4Tail.Match(f[0])) {
            f[0] = slice<byte>(ParseIP((@string)f[0]).String());
        }

        addr = (@string)bytes.ToLower(bytes.TrimSpace(f[0]));
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return addrs;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string addressˢ => ref addressˢᵇ;
private static readonly @string addressˢᵇ = "address"u8;

public static void TestInterfaceAddrsWithNetsh(ж<testing.T> t) {
    checkNetsh(t);

    var (outIPV4, err) = runCmd(netshˢ, interfaceˢ, ipv4ˢ, showˢ, addressˢ);
    if (err != nil) {
        t.Fatal(err);
    }
    (var outIPV6, err) = runCmd(netshˢ, interfaceˢ, ipv6ˢ, showˢ, addressˢ, levelVerboseˢ);
    if (err != nil) {
        t.Fatal(err);
    }

    (var ift, err) = Interfaces();
    if (err != nil) {
        t.Fatal(err);
    }
    foreach (var (_, vᴛ1) in range(ift)) {
        ref var ifi = ref heap(new global::go.net_package.Interface(), out var Ꮡifi);
        ifi = vᴛ1;

        // Skip the interface if it's down.
        if (((global::go.net_package.Flags)(ifi.Flags & FlagUp)) == 0) {
            continue;
        }
        var have = new slice<@string>(0);
        var (addrs, errΔ1) = Ꮡifi.Addrs();
        if (errΔ1 != nil) {
            t.Fatal(errΔ1);
        }
        foreach (var (_, addr) in range(addrs)) {
            switch (addr.type()) {
            case ж<global::go.net_package.IPNet> addrΔ1: {
                if (addrΔ1.IP.To4() != nil) {
                    have = append(have, addrΔ1.String());
                }
                if (addrΔ1.IP.To16() != nil && addrΔ1.IP.To4() == nil) {
                    // netsh does not output netmask for ipv6, so ignore ipv6 mask
                    have = append(have, addrΔ1.IP.String());
                }
                break;
            }
            case ж<global::go.net_package.IPAddr> addrΔ1: {
                if (addrΔ1.IP.To4() != nil) {
                    have = append(have, addrΔ1.String());
                }
                if (addrΔ1.IP.To16() != nil && addrΔ1.IP.To4() == nil) {
                    // netsh does not output netmask for ipv6, so ignore ipv6 mask
                    have = append(have, addrΔ1.IP.String());
                }
                break;
            }}
        }
        slices.Sort<slice<@string>, @string>(have);

        var want = netshInterfaceIPv4ShowAddress(ifi.Name, outIPV4);
        var wantIPv6 = netshInterfaceIPv6ShowAddress(ifi.Name, outIPV6);
        want = appendꓸꓸꓸ(want, wantIPv6);
        slices.Sort<slice<@string>, @string>(want);

        if (!slices.Equal<slice<@string>, @string>(want, have)) {
            t.Errorf("%s: unexpected addresses list %q, want %q", ifi.Name, have, want);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string getmacˢ => ref getmacˢᵇ;
private static readonly @string getmacˢᵇ = "getmac"u8;
internal static ref readonly @string termGetmacIsNotˢ => ref termGetmacIsNotˢᵇ;
private static readonly @string termGetmacIsNotˢᵇ = "term 'getmac' is not recognized as the name of a cmdlet"u8;

// check that getmac exists as a powershell command, and that it
// speaks English.
internal static void checkGetmac(ж<testing.T> t) {
    var (@out, err) = runCmd(getmacˢ, "/?");
    if (err != nil) {
        if (strings.Contains(err.Error(), termGetmacIsNotˢ)) {
            t.Skipf("getmac not available");
        }
        t.Fatal(err);
    }
    if (!bytes.Contains(@out, slice<byte>("network adapters on a system"u8))) {
        t.Skipf("skipping test on non-English system");
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string listˢ => ref listˢᵇ;
private static readonly @string listˢᵇ = "list"u8;
internal static ref readonly @string transportNameˢ => ref transportNameˢᵇ;
private static readonly @string transportNameˢᵇ = "Transport Name"u8;
internal static ref readonly @string physicalAddressˢ => ref physicalAddressˢᵇ;
private static readonly @string physicalAddressˢᵇ = "Physical Address"u8;
internal static ref readonly @string connectionNameˢ => ref connectionNameˢᵇ;
private static readonly @string connectionNameˢᵇ = "Connection Name"u8;

public static void TestInterfaceHardwareAddrWithGetmac(ж<testing.T> t) {
    checkGetmac(t);

    var (ift, err) = Interfaces();
    if (err != nil) {
        t.Fatal(err);
    }
    var have = new map<@string, @string>();
    foreach (var (_, ifi) in range(ift)) {
        if ((global::go.net_package.Flags)(ifi.Flags & FlagLoopback) != 0) {
            // no MAC address for loopback interfaces
            continue;
        }
        have[ifi.Name] = ifi.HardwareAddr.String();
    }

    (var @out, err) = runCmd(getmacˢ, "/fo", listˢ, "/v");
    if (err != nil) {
        t.Fatal(err);
    }
    // getmac output looks like:
    //
    //Connection Name:  Local Area Connection
    //Network Adapter:  Intel Gigabit Network Connection
    //Physical Address: XX-XX-XX-XX-XX-XX
    //Transport Name:   \Device\Tcpip_{XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX}
    //
    //Connection Name:  Wireless Network Connection
    //Network Adapter:  Wireles WLAN Card
    //Physical Address: XX-XX-XX-XX-XX-XX
    //Transport Name:   Media disconnected
    //
    //Connection Name:  Bluetooth Network Connection
    //Network Adapter:  Bluetooth Device (Personal Area Network)
    //Physical Address: N/A
    //Transport Name:   Hardware not present
    //
    //Connection Name:  VMware Network Adapter VMnet8
    //Network Adapter:  VMware Virtual Ethernet Adapter for VMnet8
    //Physical Address: Disabled
    //Transport Name:   Disconnected
    //
    var want = new map<@string, @string>();
    ref var group = ref heap<map<@string, @string>>(new map<@string, @string>(), out var Ꮡgroup); // name / values for single adapter
    [GoFunc("TestInterfaceHardwareAddrWithGetmac.func1")] @string getValue(@string name) {
        var (value, found) = Ꮡgroup.ValueSlot[name, ꟷ];
        if (!found) {
            t.Fatalf("%q has no %q line in it", Ꮡgroup.ValueSlot, name);
        }
        if (value == ""u8) {
            t.Fatalf("%q has empty %q value", Ꮡgroup.ValueSlot, name);
        }
        return value;
    }
    var getValueʗ1 = getValue;
    var wantʗ1 = want;
    [GoFunc("TestInterfaceHardwareAddrWithGetmac.func2")] void processGroup() {
        if (len(Ꮡgroup.ValueSlot) == 0) {
            return;
        }
        @string tname = strings.ToLower(getValueʗ1(transportNameˢ));
        if (tname == "n/a"u8) {
            // skip these
            return;
        }
        @string addr = strings.ToLower(getValueʗ1(physicalAddressˢ));
        if (addr == "disabled"u8 || addr == "n/a"u8) {
            // skip these
            return;
        }
        addr = strings.ReplaceAll(addr, "-", ":");
        @string cname = getValueʗ1(connectionNameˢ);
        wantʗ1[cname] = addr;
        Ꮡgroup.ValueSlot = new map<@string, @string>();
    }
    // for line := range bytes.SplitSeq(out, []byte{…})
    var seqᴛ1 = bytes.SplitSeq(@out, [(byte)'\r', (byte)'\n']);
    var rangeᴛ1 = new golib.RangeFuncState();
    var processGroupʗ1 = processGroup;
    seqᴛ1([GoFunc("TestInterfaceHardwareAddrWithGetmac-range1")] (slice<byte> line) => {
        rangeᴛ1.Enter();
        if (len(line) == 0) {
            processGroupʗ1();
            return rangeᴛ1.Continue();
        }
        nint i = bytes.IndexByte(line, (byte)':');
        if (i == -1) {
            t.Fatalf("line %q has no : in it", line);
        }
        Ꮡgroup.ValueSlot[((@string)(line.slice(0, i)))] = (@string)bytes.TrimSpace(line.slice(i + 1));
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    processGroup();

    var dups = new map<@string, slice<@string>>();
    foreach (var (name, addr) in want) {
        var (_, ok) = dups[addr, ꟷ]; if (!ok) {
            dups[addr] = new slice<@string>(0);
        }
        dups[addr] = append(dups[addr], name);
    }

nextWant:
    foreach (var (name, wantAddr) in want) {
        {
            var (haveAddr, ok) = have[name, ꟷ]; if (ok) {
                if (haveAddr != wantAddr) {
                    t.Errorf("unexpected MAC address for %q - %v, want %v", name, haveAddr, wantAddr);
                }
                continue;
            }
        }
        // We could not find the interface in getmac output by name.
        // But sometimes getmac lists many interface names
        // for the same MAC address. If that is the case here,
        // and we can match at least one of those names,
        // let's ignore the other names.
        {
            var (dupNames, ok) = dups[wantAddr, ꟷ]; if (ok && len(dupNames) > 1) {
                foreach (var (_, dupName) in range(dupNames)) {
                    var (haveAddr, okΔ1) = have[dupName, ꟷ]; if (okΔ1 && haveAddr == wantAddr) {
                        goto continue_nextWant;
                    }
                }
            }
        }
        t.Errorf("getmac lists %q, but it could not be found among Go interfaces %v", name, have);
continue_nextWant:;
    }
break_nextWant:;
}

} // end net_internal_test_package
