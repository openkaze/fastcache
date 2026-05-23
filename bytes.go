package vancache

import (
	"unsafe"
)

// bytesToString converts a byte slice to string without copying.
func bytesToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}
