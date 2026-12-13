package snvlib

import "bytes"

// Buffer is named like the struct it embeds by VALUE, from another package: klog's internal/buffer.Buffer shape. The
// converter spells the embedded member ΔBuffer (a struct cannot carry a member named like itself), and a consumer that
// converts *Buffer to an interface must still find the promoted methods through that member.
type Buffer struct {
	bytes.Buffer
	Tmp [64]byte // temporary byte array for creating headers.
}

// Buf is the control: the same embed under a type name that does not collide.
type Buf struct {
	bytes.Buffer
}
