embed-iface-twice, 2026-12-23: attack on 856bc00890 (on 51d09273a1): selectsThrough no longer counts a selection
through a direct field (an index path shorter than three) as the deep path's.

Sides: C = converter at 51d09273a1 (before the commit), D = converter at 856bc00890, one library tree (D's), Windows,
Debug, one build at a time. go1.txt in each folder is Go's output (three identical runs).

m5b  30 structs where every method of the interface is selected through one field: the shape in four orders, three
     levels, depth 0 and 2, depth 1 and 2, two interfaces sharing a method, an interface embedding the other, an
     unexported method of another package, an exported struct over an unexported one, generics. Emission identical
     C and D. 47 of 47 lines as Go at D.
m6b  21 structs where the struct, or a struct embed, declares one method of the interface itself (the partial
     shape, where forwarders are written): by pointer and by value, both orders, ambiguous at the direct depth,
     depth 1 and 2, deep only, depth 0 and 2, unexported method of another package, generic, the direct embed
     through an alias. C: 68 CS0111. D: builds, 45 of 45 lines as Go.
m7a  control: the unexported-method interface embedded directly only. As Go.
Older, the same on C and D (identical emission), none of them this commit's:
m7b  one interface below two struct embeds at depths 1 and 2, the nearer through an alias: forwarded twice, CS0111.
m7c  a field of the struct named as the interface embedded below: the forwarder binds the field, CS1929.
m7d  a method value of a method promoted from a directly embedded interface (struct declares another by pointer):
     CS1113. This is the line taken out of m6 to make m6b.
m5 -> m5b: `&g3` (pointer to a generic struct whose interface is only below a struct embed) into an interface
     variable: CS1929 in the generated code. Taken out to make m5b.
