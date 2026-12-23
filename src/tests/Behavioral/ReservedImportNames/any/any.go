package any

// Any is a type of a package named like Go's any, as github.com/golang/protobuf/ptypes/any is.
type Any struct{ URL string }

func (a *Any) String() string { return "any:" + a.URL }
