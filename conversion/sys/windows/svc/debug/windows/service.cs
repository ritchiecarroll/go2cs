// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using os = os_package;
using signal = go.os.signal_package;
using syscall = syscall_package;
using svc = go.golang.org.x.sys.windows.svc_package;
using go.golang.org.x.sys.windows;
using go.os;

partial class debug_package {

public static partial error Run(@string name, svc.Handler handler) {
    var cmds = new channel<svc.ChangeRequest>(0);
    var changes = new channel<svc.Status>(0);

    var sig = new channel<os.Signal>(1);
    signal.Notify(sig.AsSendOnly());

    var changesʗ1 = changes;
    var cmdsʗ1 = cmds;
    var sigʗ1 = sig;
    goǃ([GoFunc("Run.func1")] () => {
        ref var status = ref heap<svc.Status>(new svc.Status(State: svc.Stopped), out var Ꮡstatus);
        for (;;) {
            var sigᴛ1 = sigʗ1;
            var changesᴛ1 = changesʗ1;
            switch (select(ᐸꟷ(sigᴛ1, ꓸꓸꓸ), ᐸꟷ(changesᴛ1, ꓸꓸꓸ))) {
            case 0 when sigᴛ1.ꟷᐳ(out _): {
                cmdsʗ1.ᐸꟷ(new svc.ChangeRequest(Cmd: svc.Stop, CurrentStatus: status));
                break;
            }
            case 1 when changesᴛ1.ꟷᐳ(out status): {
                break;
            }}
        }
    });

    var (_, errno) = handler.Execute([name], cmds.AsRecvOnly(), changes.AsSendOnly());
    if (errno != 0) {
        return ((syscall.Errno)(uintptr)errno);
    }
    return default;
}

} // end debug_package
