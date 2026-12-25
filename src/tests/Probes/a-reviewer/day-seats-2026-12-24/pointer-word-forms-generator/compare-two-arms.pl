# usage: cmp3.pl go.txt armA.txt armB.txt [nameA nameB] [max labels]
# Every unit ("N label: result") of Go's output is classed on two arms: ok, WRONG (another answer, silent), panic
# (refused, the message kept), DIED (the per-unit runner saw no "alive" line), none. Prints the transitions A -> B with
# their labels. Reads whole-run outputs and the per-unit runner's lines alike.
use strict; my ($g, $a, $b, $na, $nb, $max) = @ARGV; $na //= 'A'; $nb //= 'B'; $max //= 12; my (%G, %A, %B, @order, %num);
sub rd { my ($f, $h, $keep) = @_; open my $fh, '<', $f or return; while (<$fh>) { s/\r?\n$//;
  if (/^(\d{4}) rc=(\S+) (.*)$/) { my ($u, $rest) = ($1, $3); my $alive = $rest =~ /\d+ alive\|/; if ($rest =~ /^\d+ ([^:|]*): ([^|]*)\|/) { $h->{$1} = $alive ? $2 : "DIED after: $2" } elsif ($rest !~ /^\d+ alive/ && defined $num{int $u}) { $h->{$num{int $u}} = "DIED" } next }
  if (/^(\d+) ([^:]*): (.*)$/) { $h->{$2} = $3; if ($keep) { push @order, $2; $num{int $1} = $2 } } } }
rd($g, \%G, 1); rd($a, \%A); rd($b, \%B);
sub cls { my ($v, $go) = @_; return 'none' unless defined $v; return 'ok' if $v eq $go; return 'DIED' if $v =~ /^DIED/; return 'panic' if $v =~ /^PANIC/; 'WRONG' }
my (%t, %msg);
for my $l (@order) { my $ca = cls($A{$l}, $G{$l}); my $cb = cls($B{$l}, $G{$l}); push @{ $t{"$na $ca -> $nb $cb"} }, $l;
  if ($cb eq 'panic') { my $m = $B{$l}; $m =~ s/0x[0-9a-f]+/0xN/g; $m = substr($m, 6, 90); $msg{"$na $ca -> $nb $cb"}{$m}++ } }
for my $k (sort keys %t) { my @l = @{ $t{$k} }; printf "%s (%d): %s%s\n", $k, scalar @l, join('; ', @l[0 .. ($#l < $max - 1 ? $#l : $max - 1)]), @l > $max ? '; ...' : '';
  if ($msg{$k}) { print "     \"$_\" x$msg{$k}{$_}\n" for sort keys %{ $msg{$k} } } }
