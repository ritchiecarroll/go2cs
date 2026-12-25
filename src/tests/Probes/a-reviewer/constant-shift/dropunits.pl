# usage: perl dropunits.pl ids.txt < main.go > main.go -- leaves the listed units (u0001 ...) out: their functions and show lines.
my %bad; open(F, "<", $ARGV[0]) or die; while (<F>) { $bad{$1} = 1 if /(u\d{4})/ } close F;
my $skip = 0;
while (my $l = <STDIN>) {
  if ($l =~ /^func (u\d{4})\(\) string \{/ && $bad{$1}) { $skip = 1; next }
  if ($skip) { if ($l =~ /^\}/) { $skip = 2 } elsif ($skip == 2) { $skip = 0 if $l !~ /^\s*$/; next if $skip } next if $skip }
  next if $l =~ /^\tshow\(\d+, (u\d{4})\)/ && $bad{$1};
  print $l;
}
