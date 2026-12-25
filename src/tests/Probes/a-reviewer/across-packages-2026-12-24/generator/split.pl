# usage: split.pl module out-dir < single-package main.go -- writes out-dir/main.go, lib/lib.go and mid/mid.go: the types, their
# methods and constants in package lib, the embedding types and derived constants in package mid, the units in package main.
use strict; my ($mod, $out) = @ARGV; my @lines = <STDIN>; my $first = 0; $first++ while $first < @lines && $lines[$first] !~ /^func u\d{4}\(/;
my @head = @lines[0 .. $first - 1]; my @units = @lines[$first .. $#lines];
if ($ARGV[2]) { open(H, "<", $ARGV[2]) or die; my @h = <H>; close H; my $f = 0; $f++ while $f < @h && $h[$f] !~ /^func u\d{4}\(/; @head = @h[0 .. $f - 1] }
my %ren = (cs => 'Cs', cst => 'Cst', c8 => 'C8', cb => 'Cb', ci => 'Ci', cf => 'Cf', cr => 'Cr', sh => 'Sh', mkT => 'MkT', two => 'Two', bytes3 => 'Bytes3', mix3 => 'Mix3');
my %libname = map { $_ => 1 } qw(Str B Dur N P T G IM Rec P2 Sec); my %midname = map { $_ => 1 } qw(E EP E2);
sub code { my ($c, $q) = @_;   # one piece of a line outside string and rune literals
  $c =~ s/\bid:/ID:/g; $c =~ s/\blog:/Log:/g; $c =~ s/\bd:/D:/g; $c =~ s/\bextra:/Extra:/g; $c =~ s/\.id\b/.ID/g; $c =~ s/\.log\b/.Log/g; $c =~ s/\.d\b/.D/g;
  $c =~ s/\.\.\./\x02/g; $c =~ s/(?<![\w.])T(?=:)/\x01/g;   # the embedded field's key in E{T: ...}
  $c =~ s/(?<![\w.])([A-Za-z_]\w*)\b/exists $ren{$1} ? "$q$ren{$1}" : $libname{$1} ? "$q$1" : ($midname{$1} && $q ne '') ? "mid.$1" : $1/ge;
  $c =~ s/\x01/T/g; $c =~ s/\x02/.../g;
  return $c }
sub line { my ($l, $q) = @_; my $o = ''; while ($l =~ /\G((?:[^"'`]+)|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)+'|`[^`]*`|.)/gs) { my $p = $1; $o .= ($p =~ /^["'`]/ ? $p : code($p, $q)) } return $o }
mkdir "$out/lib"; mkdir "$out/mid";
open(L, ">", "$out/lib/lib.go") or die; print L "// The types, their methods and their constants.\npackage lib\n\nimport \"fmt\"\n\n"; my $skip = 0; my $inimp = 0; my $block = '';
for (@head) { next if /^\/\/ Generated|^package main/; if (/^import \(/) { $inimp = 1; next } if ($inimp) { $inimp = 0 if /^\)/; next }
  if (/^type (E|EP|E2) struct|^func (join|show)\(/) { $skip = (/\{\s*$/ ? 1 : 0); next } if ($skip) { $skip = 0 if /^}/; next }
  my $t = line($_, ''); $t =~ s/^\tid(\s+)int/\tID$1int/; $t =~ s/^\tlog(\s+)\*/\tLog$1*/; $t =~ s/^\td(\s+)chan/\tD$1chan/;
  $t =~ s/^func rec\(Log:/func rec(log:/; $t =~ s/\b([tg])\.id\b/$1.ID/g; print L $t }
print L "\ntype Rec struct {\n\tF8   byte\n\tFI   int\n\tF64  int64\n\tFF32 float32\n\tFF   float64\n\tFS   Str\n\tFstr string\n\tFB   B\n\tFR   rune\n\tFU16 uint16\n\tFD   Dur\n\tFC   complex64\n\tFA   any\n\tFP   *int\n\tFSl  []int\n\tFM   map[string]int\n\tFFn  func() int\n\tFSt  fmt.Stringer\n\tFE   error\n}\n\ntype P2 struct {\n\tA byte\n\tS Str\n\tD Dur\n\tX any\n\tF float32\n}\n" unless grep { /^type Rec struct/ } @head;
close L;
open(M, ">", "$out/mid/mid.go") or die; print M "// Types that embed the first package's, and constants derived from its constants.\npackage mid\n\nimport \"$mod/lib\"\n\n";
print M "type E struct {\n\tlib.T\n\tExtra int\n}\n\ntype EP struct{ *lib.T }\n\ntype E2 struct{ E }\n\nconst Twice = lib.Ci * 2\nconst MSec = 2 * lib.Sec\nconst Greeting lib.Str = \"hi\"\nconst Flag = lib.Cb && true\nconst Word = lib.Cs + \"w\"\nconst Letter = lib.Cr + 1\n"; close M;
open(O, ">", "$out/main.go") or die; print O "// Generated: the units of one package, with its types in two others.\npackage main\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n\n\t\"$mod/lib\"\n\t\"$mod/mid\"\n)\n\nvar _ = errors.New\nvar _ = mid.Twice\nvar _ = lib.Ci\n\n";
print O "func join(sb []string) (s string) {\n\tfor i, x := range sb {\n\t\tif i > 0 {\n\t\t\ts += \"|\"\n\t\t}\n\t\ts += x\n\t}\n\treturn\n}\n\nfunc show(id int, f func() string) { fmt.Printf(\"%04d %s\\n\", id, f()) }\n\n";
print O line($_, 'lib.') for @units; close O;
