namespace go;

using fmt = fmt_package;
using dom = ForeignSlicePointerView.dom_package;
using ForeignSlicePointerView;

partial class main_package {

internal static ж<slice<dom.User>> labels(ref dom.Reply r) { return r.Labels.Reinterpret<dom.Labels, slice<dom.User>>(); }

internal static void grow(ref slice<nint> p, nint n) { p = append(p, n); }

internal static @string /*all*/ names(slice<dom.User> users) {
    @string all = default;

    foreach (var (_, u) in range(users)) {
        all += u.Name;
    }

    return all;
}

internal static void main() {
    ref var l = ref heap<dom.Labels>(new dom.Labels(new dom.User[]{new(Name: "a"), new(Name: "b")}.slice()), out var Ꮡl);
    var reply = Ꮡ(new dom.Reply(Labels: Ꮡl, Codes: new dom.Codes(new nint[]{1}.slice())));

    var p = labels(ref (reply).DerefOrNull());
    (p.ValueSlot)[1].Name = "c";
    p.ValueSlot = append(p.ValueSlot, new dom.User(Name: "d"));
    fmt.Println(names(l), len(reply.Labels.ValueSlot), p == Ꮡl.Reinterpret<dom.Labels, slice<dom.User>>());

    grow(ref (reply.ᏑCodes.Reinterpret<dom.Codes, slice<nint>>()).DerefOrNull(), 2);
    reply.ᏑCodes.Add(3);
    var view = reply.ᏑCodes.Reinterpret<dom.Codes, slice<nint>>();
    view.ValueSlot = (view.ValueSlot)[1..];
    fmt.Println(reply.Codes, len(view.ValueSlot), ~reply.ᏑCodes.Reinterpret<dom.Codes, slice<nint>>());

    ref var list = ref heap<dom.List<@string>>(new dom.List<@string>(new @string[]{"x"}.slice()), out var Ꮡlist);
    var plain = Ꮡlist.Reinterpret<dom.List<@string>, slice<@string>>();
    plain.ValueSlot = append(plain.ValueSlot, (@string)"y");
    list[0] = "z";
    fmt.Println(list, plain.ValueSlot);

    var back = view.Reinterpret<slice<nint>, dom.Codes>();
    back.Add(4);
    fmt.Println(view.ValueSlot, reply.Codes);

    ж<dom.Labels> none = default;
    var ᴛ1 = new dom.Reply();
    fmt.Println(none.Reinterpret<dom.Labels, slice<dom.User>>() == nil, labels(ref ᴛ1) == nil);

    view.ValueSlot = default;
    fmt.Println(reply.Codes == nil, len(back.ValueSlot));
}

} // end main_package
