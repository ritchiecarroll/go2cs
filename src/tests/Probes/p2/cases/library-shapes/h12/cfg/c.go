package cfg

import "helm.sh/helm/ptime"

func Now() ptime.Time { return ptime.Time{N: 4} }
