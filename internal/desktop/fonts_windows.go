//go:build !server

package desktop

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dwriteCreateFactory = windows.NewLazySystemDLL("dwrite.dll").NewProc("DWriteCreateFactory")
	dwriteFactoryIID    = windows.GUID{Data1: 0xb859ee5a, Data2: 0xd838, Data3: 0x4b5b,
		Data4: [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
)

type fontUnknownVTable struct {
	queryInterface uintptr
	addRef         uintptr
	release        uintptr
}

type dwriteFactory struct {
	vtable *struct {
		fontUnknownVTable
		getSystemFontCollection uintptr
	}
}

type dwriteFontCollection struct {
	vtable *struct {
		fontUnknownVTable
		getFontFamilyCount uintptr
		getFontFamily      uintptr
	}
}

type dwriteFontFamily struct {
	vtable *struct {
		fontUnknownVTable
		getFontCollection uintptr
		getFontCount      uintptr
		getFont           uintptr
		getFamilyNames    uintptr
	}
}

type dwriteLocalizedStrings struct {
	vtable *struct {
		fontUnknownVTable
		getCount            uintptr
		findLocaleName      uintptr
		getLocaleNameLength uintptr
		getLocaleName       uintptr
		getStringLength     uintptr
		getString           uintptr
	}
}

func systemFontFamilies() ([]string, error) {
	if err := dwriteCreateFactory.Find(); err != nil {
		return nil, err
	}
	var factory *dwriteFactory
	result, _, _ := dwriteCreateFactory.Call(0, uintptr(unsafe.Pointer(&dwriteFactoryIID)), uintptr(unsafe.Pointer(&factory)))
	if int32(result) < 0 {
		return nil, fmt.Errorf("DWriteCreateFactory: HRESULT %#x", uint32(result))
	}
	defer syscall.SyscallN(factory.vtable.release, uintptr(unsafe.Pointer(factory)))

	var collection *dwriteFontCollection
	result, _, _ = syscall.SyscallN(factory.vtable.getSystemFontCollection, uintptr(unsafe.Pointer(factory)), uintptr(unsafe.Pointer(&collection)), 1)
	if int32(result) < 0 {
		return nil, fmt.Errorf("GetSystemFontCollection: HRESULT %#x", uint32(result))
	}
	defer syscall.SyscallN(collection.vtable.release, uintptr(unsafe.Pointer(collection)))

	count, _, _ := syscall.SyscallN(collection.vtable.getFontFamilyCount, uintptr(unsafe.Pointer(collection)))
	families := make([]string, 0, uint32(count))
	locale, _ := windows.UTF16FromString("en-us")
	for index := uint32(0); index < uint32(count); index++ {
		var family *dwriteFontFamily
		result, _, _ = syscall.SyscallN(collection.vtable.getFontFamily, uintptr(unsafe.Pointer(collection)), uintptr(index), uintptr(unsafe.Pointer(&family)))
		if int32(result) < 0 {
			continue
		}
		name := family.name(locale)
		syscall.SyscallN(family.vtable.release, uintptr(unsafe.Pointer(family)))
		families = append(families, name)
	}
	return families, nil
}

func (family *dwriteFontFamily) name(locale []uint16) string {
	var names *dwriteLocalizedStrings
	result, _, _ := syscall.SyscallN(family.vtable.getFamilyNames, uintptr(unsafe.Pointer(family)), uintptr(unsafe.Pointer(&names)))
	if int32(result) < 0 {
		return ""
	}
	defer syscall.SyscallN(names.vtable.release, uintptr(unsafe.Pointer(names)))

	var index, found uint32
	result, _, _ = syscall.SyscallN(names.vtable.findLocaleName, uintptr(unsafe.Pointer(names)),
		uintptr(unsafe.Pointer(&locale[0])), uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&found)))
	if int32(result) < 0 || found == 0 {
		index = 0
	}

	var length uint32
	result, _, _ = syscall.SyscallN(names.vtable.getStringLength, uintptr(unsafe.Pointer(names)), uintptr(index), uintptr(unsafe.Pointer(&length)))
	if int32(result) < 0 {
		return ""
	}
	buffer := make([]uint16, length+1)
	result, _, _ = syscall.SyscallN(names.vtable.getString, uintptr(unsafe.Pointer(names)), uintptr(index),
		uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	if int32(result) < 0 {
		return ""
	}
	return windows.UTF16ToString(buffer)
}
