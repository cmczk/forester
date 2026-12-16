package frontend

import (
	_ "embed"
	"encoding/base64"
	"strings"
)

//go:embed public/writing-typography.css
var writingTypography string

//go:embed public/Inter-Medium.ttf
var interMedium []byte

//go:embed "Inter Font License.txt"
var interLicense string

// ExportTypographyCSS returns the writing stylesheet with the font embedded
// so the exported document can be opened on its own.
func ExportTypographyCSS() string {
	fontURL := "data:font/ttf;base64," + base64.StdEncoding.EncodeToString(interMedium)
	return "/*\n" + interLicense + "*/\n" + strings.Replace(writingTypography, "./Inter-Medium.ttf", fontURL, 1)
}
