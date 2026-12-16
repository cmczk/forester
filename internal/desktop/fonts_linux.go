//go:build !android && !server

package desktop

/*
#cgo pkg-config: fontconfig
#include <fontconfig/fontconfig.h>

static FcFontSet *availableFonts(void) {
	FcPattern *pattern = FcPatternCreate();
	FcObjectSet *fields = FcObjectSetBuild(FC_FAMILY, (char *)NULL);
	FcFontSet *fonts = NULL;
	if (pattern && fields) {
		fonts = FcFontList(NULL, pattern, fields);
	}
	if (fields) {
		FcObjectSetDestroy(fields);
	}
	if (pattern) {
		FcPatternDestroy(pattern);
	}
	return fonts;
}

static char *fontFamily(FcFontSet *fonts, int index) {
	FcChar8 *name;
	if (FcPatternGetString(fonts->fonts[index], FC_FAMILY, 0, &name) != FcResultMatch) {
		return NULL;
	}
	return (char *)name;
}
*/
import "C"

import (
	"errors"

	"changeme/internal/i18n"
)

func systemFontFamilies() ([]string, error) {
	fonts := C.availableFonts()
	if fonts == nil {
		return nil, errors.New(i18n.Text("native_fontconfig_no_fonts"))
	}
	defer C.FcFontSetDestroy(fonts)

	families := make([]string, 0, int(fonts.nfont))
	for index := C.int(0); index < fonts.nfont; index++ {
		if name := C.fontFamily(fonts, index); name != nil {
			families = append(families, C.GoString(name))
		}
	}
	return families, nil
}
