# usage: cmpg.pl go name=file ... [--show 'CLASS' n] [--by 'CLASS']: lines "key: value" by position; class of each arm against Go.
# same / REFUSED (Go runs, the arm panics) / THROUGH (Go panics, the arm runs) / text (both panic, other words) / value (both run, differ).
# --by lists, for one cross class, counts by sink operation and by source way.
use strict; my $g = shift @ARGV; my (@arms, @names, $show, $max, $by); while (@ARGV) { my $a = shift @ARGV; if ($a eq '--show') { $show = shift @ARGV; $max = shift @ARGV; next } if ($a eq '--by') { $by = shift @ARGV; next } my ($n, $f) = split /=/, $a, 2; push @names, $n; push @arms, $f }
sub rd { open my $f, '<', $_[0] or die "$_[0]"; my @l = map { s/\r?\n$//r } <$f>; \@l }
my $G = rd($g); my @V = map { rd($_) } @arms; my (%c, %ex, %b1, %b2, %b3);
for my $i (0 .. $#$G) { my ($k, $gv) = $G->[$i] =~ /^(.*?): (.*)$/ or next; my @cl; my @vals;
  for my $v (@V) { my $l = $v->[$i] // ''; my ($k2, $vv) = $l =~ /^(.*?): (.*)$/; $vv //= '(none)'; push @vals, $vv; my $gp = $gv =~ /^PANIC/ ? 1 : 0; my $vp = $vv =~ /^PANIC/ ? 1 : 0;
    push @cl, $vv eq $gv ? 'same' : $gp && $vp ? 'text' : $gp ? 'THROUGH' : $vp ? 'REFUSED' : 'value' }
  my $key = join ' | ', @cl; $c{$key}++;
  if ((defined $show && $key eq $show) || (defined $by && $key eq $by)) { push @{ $ex{$key} }, "$k\n      go: $gv\n" . join('', map { "      $names[$_]: $vals[$_]\n" } 0 .. $#vals);
    if ($k =~ /^S\d+ (.*?) holding (.*?), (.*?) -> (.*?), (.*)$/) { $b1{$5}++; $b2{$3}++; $b3{"$1 -> $4"}++ } } }
print join(' | ', @names), "\n"; printf "%6d  %s\n", $c{$_}, $_ for sort { $c{$b} <=> $c{$a} } keys %c;
if (defined $by) { print "=== $by, by operation\n"; printf "%6d  %s\n", $b1{$_}, $_ for sort { $b1{$b} <=> $b1{$a} } keys %b1; print "=== by the way the value was got\n"; printf "%6d  %s\n", $b2{$_}, $_ for sort { $b2{$b} <=> $b2{$a} } keys %b2; print "=== by declared type -> slot type\n"; my $n = 0; for (sort { $b3{$b} <=> $b3{$a} } keys %b3) { printf "%6d  %s\n", $b3{$_}, $_; last if ++$n >= 40 } }
if (defined $show) { my @e = @{ $ex{$show} // [] }; print "=== $show (", scalar(@e), ")\n"; print substr($_, 0, 700) for @e[0 .. ($max < @e ? $max : scalar @e) - 1] }
