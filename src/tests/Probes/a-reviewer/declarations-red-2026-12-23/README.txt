Declarations that go2cs 1.26.11.1 builds and the train of 2026-12-23 did not (found by the declaration generator,
seeds 7, 8 and 22, then reduced by hand). Each folder is one Go module; go-output.txt is what `go run .` prints.

rh3  sixth find, CS1929. A defined type over another package's struct that has a generic struct embedded, where the
     promoted method comes through an unexported alias (X1) or a pointer to an unexported generic struct (X6).
     X7 and X8 are controls that build. Nothing is called. Red at every tree of the train that was tried.
rw4  seventh find, CS0102. A method of an embedded interface beside a deeper field of the same name, where the field
     lies below a defined type over an unexported struct. Red at every tree of the train that was tried.
rw1  the same with five neighbours (W1 to W6); in 1.26.11.1 W1, W2 and W4 are CS0102, at the train W2 and W3.
rk1  eighth find, CS1929, new with the commit that promotes a deep interface through the struct's own embed:
     a struct over another package's exported alias of an unexported defined type whose struct embeds an interface.
rk2  its bounds: K1 and K4 red at the train, K2, K3 and K5 build.
rk3  K2, K3 and K5 with calls of the promoted method: right at the train, not building in 1.26.11.1.
rm1  ninth find, CS1929 (fresh seed 25, after the cures of the sixth to eighth). A defined type over another
     package's struct whose method lies below that package's unexported struct and then a generic struct (Z1 by
     pointer, Z2 by value). Z3 to Z6 are controls that build. go2cs 1.26.11.1 builds all six.
