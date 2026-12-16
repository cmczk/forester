package desktop

import (
	"html"

	"changeme/frontend"
	"changeme/internal/project"
)

func encodeHTML(work project.Text) ([]byte, error) {
	title := html.EscapeString(work.Title)
	return []byte(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="script-src 'none'; object-src 'none'; frame-src 'none'; base-uri 'none'">
<title>` + title + `</title>
<style>
` + frontend.ExportTypographyCSS() + `</style>
</head>
<body class="writing-typography">
<h1>` + title + `</h1>
` + work.HTML + `
</body>
</html>
`), nil
}
