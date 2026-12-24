package option

import "ZeroSizeEmbedOfOtherPackage/option/adapter"

type ClientOption interface{ Apply(*adapter.Settings) }

// Marker embeds the empty struct once more, so its methods lie two levels down for whoever embeds Marker.
type Marker struct{ adapter.Embeddable }
