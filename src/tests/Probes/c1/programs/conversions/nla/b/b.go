package b

type RtAttr struct{ Len, Type uint16 }

type Msg struct{ Attr RtAttr }
