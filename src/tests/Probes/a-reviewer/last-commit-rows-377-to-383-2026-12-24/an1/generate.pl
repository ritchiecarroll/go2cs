# usage: angen.pl seed count > main.go -- units of a variable of every integer type against constant arithmetic of
# LITERALS (masks, wide constants), in the binary and assignment forms. Units Go rejects are dropped by androp.pl.
use strict; my ($seed, $count) = @ARGV; srand($seed);
my @types = qw(uint64 uint uintptr uint32 uint16 uint8 int64 int int32 int16 int8 U64 UP U32 U16 B8 I64 I32 I16 I8);
my @masks = ('7', '(7)', '1<<3 - 1', '(1<<3 - 1)', '1<<7 - 1', '1<<8 - 1', '1<<15 - 1', '1<<16 - 1', '1<<31 - 1', '1 << 31', '1<<32 - 1',
  '1 << 32', '1<<40 - 1', '1<<63 - 1', '1 << 63', '1<<64 - 1', '0xFF', '0xFFFF', '0xFFFFFFFF', '0xFF << 8', '0xF0 | 0x0F', '3 * 5',
  '1<<4 + 1<<2', '-1', '6 / 2', '255 % 16', '^7', '-(1 << 7)', '1<<15 | 1<<3', '(1<<31 - 1) * 2', '1<<5 - 1<<2', '0x7F &^ 0x0F');
my @forms = ('x &^ M', 'x &^ (M)', 'x & M', 'x | M', 'x ^ M', 'x + (M)', 'x - (M)', 'x * (M)', 'x % (M)', 'x / (M)', 'M &^ x', '(M) - x',
  'x == M', 'x < M', 'x >= (M)', 'x &^= M', 'x -= M', 'x += M', 'x |= M', 'x ^= M', 'x &= M', 'x *= M', 'x %= M');
my @all; for my $t (@types) { for my $m (@masks) { for my $f (@forms) { push @all, [$t, $m, $f] } } }
for (my $i = $#all; $i > 0; $i--) { my $j = int(rand($i + 1)); @all[$i, $j] = @all[$j, $i] }
print "// Generated: a variable of each integer type against constant arithmetic of literals.\npackage main\n\nimport \"fmt\"\n\n";
print "type U64 uint64\ntype UP uintptr\ntype U32 uint32\ntype U16 uint16\ntype B8 uint8\ntype I64 int64\ntype I32 int32\ntype I16 int16\ntype I8 int8\n\n";
print "func show(id int, f func() string) { fmt.Printf(\"%04d %s\\n\", id, f()) }\n\n";
my $n = 0; my @ids;
for my $u (@all[0 .. $count - 1]) { my ($t, $m, $f) = @$u; $n++; my $id = sprintf("%04d", $n); push @ids, $id;
  (my $e = $f) =~ s/M/$m/; my $body;
  if ($f =~ /=$|= M$/ && $f !~ /==|>=/) { $body = "\t$e\n\treturn fmt.Sprint(x)" } else { $body = "\tr := $e\n\treturn fmt.Sprint(r)" }
  print "func u$id() string {\n\tx := $t(0x6D)\n\tx |= x << 7\n\tx |= x << 13\n\tx |= x << 29\n$body\n}\n\n" }
print "func main() {\n"; print "\tshow(" . ($_ + 0) . ", u$_)\n" for @ids; print "}\n";
