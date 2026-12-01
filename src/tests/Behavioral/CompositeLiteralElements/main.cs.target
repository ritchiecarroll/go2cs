namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct S {
    public nint A;
    public @string B;
}

partial struct withArray {
    public array<array<nint>> A = new(2, () => new(3));
}

partial struct nb /*[4]byte*/;

/*[2][3]*/ partial struct nn /*[2]array<nint>*/;

partial struct ns /*[2]withArray*/;

partial struct ni /*[3]nint*/;
partial struct no /*[2]ni*/;

partial struct nsl /*[]nint*/;
partial struct nmp /*map[@string, nint]*/;

internal partial struct main_sa /*dyn*/ {
    public array<array<nint>> A = new(2, () => new(3));
}

internal static void main() {
    var pa = slice<ж<array<byte>>>([Ꮡ(new byte[]{}.array(4))]);
    fmt.Println("pa:", len(pa), len(pa[0].Value), pa[0].Value.Clone());
    pa[0].Value[1] = 9;
    fmt.Printf("pa written: %v\n"u8, pa[0].Value.Clone());

    var paExplicit = slice<ж<array<byte>>>([Ꮡ(new byte[]{}.array(4))]);
    fmt.Println("paExplicit:", len(paExplicit), len(paExplicit[0].Value), paExplicit[0].Value.Clone());

    var paPop = slice<ж<array<byte>>>([Ꮡ(array<byte>([1, 2, 3, 4]))]);
    fmt.Println("paPop:", len(paPop[0].Value), paPop[0].Value.Clone());

    var paShort = slice<ж<array<byte>>>([Ꮡ(array<byte>(4, [1, 2]))]);
    fmt.Println("paShort:", len(paShort[0].Value), paShort[0].Value.Clone());

    var pna = slice<ж<nb>>([Ꮡ(new nb(new byte[4].array()))]);
    var pnaExplicit = slice<ж<nb>>([Ꮡ(new nb(new byte[4].array()))]);
    fmt.Println("pna:", len(pna[0].Value), pna[0].Value.Clone());
    fmt.Println("pnaExplicit:", len(pnaExplicit[0].Value), pnaExplicit[0].Value.Clone());
    pna[0].Value[2] = 7;
    fmt.Printf("pna written: %v\n"u8, pna[0].Value.Clone());

    var pnsl = slice<ж<nsl>>([Ꮡ(new nsl(new nint[]{}.slice()))]);
    var pnslExplicit = slice<ж<nsl>>([Ꮡ(new nsl(new nint[]{}.slice()))]);
    fmt.Println("pnsl:", len(pnsl[0].ValueSlot), pnsl[0].ValueSlot == nil, pnsl[0].ValueSlot);
    fmt.Println("pnslExplicit:", len(pnslExplicit[0].ValueSlot), pnslExplicit[0].ValueSlot);

    var pnmp = slice<ж<nmp>>([Ꮡ(new nmp(new map<@string, nint>{}))]);
    var pnmpExplicit = slice<ж<nmp>>([Ꮡ(new nmp(new map<@string, nint>{}))]);
    fmt.Println("pnmp:", len(pnmp[0].ValueSlot), pnmp[0].ValueSlot == nil, pnmp[0].ValueSlot);
    fmt.Println("pnmpExplicit:", len(pnmpExplicit[0].ValueSlot), pnmpExplicit[0].ValueSlot);

    var pnaPop = slice<ж<nb>>([Ꮡ(new nb(new byte[]{1, 2, 3, 4}.array()))]);
    fmt.Println("pnaPop:", len(pnaPop[0].Value), pnaPop[0].Value.Clone());

    var pnn = slice<ж<nn>>([Ꮡ(new nn(new array<array<nint>>(2, () => new(3))))]);
    fmt.Println("pnn:", len(pnn[0].Value), len((pnn[0].Value)[0]), pnn[0].Value.Clone());
    var pnnExplicit = slice<ж<nn>>([Ꮡ(new nn(new array<array<nint>>(2, () => new(3))))]);
    fmt.Println("pnnExplicit:", len(pnnExplicit[0].Value), len((pnnExplicit[0].Value)[0]), pnnExplicit[0].Value.Clone());

    var mpn = new map<@string, ж<nb>>{["a"] = Ꮡ(new nb(new byte[4].array()))};
    fmt.Println("mpn:", len(mpn), len(mpn["a"].Value), mpn["a"].Value.Clone());
    var apn = array<ж<nb>>([Ꮡ(new nb(new byte[4].array())), Ꮡ(new nb(new byte[4].array()))]);
    fmt.Println("apn:", len(apn), len(apn[0].Value), apn[0].Value.Clone(), apn[1].Value.Clone());

    var pnest = slice<ж<array<array<nint>>>>([Ꮡ(new array<nint>[]{}.array(2, () => new(3)))]);
    fmt.Println("pnest:", len(pnest[0].Value), len(pnest[0].Value[0]), pnest[0].Value.Clone());

    var ps = slice<ж<S>>([Ꮡ(new S())]);
    fmt.Println("ps:", len(ps), ps[0].Value);
    var ps2 = slice<ж<S>>([Ꮡ(new S(A: 7, B: "x"))]);
    fmt.Println("ps2:", ps2[0].Value);

    var psl = slice<ж<slice<nint>>>([Ꮡ(slice<nint>([]))]);
    fmt.Println("psl:", len(psl), len(psl[0].ValueSlot), psl[0].ValueSlot == nil, psl[0].ValueSlot);

    var pm = slice<ж<map<@string, nint>>>([Ꮡ(new map<@string, nint>{})]);
    fmt.Println("pm:", len(pm), len(pm[0].ValueSlot), pm[0].ValueSlot == nil, pm[0].ValueSlot);

    var mp = new map<@string, ж<array<nint>>>{["a"] = Ꮡ(new nint[]{}.array(2))};
    fmt.Println("mp:", len(mp), len(mp["a"].Value), mp["a"].Value.Clone());

    var ap = array<ж<array<nint>>>([Ꮡ(new nint[]{}.array(3)), Ꮡ(new nint[]{}.array(3))]);
    fmt.Println("ap:", len(ap), len(ap[0].Value), ap[0].Value.Clone(), ap[1].Value.Clone());

    var nested = GoReflect.WithElemDims(new array<array<nint>>[]{new array<nint>[]{}.array(2, () => new(3))}.slice(), 2, 3);
    fmt.Println("nested:", len(nested), len(nested[0]), len(nested[0][0]), nested[0].Clone());
    nested[0][1][2] = 9;
    fmt.Printf("nested written: %v\n"u8, nested[0].Clone());

    var nestedPop = GoReflect.WithElemDims(new array<array<nint>>[]{new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 5, 6])}.array()}.slice(), 2, 3);
    fmt.Println("nestedPop:", len(nestedPop[0]), len(nestedPop[0][0]), nestedPop[0].Clone());

    var nestedShort = GoReflect.WithElemDims(new array<array<nint>>[]{new array<nint>[]{array<nint>([1, 2, 3])}.array(2, () => new(3))}.slice(), 2, 3);
    fmt.Println("nestedShort:", len(nestedShort[0]), len(nestedShort[0][1]), nestedShort[0].Clone());

    var nestedKeyed = GoReflect.WithElemDims(new array<array<nint>>[]{new golib.SparseArray<array<nint>>{[1] = array<nint>([7, 8, 9])}.array(2, () => new(3))}.slice(), 2, 3);
    fmt.Println("nestedKeyed:", len(nestedKeyed[0]), len(nestedKeyed[0][0]), nestedKeyed[0].Clone());

    var structElem = GoReflect.WithElemDims(new array<withArray>[]{new withArray[]{}.array(2, () => new())}.slice(), 2);
    fmt.Println("structElem:", len(structElem[0]), len(structElem[0][1].A), len(structElem[0][1].A[0]), structElem[0].Clone());

    var arrNested = new array<array<nint>>[]{new array<nint>[]{}.array(2, () => new(3))}.array(2, () => new(2, () => new(3)));
    fmt.Println("arrNested:", len(arrNested), len(arrNested[0]), len(arrNested[0][0]), len(arrNested[1][0]), arrNested.Clone());

    var mapNested = new map<@string, array<array<nint>>>{["k"] = new array<nint>[]{}.array(2, () => new(3))};
    fmt.Println("mapNested:", len(mapNested["k", () => new array<array<nint>>(2, () => new(3))]), len(mapNested["k", () => new array<array<nint>>(2, () => new(3))][0]), mapNested["k", () => new array<array<nint>>(2, () => new(3))].Clone());

    var sa = slice<main_sa>([new()]);
    fmt.Println("sa:", len(sa), len(sa[0].A), len(sa[0].A[0]), sa[0].ΔClone());

    var san = slice<withArray>([new()]);
    fmt.Println("san:", len(san[0].A), len(san[0].A[0]), san[0].ΔClone());

    var nnLit = new nn(new array<array<nint>>(2, () => new(3)));
    fmt.Println("nnLit:", len(nnLit), len(nnLit[0]), nnLit.Clone());

    var nnPtr = Ꮡ(new nn(new array<array<nint>>(2, () => new(3))));
    fmt.Println("nnPtr:", len(nnPtr.Value), len((nnPtr.Value)[0]), nnPtr.Value.Clone());

    var nnWrite = new nn(new array<array<nint>>(2, () => new(3)));
    nnWrite[1][2] = 9;
    fmt.Printf("nnWrite: %v\n"u8, nnWrite.Clone());

    var nsLit = new ns(new array<withArray>(2, () => new()));
    fmt.Println("nsLit:", len(nsLit), len(nsLit[0].A), len(nsLit[0].A[0]), nsLit.Clone());

    var nsPtr = Ꮡ(new ns(new array<withArray>(2, () => new())));
    fmt.Println("nsPtr:", len(nsPtr.Value), len((nsPtr.Value)[0].A), len((nsPtr.Value)[0].A[0]), nsPtr.Value.Clone());

    var nnElided = GoReflect.WithElemDims(new nn[]{new array<nint>[]{}.array(2, () => new(3))}.slice(), 2, 3);
    fmt.Println("nnElided:", len(nnElided[0]), len(nnElided[0][0]), nnElided[0].Clone());

    var nbLit = new nb(new byte[4].array());
    fmt.Println("nbLit:", len(nbLit), nbLit.Clone());

    var noLit = new no(new ni[2].array());
    fmt.Println("noLit:", len(noLit), len(noLit[0]), noLit.Clone());
    noLit[1][2] = 7;
    fmt.Printf("noWrite: %v\n"u8, noLit.Clone());

    var nnPop = new nn(new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 5, 6])}.array());
    fmt.Println("nnPop:", len(nnPop), len(nnPop[0]), nnPop.Clone());

    var nnShort = new nn(new array<nint>[]{array<nint>([1, 2, 3])}.array(2, () => new(3)));
    fmt.Println("nnShort:", len(nnShort), len(nnShort[1]), nnShort.Clone());

    var nnKeyed = new nn(new array<array<nint>>(2, () => new(3)){[1] = array<nint>([7, 8, 9])});
    fmt.Println("nnKeyed:", len(nnKeyed), len(nnKeyed[0]), nnKeyed.Clone());

    array<array<array<nint>>> ctrl = new(3, () => new(2, () => new(2)));
    fmt.Println("ctrl:", len(ctrl), len(ctrl[0]), len(ctrl[0][0]), ctrl.Clone());

    var ctrlLit = new array<array<nint>>[]{}.array(3, () => new(2, () => new(2)));
    fmt.Println("ctrlLit:", len(ctrlLit), len(ctrlLit[0]), len(ctrlLit[0][0]), ctrlLit.Clone());
}

} // end main_package
