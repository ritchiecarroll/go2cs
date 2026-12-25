# Writes a Go program: for each constraint (one interface reached once, twice or three times, by every way) and each type
# argument (an array, a struct with an array and a slice, a slice, a map, a pointer), every place where Go copies a value,
# followed by a write to the copy. What an array owns must not show in the original; what a slice, a map or a pointer
# shares must.
my @cons = (
  ["once",       "interface {\n\tsized\n}", "all"],
  ["narrow",     "interface {\n\tsized\n\tlabeled\n}", "all"],
  ["flipped",    "interface {\n\tlabeled\n\tsized\n}", "all"],
  ["viaAlias",   "interface {\n\tlab\n\tlabeled\n\tsized\n}", "all"],
  ["viaGeneric", "interface {\n\tsizedOf[int]\n\tlabeled\n\tsized\n}", "all"],
  ["deep",       "interface {\n\tnarrow\n\tsized\n\tlabeled\n}", "all"],
  ["diamond",    "interface {\n\tleft\n\tright\n}", "all"],
  ["inline",     "interface {\n\tinterface{ labeled }\n\tinterface{ sized }\n}", "all"],
  ["terms",      "interface {\n\tlabeled\n\t~[2]int | ~[]int\n}", "term"],
  ["termsTwice", "interface {\n\tterms\n\tlabeled\n\tsized\n}", "term"],
  ["cmp",        "interface {\n\tcomparable\n\tlabeled\n}", "cmp"],
  ["cmpTwice",   "interface {\n\tcmp\n\tcomparable\n\tsized\n}", "cmp"],
);
my %args = (
  coords => ['func() coords { return coords{1, 2} }', 'func(c *coords) { c[0] += 100 }'],
  rec    => ['func() rec { return rec{[2]int{1, 2}, []int{3, 4}} }', 'func(r *rec) { r.a[0] += 100; r.s[0] += 100 }'],
  list   => ['func() list { return list{5, 6} }', 'func(l *list) { (*l)[0] += 100 }'],
  table  => ['func() table { return table{"k": 7} }', 'func(t *table) { (*t)["k"] += 100 }'],
  ref    => ['func() *node { return &node{8} }', 'func(n **node) { (*n).n += 100 }'],
);
my %tname = (coords => "coords", rec => "rec", list => "list", table => "table", ref => "*node");
my %allowed = (all => [qw(coords rec list table ref)], term => [qw(coords list)], cmp => [qw(coords ref)]);
print <<'GO';
// Every place where Go copies a value of a type parameter, for constraints that reach one interface more than once.
package main

import "fmt"

type labeled interface{ Label() string }

type sized interface {
	labeled
	Size() int
}

type lab = labeled

type sizedOf[T any] interface {
	labeled
	Get() T
}

type left interface {
	labeled
	Size() int
}

type right interface {
	labeled
	Get() int
}

type coords [2]int

func (c coords) Label() string { return "c" }
func (c coords) Size() int     { return c[0] }
func (c coords) Get() int      { return c[1] }

type rec struct {
	a [2]int
	s []int
}

func (r rec) Label() string { return "r" }
func (r rec) Size() int     { return r.a[0] }
func (r rec) Get() int      { return r.s[0] }

type list []int

func (l list) Label() string { return "l" }
func (l list) Size() int     { return len(l) }
func (l list) Get() int      { return l[0] }

type table map[string]int

func (t table) Label() string { return "t" }
func (t table) Size() int     { return len(t) }
func (t table) Get() int      { return t["k"] }

type node struct{ n int }

func (n *node) Label() string { return "n" }
func (n *node) Size() int     { return n.n }
func (n *node) Get() int      { return n.n }

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

GO
my $n = 0; my @units;
for my $c (@cons) {
  my ($name, $body, $set) = @$c; my $C = $name;
  print "type $C $body\n\n";
  print "type box_$C\[S $C] struct {\n\tv S\n\tn int\n}\n\n";
  print "func (b box_$C\[S]) get() S { return b.v }\n\n";
  print "func ident_$C\[S $C](v S) S { return v }\n\n";
  print "func param_$C\[S $C](v S, change func(*S)) string {\n\tchange(&v)\n\treturn fmt.Sprint(v)\n}\n\n";
  print "func ops_$C\[S $C](mk func() S, change func(*S)) string {\n\tr := \"\"\n";
  print "\t{\n\t\tv := mk()\n\t\tw := v\n\t\tchange(&w)\n\t\tr += fmt.Sprint(\"local \", v, w, v.Label())\n\t}\n";
  print "\t{\n\t\tv := mk()\n\t\tp := param_$C(v, change)\n\t\tr += fmt.Sprint(\" param \", v, p)\n\t}\n";
  print "\t{\n\t\tv := mk()\n\t\tw := ident_$C(v)\n\t\tchange(&w)\n\t\tr += fmt.Sprint(\" result \", v, w)\n\t}\n";
  print "\t{\n\t\tvs := []S{mk(), mk()}\n\t\tfor _, e := range vs {\n\t\t\tchange(&e)\n\t\t}\n\t\tr += \" range\"\n\t\tfor _, e := range vs {\n\t\t\tr += fmt.Sprint(\" \", e)\n\t\t}\n\t}\n";
  print "\t{\n\t\tb := box_$C\[S]{mk(), 1}\n\t\tc := b\n\t\tchange(&c.v)\n\t\tg := b.get()\n\t\tchange(&g)\n\t\tr += fmt.Sprint(\" struct \", b.v, c.v, g)\n\t}\n";
  print "\t{\n\t\ta := [2]S{mk(), mk()}\n\t\tb := a\n\t\tchange(&b[0])\n\t\tr += fmt.Sprint(\" array \", a[0], b[0])\n\t}\n";
  print "\t{\n\t\tv := mk()\n\t\tvar i any = v\n\t\tw := i.(S)\n\t\tchange(&w)\n\t\tr += fmt.Sprint(\" any \", v, i, w)\n\t}\n";
  print "\t{\n\t\tv := mk()\n\t\tc := make(chan S, 1)\n\t\tc <- v\n\t\tw := <-c\n\t\tchange(&w)\n\t\tm := map[int]S{0: v}\n\t\tx := m[0]\n\t\tchange(&x)\n\t\tr += fmt.Sprint(\" chan \", v, w, \" map \", m[0], x)\n\t}\n";
  print "\t{\n\t\tv := mk()\n\t\tp := &v\n\t\tw := *p\n\t\tchange(&w)\n\t\tf := func() S { return v }\n\t\ty := f()\n\t\tchange(&y)\n\t\tr += fmt.Sprint(\" deref \", *p, w, \" closure \", v, y)\n\t}\n";
  print "\treturn r\n}\n\n";
  for my $a (@{$allowed{$set}}) { $n++; my $u = sprintf("u%04d", $n);
    print "func $u() string { return \"$C $a: \" + ops_$C($args{$a}[0], $args{$a}[1]) }\n\n"; push @units, "\tshow($n, $u)\n"; }
}
print "func main() {\n", @units, "}\n";
