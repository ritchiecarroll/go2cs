package opt

import "example.com/jd/opt/inner"

type ClientOption interface{ Apply(*inner.DialSettings) }
