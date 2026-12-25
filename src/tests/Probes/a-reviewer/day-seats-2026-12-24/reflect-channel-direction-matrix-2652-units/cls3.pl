# usage: cls3.pl go pub base seat 'CLASS | CLASS | CLASS' : units of that cross class, grouped by kind of slot; one example with all four answers a kind
use strict; my ($g, $p, $b, $s, $want) = @ARGV; my (%G, @o, @arm);
sub rd { my %h; open my $f, '<', $_[0] or return \%h; while (<$f>) { s/\r?\n$//; $h{$1} = $2 if /^\d+ (.*?): (.*)$/ } \%h }
open my $f, '<', $g; while (<$f>) { s/\r?\n$//; if (/^\d+ (.*?): (.*)$/) { $G{$1} = $2; push @o, $1 } } @arm = map { rd($_) } $p, $b, $s;
sub cls { my ($go, $v) = @_; return 'none' unless defined $v; return 'same' if $v eq $go; my $gp = ($go =~ /^PANIC/) ? 1 : 0; my $vp = ($v =~ /^PANIC/) ? 1 : 0; $gp && $vp ? 'text' : $gp ? 'THROUGH' : $vp ? 'REFUSED' : 'value' }
my (%k, %ex); for my $l (@o) { next unless join(' | ', map { cls($G{$l}, $_->{$l}) } @arm) eq $want; my ($pair, $kind) = split /; /, $l, 2; push @{$k{$kind}}, $pair; $ex{$kind} //= $l }
for my $kind (sort keys %k) { printf "%-40s %3d: %s\n", $kind, scalar @{$k{$kind}}, join(', ', @{$k{$kind}}); my $l = $ex{$kind}; print "      go:   $G{$l}\n      pub:  $arm[0]{$l}\n      base: $arm[1]{$l}\n      seat: $arm[2]{$l}\n" }
