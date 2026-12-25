# usage: perl wordcmp.pl go.txt base.txt new.txt -- per unit line, word by word: right before and wrong now, wrong before and right now.
sub rd { my %h; open(my $f, "<", $_[0]) or die "$_[0]"; while (<$f>) { s/\r?\n$//; $h{$1} = $2 if /^(\d{4}) (.*)$/ } \%h }
my ($g, $b, $n) = map { rd($_) } @ARGV; my ($reg, $fix, $still, $ok, $miss) = (0, 0, 0, 0, 0);
for my $id (sort keys %$g) {
  my @gw = split / /, $g->{$id}; my @bw = split / /, ($b->{$id} // ""); my @nw = split / /, ($n->{$id} // "");
  if (!defined $n->{$id}) { print "$id: line missing now (before: ", (defined $b->{$id} ? "present" : "missing"), ")\n"; $miss++; next }
  if (@nw != @gw) { print "$id: word count differs now\n"; next }
  my ($r, $f, $s) = (0, 0, 0);
  for my $i (0 .. $#gw) { my $bo = (@bw == @gw && $bw[$i] eq $gw[$i]); my $no = ($nw[$i] eq $gw[$i]);
    if ($bo && !$no) { $r++; print "$id: REGRESSED word $i: go=$gw[$i] now=$nw[$i]\n" if $r <= 3 } elsif (!$bo && $no) { $f++ } elsif (!$no) { $s++ } else { $ok++ } }
  $reg += $r; $fix += $f; $still += $s; print "$id: fixed=$f still-wrong=$s regressed=$r\n";
}
print "TOTAL right-both=$ok fixed=$fix still-wrong=$still regressed=$reg missing-lines=$miss\n";
