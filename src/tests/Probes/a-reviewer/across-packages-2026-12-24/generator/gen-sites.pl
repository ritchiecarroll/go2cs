# usage: cvgen.pl seed count > main.go   (reads pools-base.pl and more-pools.pl from the current folder)
# Units of one conversion site each: a constant or a value of a defined type at a RETURN, at a channel SEND, in the fields and
# elements of a COMPOSITE LITERAL, and at a COMPARISON with an interface or a defined type.
use strict; our %pool; my ($seed, $count) = @ARGV; srand($seed);
do "./pools-base.pl" or die "pools-base: $@ $!"; do "./more-pools.pl" or die "more-pools: $@ $!";
sub r { int(rand($_[0])) }
sub pick { $_[r(scalar @_)] }
sub e { my ($t) = @_; pick(@{$pool{$t}}) }
my @scalar = qw(byte int int64 float32 float64 Str string B rune uint16 Dur complex64 any int8 int16 int32 uint32 uint64 uint8);
my @nilable = ('*int', '[]int', 'map[string]int', 'func() int', 'fmt.Stringer', 'error');
my @ordered = qw(byte int int64 float32 float64 Str string rune uint16 Dur int8 int16 int32 uint32 uint64);
my @keyable = qw(byte int int64 float64 Str string B rune uint16 Dur any int8 int32 uint64);
my %field = (F8 => 'byte', FI => 'int', F64 => 'int64', FF32 => 'float32', FF => 'float64', FS => 'Str', Fstr => 'string', FB => 'B', FR => 'rune', FU16 => 'uint16',
  FD => 'Dur', FC => 'complex64', FA => 'any', FP => '*int', FSl => '[]int', FM => 'map[string]int', FFn => 'func() int', FSt => 'fmt.Stringer', FE => 'error');
my @fields = qw(F8 FI F64 FF32 FF FS Fstr FB FR FU16 FD FC FA FP FSl FM FFn FSt FE);
my @order = qw(x8 xi x64 xf x32 xs xstr xb xr xd xc n pn sl mp fn xn xp xe);
my %decl = (x8 => 'x8 := byte(8)', xi => 'xi := 11', x64 => 'x64 := int64(64)', xf => 'xf := 2.25', x32 => 'x32 := float32(0.5)', xs => 'xs := Str("xs")',
  xstr => 'xstr := "xstr"', xb => 'xb := B(true)', xr => "xr := 'x'", xd => 'xd := Dur(3)', xc => 'xc := complex64(1 + 1i)', n => 'n := 5', pn => 'pn := &n',
  sl => 'sl := []int{1, 2, 3}', mp => 'mp := map[string]int{"k": 1}', fn => 'fn := func() int { return 9 }', xn => 'xn := N(4)', xp => 'xp := P{3, 4}', xe => 'xe := errors.New("xe")');
print "// Generated: one conversion site a unit (return, send, composite literal, comparison).\npackage main\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n)\n\n";
print "type Str string\ntype B bool\ntype Dur int64\ntype N int\ntype P struct{ X, Y int }\n\nfunc (n N) String() string { return fmt.Sprint(\"N\", int(n)) }\n\n";
print "const cs = \"cs\"\nconst cst Str = \"cst\"\nconst c8 byte = 8\nconst cb = true\nconst ci = 12\nconst cf = 1.5\nconst cr = 'c'\nconst Sec Dur = 1000\n\n";
print "type Rec struct {\n" . join('', map { "\t$_ $field{$_}\n" } @fields) . "}\n\n";
print "type P2 struct {\n\tA byte\n\tS Str\n\tD Dur\n\tX any\n\tF float32\n}\n\n";
print "func sh(v any) string {\n\tswitch x := v.(type) {\n\tcase nil:\n\t\treturn \"nil\"\n\tcase *int:\n\t\tif x == nil {\n\t\t\treturn \"*int:nil\"\n\t\t}\n\t\treturn fmt.Sprint(\"*int:\", *x)\n";
print "\tcase func() int:\n\t\tif x == nil {\n\t\t\treturn \"func:nil\"\n\t\t}\n\t\treturn fmt.Sprint(\"func:\", x())\n\tcase []int:\n\t\treturn fmt.Sprintf(\"[]int:%v:%v\", x, x == nil)\n";
print "\tcase map[string]int:\n\t\treturn fmt.Sprintf(\"map:%v:%v\", x, x == nil)\n\tcase error:\n\t\treturn \"error:\" + x.Error()\n\t}\n\treturn fmt.Sprintf(\"%T:%v\", v, v)\n}\n\n";
print "func show(id int, f func() string) { fmt.Printf(\"%04d %s\\n\", id, f()) }\n\n";
my @ids;
for my $u (1 .. $count) { my $id = sprintf("%04d", $u); push @ids, $id; my @b; my $k = r(30); my $t = pick(@scalar, @scalar, @nilable); my $t2 = pick(@scalar);
  if ($k == 0) { @b = ("f := func() $t { return " . e($t) . " }", "s := sh(f())") }
  elsif ($k == 1) { @b = ("f := func() (r $t) {", "\tr = " . e($t), "\treturn", "}", "s := sh(f())") }
  elsif ($k == 2) { @b = ("f := func() ($t, $t2) { return " . e($t) . ", " . e($t2) . " }", "a, b := f()", "s := sh(a) + \" \" + sh(b)") }
  elsif ($k == 3) { @b = ("f := func(k bool) $t {", "\tif k {", "\t\treturn " . e($t), "\t}", "\treturn " . e($t), "}", "s := sh(f(true)) + \" \" + sh(f(false))") }
  elsif ($k == 4) { @b = ("f := func() (a $t, b $t2, err error) {", "\treturn " . e($t) . ", " . e($t2) . ", " . e('error'), "}", "a, b, err := f()", "s := sh(a) + \" \" + sh(b) + \" \" + sh(err)") }
  elsif ($k == 5) { @b = ("f := func() any { return " . e($t) . " }", "g := func() $t { return " . e($t) . " }", "s := sh(f()) + \" \" + sh(g()) + \" \" + sh(any(g()))") }
  elsif ($k == 6) { @b = ("c := make(chan $t, 3)", "c <- " . e($t), "c <- " . e($t), "s := sh(<-c) + \" \" + sh(<-c)") }
  elsif ($k == 7) { @b = ("c := make(chan $t, 1)", "s := \"\"", "for i := 0; i < 2; i++ {", "\tselect {", "\tcase c <- " . e($t) . ":", "\t\ts += \"sent \"", "\tdefault:", "\t\ts += \"full \"", "\t}", "}", "s += sh(<-c)") }
  elsif ($k == 8) { @b = ("c := make(chan $t, 2)", "var out chan<- $t = c", "out <- " . e($t), "go func() { out <- " . e($t) . " }()", "s := sh(<-c) + \" \" + sh(<-c)") }
  elsif ($k == 9) { @b = ("c := make(chan $t)", "go func() {", "\tc <- " . e($t), "\tclose(c)", "}()", "s := \"\"", "for v := range c {", "\ts += sh(v)", "}") }
  elsif ($k == 10 || $k == 11) { my %seen; my @fs = grep { !$seen{$_}++ } map { pick(@fields) } 1 .. (2 + r(4)); my $amp = r(4) == 0 ? '&' : '';
    @b = ("r := ${amp}Rec{" . join(', ', map { "$_: " . e($field{$_}) } @fs) . "}", "s := " . join(' + " " + ', map { "sh(r.$_)" } @fs)) }
  elsif ($k == 12) { @b = ("r := P2{" . join(', ', e('byte'), e('Str'), e('Dur'), e('any'), e('float32')) . "}", "s := sh(r.A) + \" \" + sh(r.S) + \" \" + sh(r.D) + \" \" + sh(r.X) + \" \" + sh(r.F)") }
  elsif ($k == 13) { @b = ("rs := []P2{{" . join(', ', e('byte'), e('Str'), e('Dur'), e('any'), e('float32')) . "}, {A: " . e('byte') . ", X: " . e('any') . "}, {S: " . e('Str') . ", D: " . e('Dur') . "}}", "s := \"\"", "for _, r := range rs {", "\ts += sh(r.A) + \" \" + sh(r.S) + \" \" + sh(r.D) + \" \" + sh(r.X) + \"|\"", "}") }
  elsif ($k == 14) { @b = ("a := [3]${t}{" . join(', ', e($t), e($t), e($t)) . "}", "s := sh(a[0]) + \" \" + sh(a[1]) + \" \" + sh(a[2])") }
  elsif ($k == 15) { @b = ("a := []${t}{" . join(', ', map { e($t) } 1 .. (1 + r(4))) . "}", "s := fmt.Sprint(len(a))", "for _, v := range a {", "\ts += \" \" + sh(v)", "}") }
  elsif ($k == 16) { @b = ("a := [...]${t}{2: " . e($t) . ", " . e($t) . ", 0: " . e($t) . "}", "s := fmt.Sprint(len(a))", "for _, v := range a {", "\ts += \" \" + sh(v)", "}") }
  elsif ($k == 17) { @b = ("m := map[string]${t}{\"a\": " . e($t) . ", \"b\": " . e($t) . "}", "s := sh(m[\"a\"]) + \" \" + sh(m[\"b\"]) + \" \" + sh(m[\"none\"])") }
  elsif ($k == 18) { my $kt = pick(@keyable); @b = ("m := map[$kt]${t}{" . e($kt) . ": " . e($t) . "}", "s := \"\"", "for k, v := range m {", "\ts += sh(k) + \"=\" + sh(v)", "}") }
  elsif ($k == 19) { @b = ("m := map[string][]${t}{\"k\": {" . e($t) . ", " . e($t) . "}}", "a := [2][2]${t2}{{" . e($t2) . ", " . e($t2) . "}, {1: " . e($t2) . "}}", "s := sh(m[\"k\"][0]) + \" \" + sh(m[\"k\"][1]) + \" \" + sh(a[0][0]) + \" \" + sh(a[0][1]) + \" \" + sh(a[1][0]) + \" \" + sh(a[1][1])") }
  elsif ($k == 20 || $k == 21) { @b = ("var i any = " . e('any'), "s := fmt.Sprint(i == " . e('any') . ", i != " . e('any') . ", " . e('any') . " == i)") }
  elsif ($k == 22) { my $ts = pick(@scalar); @b = ("var i any = $ts(" . e($ts) . ")", "s := fmt.Sprint(i == " . e($ts) . ", i == $ts(" . e($ts) . "), i != " . e('any') . ")") }
  elsif ($k == 23) { my $ts = pick(@ordered); @b = ("var v $ts = " . e($ts), "s := fmt.Sprint(v == " . e($ts) . ", v != " . e($ts) . ", v < " . e($ts) . ", " . e($ts) . " >= v)") }
  elsif ($k == 24) { my $ts = pick(@keyable); @b = ("var v $ts = " . e($ts), "var i any = " . e('any'), "s := fmt.Sprint(i == v, v == i, i != any(v), any(v) == " . e($ts) . ")") }
  elsif ($k == 25) { @b = ("var st fmt.Stringer = " . e('fmt.Stringer'), "var err error = " . e('error'), "s := fmt.Sprint(st == " . e('fmt.Stringer') . ", st != nil, err == " . e('error') . ", err != nil, st == N(1), any(st) == any(err))") }
  elsif ($k == 26) { my $ts = pick(@scalar); @b = ("var v $ts", "v = " . e($ts), "w := []${ts}{v, " . e($ts) . "}", "w = append(w, " . e($ts) . ", " . e($ts) . ")", "s := sh(v)", "for _, x := range w {", "\ts += \" \" + sh(x)", "}") }
  elsif ($k == 27) { my $ts = pick(@keyable); @b = ("var i any = " . e('any'), "s := \"other\"", "switch i {", "case " . e($ts) . ":", "\ts = \"first\"", "case $ts(" . e($ts) . "):", "\ts = \"second\"", "case nil:", "\ts = \"nil\"", "}") }
  elsif ($k == 28) { @b = ("f := func(v $t, w ...$t2) string {", "\ts := sh(v)", "\tfor _, x := range w {", "\t\ts += \" \" + sh(x)", "\t}", "\treturn s", "}", "s := f(" . join(', ', e($t), map { e($t2) } 1 .. r(4)) . ")") }
  else { @b = ("var p *Rec = &Rec{}", "p.F8, p.FS, p.FD, p.FA = " . join(', ', e('byte'), e('Str'), e('Dur'), e('any')), "p.FF32 = " . e('float32'), "p.FU16 += " . e('uint16'), "s := sh(p.F8) + \" \" + sh(p.FS) + \" \" + sh(p.FD) + \" \" + sh(p.FA) + \" \" + sh(p.FF32) + \" \" + sh(p.FU16)") }
  my $text = join(' ', @b); my %used; for my $n (@order) { $used{$n} = 1 if $text =~ /(?<![\w"])\Q$n\E(?![\w"(])/ } $used{n} = 1 if $used{pn};
  print "func u$id() string {\n"; print "\t$decl{$_}\n" for grep { $used{$_} } @order; print "\t$_\n" for @b; print "\treturn s\n}\n\n";
}
print "func main() {\n"; print "\tshow(" . ($_ + 0) . ", u$_)\n" for @ids; print "}\n";
