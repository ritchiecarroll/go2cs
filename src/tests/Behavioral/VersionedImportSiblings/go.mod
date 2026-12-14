module go2cs/VersionedImportSiblings

go 1.23

require (
	vlib/v2 v2.0.0
	vlib/v3 v3.0.0
	ylib.v2 v0.0.0
	ylib.v3 v0.0.0
)

replace vlib/v2 => ./vlib2

replace vlib/v3 => ./vlib3

replace ylib.v2 => ./ylib2

replace ylib.v3 => ./ylib3
