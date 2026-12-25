# usage: lcmp.pl go.txt seat.txt base.txt : per unit (the text before the first " | "), who is as Go.
my @f = @ARGV; my @m;
for my $i (0..2) { open my $h, '<', $f[$i] or die "$f[$i]: $!"; while (<$h>) { s/\r?\n$//; my ($k) = /^(.*?) \| /; $k //= $_; $m[$i]{$k} = $_; push @order, $k if $i == 0; } }
my (%n, @rows);
for my $k (@order) {
  my $s = defined $m[1]{$k} ? ($m[1]{$k} eq $m[0]{$k} ? 'ok' : ($m[1]{$k} =~ /STOPPED/ ? 'stop' : 'WRONG')) : 'none';
  my $b = defined $m[2]{$k} ? ($m[2]{$k} eq $m[0]{$k} ? 'ok' : ($m[2]{$k} =~ /STOPPED/ ? 'stop' : 'WRONG')) : 'none';
  $n{"$s/$b"}++; push @rows, sprintf("%-28s first=%-5s second=%-5s", substr($k,0,28), $s, $b) if $s ne 'ok' || $b ne 'ok';
}
print join("  ", map { "$_: $n{$_}" } sort keys %n), "\n"; print "$_\n" for @rows;
