# usage: dfgen.pl seed count > main.go -- units of one `defer`, `go` or plain call of a value method each: every kind of
# receiver expression (a variable, through a pointer, a field, an element, a map element, a call, a literal, embedded by value,
# by pointer and two deep, an interface, a method value, a method expression, a generic receiver, a defined string) and every
# kind of argument (constants into plain and variadic parameters of each type, nil, literals, a spread, a call with several
# results, more than 15 arguments). The receiver and the variables change after the statement; the method records what it got.
use strict; our %pool; my ($seed, $count) = @ARGV; srand($seed);
sub r { int(rand($_[0])) }
sub pick { $_[r(scalar @_)] }
%pool = (
  'byte' => ['7', "'a'", '1 << 3', 'c8', 'x8', '0x7f', '7.0', "'a' + 1", 'ci', 'cr', 'byte(xi)'],
  'uint8' => ['9', "'b'", 'c8', 'x8', 'ci'],
  'int' => ['5', 'xi', 'ci', 'len(xstr)', '-1', "'r'"],
  'int64' => ['5', '-3', '1 << 40', 'x64', 'ci', "'r'", '2.0', 'int64(xi)'],
  'float32' => ['1', '0.5', 'x32', 'cf', 'ci'],
  'float64' => ['1', '2.5', '1 << 3', "'a'", 'xf', '1e3', 'cf', 'ci', 'float64(x32)'],
  'Str' => ['"lit"', 'cs', 'Str("c")', 'xs', '"a" + "b"', 'cst', 'cs + "!"', '""'],
  'string' => ['"lit"', 'cs', 'xstr', 'string(rune(65))', 'cs + "?"'],
  '*int' => ['nil', '&n', 'pn'],
  '[]int' => ['nil', '[]int{1, 2}', 'sl', 'sl[:1]'],
  'map[string]int' => ['nil', 'map[string]int{"a": 1}', 'mp'],
  'func() int' => ['nil', 'func() int { return 3 }', 'fn', 'func() int { return xi }'],
  'fmt.Stringer' => ['nil', 'N(1)', 'xn'],
  'any' => ['nil', '7', '"s"', "'r'", '2.5', 'true', 'cs', 'c8', 'x8', 'Str("s")', '[]int{1}', 'struct{}{}', 'P{1, 2}', '1 << 3', "'a' + 1", '1.0',
            'cst', 'cb', 'ci', 'cf', 'cr', 'xs', 'xp', 'N(2)', 'int64(5)', '2i', 'pn', 'nil', 'xb', 'Sec'],
  'B' => ['true', 'false', 'cb', '1 < 2', 'xb', '!cb', 'B(xi > 3)'],
  'rune' => ["'r'", '65', 'xr', "'a' + 1", 'cr'],
  'P' => ['P{1, 2}', 'P{}', 'xp', 'P{X: 1}'],
  'error' => ['nil', 'errors.New("e")', 'xe'],
  'uint16' => ['9', '1 << 15', "'z'", 'ci'],
  'Dur' => ['5', '2 * Sec', 'xd', 'Sec', 'ci'],
  'complex64' => ['1', '2i', '1 + 2i', 'xc'],
  '[2]byte' => ['[2]byte{1, 2}', '[...]byte{3, 4}'],
  'int8' => ['1', '-2', 'ci', "'a'"], 'int16' => ['3', 'ci', "'q'", '-300'], 'int32' => ['3', 'ci', "'q'", 'xr'], 'uint32' => ['3', 'ci', '1 << 31'], 'uint64' => ['3', 'ci', '1 << 63'],
);
do "./more-pools.pl" or die "pools: $@ $!";
my @m17 = qw(int8 uint8 int16 uint16 int32 uint32 int64 uint64 float32 float64 Str B rune byte Dur any *int);
my %meth = (   # name => [fixed parameter types, variadic element type or '']
  Mb => [[], 'byte'], Mi => [['int'], 'int64'], Mf => [['float32'], 'float64'], Ms => [[], 'Str'], Mstr => [['Str', 'string'], 'string'],
  Mp => [[], '*int'], Msl => [[], '[]int'], Mm => [[], 'map[string]int'], Mfn => [[], 'func() int'], Mif => [[], 'fmt.Stringer'], Many => [[], 'any'],
  Mbool => [['B'], 'B'], Mrune => [['rune'], 'rune'], Mst => [[], 'P'], Merr => [[], 'error'], Mmix => [['uint8', 'Str', 'B', 'float32', '*int', 'any'], 'uint16'],
  Mdur => [['Dur'], 'Dur'], Mcx => [[], 'complex64'], Marr => [[], '[2]byte'], Mfix => [['byte', 'Str', 'B', 'float64', 'any'], ''],
  Mmix3 => [['uint8', 'Str', 'B'], ''], M17 => [[@m17], ''], M16v => [[@m17[0 .. 14]], 'uint16'],
);
my @im = qw(Mb Many Ms Mfix);
my @order = qw(x8 xi x64 xf x32 xs xstr xb xr xd xc n pn sl mp fn xn xp xe bs anys strs i64s);
my %decl = (x8 => 'x8 := byte(8)', xi => 'xi := 11', x64 => 'x64 := int64(64)', xf => 'xf := 2.25', x32 => 'x32 := float32(0.5)', xs => 'xs := Str("xs")',
  xstr => 'xstr := "xstr"', xb => 'xb := B(true)', xr => "xr := 'x'", xd => 'xd := Dur(3)', xc => 'xc := complex64(1 + 1i)', n => 'n := 5', pn => 'pn := &n',
  sl => 'sl := []int{1, 2, 3}', mp => 'mp := map[string]int{"k": 1}', fn => 'fn := func() int { return 9 }', xn => 'xn := N(4)', xp => 'xp := P{3, 4}',
  xe => 'xe := errors.New("xe")', bs => 'bs := []byte{1, 2}', anys => 'anys := []any{1, "a", nil}', strs => 'strs := []Str{"p", "q"}', i64s => 'i64s := []int64{7, 8}');
my %mut = (x8 => 'x8 = 99', xi => 'xi = 99', x64 => 'x64 = 99', xf => 'xf = 99', x32 => 'x32 = 99', xs => 'xs = "changed"', xstr => 'xstr = "changed"', xb => 'xb = !xb',
  xr => "xr = 'y'", xd => 'xd = 99', xc => 'xc = 9', n => 'n = 99', pn => 'pn = nil', sl => 'sl[0] = 99', mp => 'mp["k"] = 99', fn => 'fn = nil', xn => 'xn = 99',
  xp => 'xp.X = 99', xe => 'xe = nil', bs => 'bs[0] = 99', anys => 'anys[0] = 99', strs => 'strs[0] = "changed"', i64s => 'i64s[0] = 99');
my %shared = map { $_ => 1 } qw(n sl mp bs anys strs i64s);
sub args_for { my ($name) = @_; my ($fixed, $var) = @{$meth{$name}}; my @a = map { pick(@{$pool{$_}}) } @$fixed;
  if ($var ne '') { my $t = r(12);
    if ($t == 0 && $var eq 'byte') { push @a, pick('bs...', 'nil...', '[]byte{5, 6}...', '[]byte("hi")...') }
    elsif ($t == 0 && $var eq 'any') { push @a, pick('anys...', 'nil...') }
    elsif ($t == 0 && $var eq 'Str') { push @a, pick('strs...', '[]Str{"x", cs}...') }
    elsif ($t == 0 && $var eq 'int64') { push @a, 'i64s...' }
    else { push @a, map { pick(@{$pool{$var}}) } 1 .. pick(0, 1, 1, 2, 2, 3, 4) } }
  return join(', ', @a);
}
sub method_src { my ($recv, $name, $fixed, $var, $label, $pre) = @_; my @p; my $i = 0; my @s;
  for my $t (@$fixed) { push @p, "a$i $t"; push @s, "sh(a$i)"; $i++ }
  push @p, "v ...$var" if $var ne '';
  my $body = "\ts := " . (@s ? join(' + " " + ', @s) : '""') . "\n";
  $body .= "\ts += fmt.Sprint(\" [\", len(v), v == nil)\n\tfor _, e := range v {\n\t\ts += \" \" + sh(e)\n\t}\n\ts += \"]\"\n" if $var ne '';
  return "func ($recv) $name(" . join(', ', @$pre, @p) . ") {\n$body\t$label\n}\n\n";
}
print "// Generated: one deferred, started or plain call of a value method a unit.\npackage main\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n)\n\n";
print "type Str string\ntype B bool\ntype Dur int64\ntype N int\ntype P struct{ X, Y int }\n\nfunc (n N) String() string { return fmt.Sprint(\"N\", int(n)) }\n\n";
print "const cs = \"cs\"\nconst cst Str = \"cst\"\nconst c8 byte = 8\nconst cb = true\nconst ci = 12\nconst cf = 1.5\nconst cr = 'c'\nconst Sec Dur = 1000\n\n";
print "type T struct {\n\tid  int\n\tlog *[]string\n\td   chan bool\n}\n\ntype E struct {\n\tT\n\textra int\n}\n\ntype EP struct{ *T }\n\ntype E2 struct{ E }\n\n";
print "type G[X any] struct {\n\tid  int\n\tlog *[]string\n\td   chan bool\n}\n\n";
print "type IM interface {\n\tMb(v ...byte)\n\tMany(v ...any)\n\tMs(v ...Str)\n\tMfix(a0 byte, a1 Str, a2 B, a3 float64, a4 any)\n}\n\n";
print "func sh(v any) string {\n\tswitch x := v.(type) {\n\tcase nil:\n\t\treturn \"nil\"\n\tcase *int:\n\t\tif x == nil {\n\t\t\treturn \"*int:nil\"\n\t\t}\n\t\treturn fmt.Sprint(\"*int:\", *x)\n";
print "\tcase func() int:\n\t\tif x == nil {\n\t\t\treturn \"func:nil\"\n\t\t}\n\t\treturn fmt.Sprint(\"func:\", x())\n\tcase []int:\n\t\treturn fmt.Sprintf(\"[]int:%v:%v\", x, x == nil)\n";
print "\tcase map[string]int:\n\t\treturn fmt.Sprintf(\"map:%v:%v\", x, x == nil)\n\tcase error:\n\t\treturn \"error:\" + x.Error()\n\t}\n\treturn fmt.Sprintf(\"%T:%v\", v, v)\n}\n\n";
print "func rec(log *[]string, d chan bool, name string, id int, s string) {\n\t*log = append(*log, fmt.Sprintf(\"%s#%d %s\", name, id, s))\n\tif d != nil {\n\t\td <- true\n\t}\n}\n\n";
print "func mkT(id int, log *[]string, d chan bool) T { return T{id: id, log: log, d: d} }\nfunc two() (int, int64)        { return 21, 22 }\nfunc bytes3() (byte, byte, byte) { return 1, 2, 3 }\nfunc mix3() (uint8, Str, B)     { return 4, \"m\", true }\n\n";
print method_src('t T', $_, $meth{$_}[0], $meth{$_}[1], "rec(t.log, t.d, \"$_\", t.id, s)", []) for sort keys %meth;
print method_src('g G[X]', 'M', ['X'], 'X', 'rec(g.log, g.d, "GM", g.id, s)', []);
print method_src('r Str', 'Rec', [], 'byte', 'rec(log, d, "Rec:"+string(r), 0, s)', ['log *[]string', 'd chan bool']);
print method_src('r Str', 'RecS', ['Str'], 'Str', 'rec(log, d, "RecS:"+string(r), 0, s)', ['log *[]string', 'd chan bool']);
print "func join(sb []string) (s string) {\n\tfor i, x := range sb {\n\t\tif i > 0 {\n\t\t\ts += \"|\"\n\t\t}\n\t\ts += x\n\t}\n\treturn\n}\n\n";
print "func show(id int, f func() string) { fmt.Printf(\"%04d %s\\n\", id, f()) }\n\n";
my @ids;
for my $u (1 .. $count) { my $id = sprintf("%04d", $u); push @ids, $id;
  my $mode = pick(qw(defer defer defer defer defer defer go go go plain)); my $kw = $mode eq 'plain' ? '' : "$mode "; my $dch = $mode eq 'go' ? 'd' : 'nil';
  my $lit = "T{id: 1, log: &sb, d: $dch}"; my (@setup, $call, $rmut); my $rk = r(20); my $name = pick(sort keys %meth); my $args = args_for($name);
  if ($name eq 'Mi' && r(4) == 0) { $args = 'two()' } elsif ($name eq 'Mb' && r(5) == 0) { $args = 'bytes3()' } elsif ($name eq 'Mmix3' && r(2)) { $args = 'mix3()' }
  if ($rk == 0) { @setup = ("t := $lit"); $call = "t.$name($args)"; $rmut = 't.id = 2' }
  elsif ($rk == 1) { @setup = ("p := &$lit"); $call = "p.$name($args)"; $rmut = 'p.id = 2' }
  elsif ($rk == 2) { @setup = ("h := struct{ t T }{$lit}"); $call = "h.t.$name($args)"; $rmut = 'h.t.id = 2' }
  elsif ($rk == 3) { @setup = ("ts := []T{$lit}"); $call = "ts[0].$name($args)"; $rmut = 'ts[0].id = 2' }
  elsif ($rk == 4) { @setup = ("m := map[string]T{\"k\": $lit}"); $call = "m[\"k\"].$name($args)"; $rmut = "m[\"k\"] = T{id: 2, log: &sb, d: $dch}" }
  elsif ($rk == 5) { $call = "mkT(1, &sb, $dch).$name($args)" }
  elsif ($rk == 6) { $call = "$lit.$name($args)" }
  elsif ($rk == 7) { @setup = ("e := E{T: $lit, extra: 5}"); $call = "e.$name($args)"; $rmut = 'e.id = 2' }
  elsif ($rk == 8) { @setup = ("e := EP{T: &$lit}"); $call = "e.$name($args)"; $rmut = 'e.T.id = 2' }
  elsif ($rk == 9) { @setup = ("p := &$lit"); $call = "(*p).$name($args)"; $rmut = 'p.id = 2' }
  elsif ($rk == 10) { @setup = ("e := E2{E{T: $lit}}"); $call = "e.$name($args)"; $rmut = 'e.id = 2' }
  elsif ($rk == 11) { $name = pick(@im); $args = args_for($name); @setup = ("t := $lit", "var i IM = t"); $call = "i.$name($args)"; $rmut = 't.id = 2' }
  elsif ($rk == 12) { @setup = ("t := $lit", "f := t.$name"); $call = "f($args)"; $rmut = 't.id = 2' }
  elsif ($rk == 13) { @setup = ("t := $lit"); $call = "T.$name(t" . ($args eq '' ? '' : ", $args") . ")"; $rmut = 't.id = 2'; $call = "t.$name($args)" if $args =~ /^(two|bytes3|mix3)\(\)$/ }
  elsif ($rk == 14 || $rk == 15) { my $x = pick('byte', 'Str', 'any', 'float64', '*int', 'B', 'Dur', 'int64'); my @a = map { pick(@{$pool{$x}}) } 1 .. (1 + pick(0, 1, 2, 3));
    @setup = ("g := G[$x]{id: 1, log: &sb, d: $dch}"); $call = "g.M(" . join(', ', @a) . ")"; $rmut = 'g.id = 2' }
  elsif ($rk == 16) { my @a = map { pick(@{$pool{'byte'}}) } 1 .. pick(0, 1, 2, 3); $call = pick('xs', 'Str("lit")', 'cst') . ".Rec(" . join(', ', '&sb', $dch, @a) . ")" }
  elsif ($rk == 17) { my @a = map { pick(@{$pool{'Str'}}) } 1 .. pick(1, 2, 3); $call = pick('xs', 'Str("lit")') . ".RecS(" . join(', ', '&sb', $dch, @a) . ")" }
  elsif ($rk == 18) { @setup = ("e := &E{T: $lit}"); $call = "e.$name($args)"; $rmut = 'e.id = 2' }
  else { @setup = ("ts := [2]T{$lit, $lit}", "k := 1"); $call = "ts[k].$name($args)"; $rmut = 'ts[1].id = 2; k = 0' }
  my $loop = ($mode eq 'defer' && $name eq 'Mi' && $args !~ /two/ && r(3) == 0); $call =~ s/\.Mi\([^,)]+/.Mi(i/ if $loop;
  my $text = join(' ', @setup, $call); my %used; for my $n (@order) { $used{$n} = 1 if $text =~ /(?<![\w"])\Q$n\E(?![\w"(])/ } $used{n} = 1 if $used{pn};
  print "func u$id() string {\n\tvar sb []string\n"; print "\td := make(chan bool, 4)\n" if $mode eq 'go'; print "\tfunc() {\n";
  print "\t\t$decl{$_}\n" for grep { $used{$_} } @order; print "\t\t$_\n" for @setup;
  if ($loop) { print "\t\tfor i := 0; i < 2; i++ {\n\t\t\t$kw$call\n\t\t}\n" } else { print "\t\t$kw$call\n" }
  print "\t\t$rmut\n" if defined $rmut; for my $n (grep { $used{$_} } @order) { next if $mode eq 'go' && $shared{$n}; print "\t\t$mut{$n}\n" }
  print "\t\t<-d\n" if $mode eq 'go'; print "\t}()\n\treturn join(sb)\n}\n\n";
}
print "func main() {\n"; print "\tshow(" . ($_ + 0) . ", u$_)\n" for @ids; print "}\n";
