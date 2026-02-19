package handler

import (
	"testing"
	"unsafe"
)

func TestGenerateShortPath(t *testing.T) {
	shortPath := GenerateShortPath()
	t.Log(shortPath)
	if len(shortPath) != shortPathLen {
		t.Errorf("generateShortPath returned wrong length")
	}
	strData := unsafe.StringData(shortPath)
	for i := 0; i < shortPathLen; i++ {
		ptr := unsafe.Add(unsafe.Pointer(strData), unsafe.Sizeof(*strData)*uintptr(i))
		v := *(*byte)(ptr)
		if v < 65 || v > 122 || (v > 90 && v < 97) {
			t.Errorf("generateShortPath returned wrong value")
		}
	}
}
