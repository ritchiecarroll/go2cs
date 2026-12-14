// Guards a constraint shape witness minted in one package for another package's pointer type whose methods are
// declared in a different C# namespace (client-go tools/cache's Object over *metav1.ObjectMeta).
package main

import (
	"fmt"

	"WitnessForeignMethodHost/client/tools/cache"
)

func main() {
	fmt.Println(cache.Run())
}
