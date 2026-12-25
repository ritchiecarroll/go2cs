# usage: tab15.pl go.txt arm.txt [arm2.txt ...] : pw15's units, one row a source, one column an operation; a cell is
# plain/after-a-collection for each arm in turn, arms separated by a space. k as Go, W wrong, r refused, D died, - not run
use strict; my ($g, @arms) = @ARGV; my (%G, @src, %seen, %num); my @A;
my @ops = ('load', 'atomic load', 'store', 'atomic store', 'swap', 'compare and swap', 'load as uintptr', 'store as uintptr');
my $opre = join '|', map { quotemeta } sort { length $b <=> length $a } @ops;
open my $fh, '<', $g or die; while (<$fh>) { s/\r?\n$//; if (/^(\d+) ([^:]*): (.*)$/) { $G{$2} = $3; $num{int $1} = $2; my $l = $2; if ($l =~ /^(.*), (?:$opre)(?:, after a collection)?$/) { push @src, $1 unless $seen{$1}++ } } }
for my $a (@arms) { my %h; open my $f, '<', $a or do { push @A, \%h; next }; while (<$f>) { s/\r?\n$//;
  if (/^(\d{4}) rc=(\S+) (.*)$/) { my ($u, $rest) = ($1, $3); my $alive = $rest =~ /\d+ alive\|/; if ($rest =~ /^\d+ ([^:|]*): ([^|]*)\|/) { $h{$1} = $alive ? $2 : "DIED" } elsif (defined $num{int $u}) { $h{$num{int $u}} = 'DIED' } next }
  if (/^\d+ ([^:]*): (.*)$/) { $h{$1} = $2 } } push @A, \%h }
printf "%-66s %s\n", '', join(' ', map { sprintf '%-*s', 4 * @arms - 1, substr($_, 0, 4 * @arms - 1) } ('load', 'aload', 'store', 'astore', 'swap', 'cas', 'uload', 'ustore'));
for my $s (@src) { my @c; for my $op (@ops) { my @cell; for my $h (@A) { my $cell = ''; for my $suf ('', ', after a collection') { my $l = "$s, $op$suf"; my $v = $h->{$l}; $cell .= !defined $v ? '-' : $v eq $G{$l} ? 'k' : $v =~ /^DIED/ ? 'D' : $v =~ /^PANIC/ ? 'r' : 'W' } push @cell, join('/', split //, $cell) } push @c, join(' ', @cell) } printf "%-66s %s\n", $s, join(' ', @c) }
for my $l (grep { /^string bytes/ } sort keys %G) { printf "%-66s %s\n", $l, join(' ', map { my $v = $_->{$l}; !defined $v ? '-' : $v eq $G{$l} ? 'k' : $v =~ /^PANIC/ ? 'r' : 'W' } @A) }
