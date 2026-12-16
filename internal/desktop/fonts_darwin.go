//go:build !server

package desktop

/*
#cgo LDFLAGS: -framework CoreText -framework CoreFoundation
#include <CoreText/CoreText.h>

static CFStringRef fontFamily(CFArrayRef families, CFIndex index) {
	return (CFStringRef)CFArrayGetValueAtIndex(families, index);
}
*/
import "C"

import (
	"errors"
	"unsafe"

	"changeme/internal/i18n"
)

func systemFontFamilies() ([]string, error) {
	names := C.CTFontManagerCopyAvailableFontFamilyNames()
	if names == 0 {
		return nil, errors.New(i18n.Text("native_core_text_no_fonts"))
	}
	defer C.CFRelease(C.CFTypeRef(names))

	count := C.CFArrayGetCount(names)
	families := make([]string, 0, int(count))
	for index := C.CFIndex(0); index < count; index++ {
		name := C.fontFamily(names, index)
		length := C.CFStringGetMaximumSizeForEncoding(C.CFStringGetLength(name), C.kCFStringEncodingUTF8) + 1
		if length <= 1 {
			continue
		}
		buffer := make([]byte, int(length))
		start := (*C.char)(unsafe.Pointer(&buffer[0]))
		if C.CFStringGetCString(name, start, length, C.kCFStringEncodingUTF8) != 0 {
			families = append(families, C.GoString(start))
		}
	}
	return families, nil
}
