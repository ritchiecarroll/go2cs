// Guards a constraint shape witness minted in one package for another package's pointer type whose methods are
// declared in a different C# namespace (client-go tools/cache's Object over *metav1.ObjectMeta), beside a second
// package named v1 whose Pod promotes those methods from an embedded metav1.ObjectMeta (k8s.io/api core/v1). The
// events package mints another beside imports that shadow names its package_info.cs writes.
package main

import (
	"fmt"

	"WitnessForeignMethodHost/client/tools/cache"
	"WitnessForeignMethodHost/client/tools/events"
)

func main() {
	fmt.Println(cache.Run())
	fmt.Println(events.Run())
}
