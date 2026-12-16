package desktop

import (
	"html"
	"strings"

	"changeme/internal/project"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	htmlnode "golang.org/x/net/html"
)

func encodeMarkdown(text project.Text) ([]byte, error) {
	conv := converter.NewConverter(converter.WithPlugins(
		base.NewBasePlugin(),
		commonmark.NewCommonmarkPlugin(),
		strikethrough.NewStrikethroughPlugin(),
	))
	// Markdown has no underline syntax. Preserve the mark using inline HTML.
	conv.Register.RendererFor("u", converter.TagTypeInline, renderUnderline, converter.PriorityStandard)
	source := "<h1>" + html.EscapeString(text.Title) + "</h1>" + text.HTML
	data, err := conv.ConvertReader(strings.NewReader(source))
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func renderUnderline(ctx converter.Context, w converter.Writer, node *htmlnode.Node) converter.RenderStatus {
	w.WriteString("<u>")
	ctx.RenderChildNodes(ctx, w, node)
	w.WriteString("</u>")
	return converter.RenderSuccess
}
