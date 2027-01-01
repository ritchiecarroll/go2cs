// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

partial class main_package {

partial struct Hub {
    internal map<ж<Client>, bool> clients;
    internal channel<slice<byte>> broadcast;
    internal channel<ж<Client>> register;
    internal channel<ж<Client>> unregister;
}

internal static ж<Hub> newHub() {
    return Ꮡ(new Hub(
        broadcast: new channel<slice<byte>>(0),
        register: new channel<ж<Client>>(0),
        unregister: new channel<ж<Client>>(0),
        clients: new map<ж<Client>, bool>()
    ));
}

internal static void run(this ref Hub h) {
    for (;;) {
        var selᴛ3 = h.register;
        var selᴛ4 = h.unregister;
        var selᴛ5 = h.broadcast;
        switch (select(ᐸꟷ(selᴛ3, ꓸꓸꓸ), ᐸꟷ(selᴛ4, ꓸꓸꓸ), ᐸꟷ(selᴛ5, ꓸꓸꓸ))) {
        case 0 when selᴛ3.ꟷᐳ(out var client): {
            h.clients[client] = true;
            break;
        }
        case 1 when selᴛ4.ꟷᐳ(out var client): {
            var (_, ok) = h.clients[client, ꟷ]; if (ok) {
                delete(h.clients, client);
                close(client.send);
            }
            break;
        }
        case 2 when selᴛ5.ꟷᐳ(out var message): {
            foreach (var (clientΔ1, _) in h.clients) {
                var selᴛ6 = clientΔ1.send.ᐸꟷ(message, ꓸꓸꓸ);
                switch (builtin.trySelect(selᴛ6)) {
                case 0: {
                    break;
                }
                default: {
                    close(clientΔ1.send);
                    delete(h.clients, clientΔ1);
                    break;
                }}
            }
            break;
        }}
    }
}

} // end main_package
