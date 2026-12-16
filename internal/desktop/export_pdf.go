package desktop

import (
	"bytes"
	"errors"
	"html"
	"log"

	"changeme/internal/i18n"
	"changeme/internal/project"

	"github.com/benoitkugler/go-weasyprint"
	"github.com/benoitkugler/webrender/text"
	"github.com/benoitkugler/webrender/utils"
	"github.com/go-text/typesetting/fontscan"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
)

const pdfStyles = `
@font-face { font-family: "Go"; src: url(forester:go-regular); }
@font-face { font-family: "Go"; src: url(forester:go-bold); font-weight: bold; }
@font-face { font-family: "Go"; src: url(forester:go-italic); font-style: italic; }
@font-face { font-family: "Go"; src: url(forester:go-bold-italic); font-weight: bold; font-style: italic; }
@page { size: A4; margin: 20mm; }
body { margin: 0; font: 14pt/1.7 "Go", sans-serif; overflow-wrap: break-word; }
h1, h2, h3 { line-height: 1.2; break-after: avoid; }
h1 { font-size: 24pt; }
h2 { font-size: 20pt; }
h3 { font-size: 16pt; }
body > h1:first-child { margin-top: 0; }
p:empty::before { content: "\00a0"; }
pre { white-space: pre-wrap; }
`

func encodePDF(work project.Text) ([]byte, error) {
	fonts := fontscan.NewFontMap(log.Default())
	// The bundled fonts keep export working when the system font index is unavailable.
	_ = fonts.UseSystemFonts("")
	fontConfig := text.NewFontConfigurationGotext(fonts)
	title := html.EscapeString(work.Title)
	source := `<!doctype html><html><head><meta charset="utf-8"><title>` + title +
		`</title><style>` + pdfStyles + `</style></head><body><h1>` + title + `</h1>` + work.HTML + `</body></html>`
	var output bytes.Buffer
	if err := goweasyprint.HtmlToPdfOptions(&output, goweasyprint.InputString(source), "", fetchPDFFont,
		"print", nil, true, fontConfig, 1, nil); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// Rendering a work only fetches the fonts bundled with the application.
func fetchPDFFont(url string) (utils.RemoteRessource, error) {
	var data []byte
	switch url {
	case "forester:go-regular":
		data = goregular.TTF
	case "forester:go-bold":
		data = gobold.TTF
	case "forester:go-italic":
		data = goitalic.TTF
	case "forester:go-bold-italic":
		data = gobolditalic.TTF
	default:
		return utils.RemoteRessource{}, errors.New(i18n.Text("native_pdf_resource_unavailable"))
	}
	return utils.RemoteRessource{Content: bytes.NewReader(data), MimeType: "font/ttf"}, nil
}
