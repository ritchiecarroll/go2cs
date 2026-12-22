package mid

import "ForeignAliasPointerEmbed/impl"

// IP re-exports another package's struct under a new name.
type IP = impl.Plain

// IB re-exports an instance of another package's generic struct.
type IB = impl.Box[int]
