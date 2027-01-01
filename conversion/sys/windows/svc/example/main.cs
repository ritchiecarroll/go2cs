// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using flag = flag_package;
using fmt = fmt_package;
using Δlog = log_package;
using Δos = os_package;
using strings = strings_package;
using svc = golang.org.x.sys.windows.svc_package;
using golang.org.x.sys.windows;
using Δio = io_package;

partial class main_package {

internal static void usage(@string errmsg) {
    fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr),
        "%s\n\n"u8 + "usage: %s <command>\n"u8 + "       where <command> is one of\n"u8 + "       install, remove, debug, start, stop, pause or continue.\n"u8,
        errmsg, Δos.Args[0]);
    Δos.Exit(2);
}

internal static readonly ж<@string> ᏑsvcName = new StaticBox<@string>("exampleservice");
internal static ref @string svcName => ref ((StaticBox<@string>)ᏑsvcName).ValueSlot;

internal static void main() {
    flag.StringVar(ᏑsvcName, "name", svcName, "name of the service");
    flag.Parse();

    var (inService, err) = svc.IsWindowsService();
    if (err != nil) {
        Δlog.Fatalf("failed to determine if we are running in service: %v", err);
    }
    if (inService) {
        runService(svcName, false);
        return;
    }

    if (len(Δos.Args) < 2) {
        usage("no command specified");
    }

    @string cmd = strings.ToLower(Δos.Args[1]);
    switch (ᐧ) {
    case {} when cmd == "debug"u8: {
        runService(svcName, true);
        return;
    }
    case {} when cmd == "install"u8: {
        err = installService(svcName, "example service");
        break;
    }
    case {} when cmd == "remove"u8: {
        err = removeService(svcName);
        break;
    }
    case {} when cmd == "start"u8: {
        err = startService(svcName);
        break;
    }
    case {} when cmd == "stop"u8: {
        err = controlService(svcName, svc.Stop, svc.Stopped);
        break;
    }
    case {} when cmd == "pause"u8: {
        err = controlService(svcName, svc.Pause, svc.Paused);
        break;
    }
    case {} when cmd == "continue"u8: {
        err = controlService(svcName, svc.Continue, svc.Running);
        break;
    }
    default: {
        usage(fmt.Sprintf("invalid command %s"u8, cmd));
        break;
    }}

    if (err != nil) {
        Δlog.Fatalf("failed to %s %s: %v", cmd, svcName, err);
    }
    return;
}

} // end main_package
