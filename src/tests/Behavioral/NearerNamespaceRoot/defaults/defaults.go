package defaults

import "NearerNamespaceRoot/meta"

var Version = meta.GroupVersion{Group: "apps", Version: "v1"}

func Owner() *meta.Meta { return &meta.Meta{Name: "owner"} }
