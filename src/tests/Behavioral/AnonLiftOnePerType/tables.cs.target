namespace go;

partial class main_package {

partial struct entry {
    internal @string name;
    internal any val;
}


    partial struct type_A /*dyn*/ {
        public nint X;
    }

    partial struct Δtype /*dyn*/ {
        public type_A A;
    }

    partial interface typeᴛ1_N /*dyn*/ {
        @string Name();
    }

    partial struct Δtypeᴛ1 /*dyn*/ {
        public typeᴛ1_N N;
    }


    partial struct Δtypeᴛ2 /*dyn*/ {
        public slice<type_A> S;
    }


    partial struct Δtypeᴛ3 /*dyn*/ {
        internal type_A a;
    }


    partial struct Δtypeᴛ4 /*dyn*/ {
        public Δtype B;
    }
[GoLazy] partial class lazyᴛentries { internal static slice<entry> entries = [
    new("struct", new Δtype()),
    new("interface", new Δtypeᴛ1(new cat())),
    new("slice", new Δtypeᴛ2()),
    new("unexported", new Δtypeᴛ3()),
    new("two deep", new Δtypeᴛ4())
]; }

} // end main_package
