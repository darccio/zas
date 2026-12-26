package zas

import (
	"html/template"
	"os"
	"strings"
	"testing"
)

func TestEmbedBudgetSharedWithLayout(t *testing.T) {
	t.Chdir(t.TempDir())
	const embed = `<embed src="partial.html" type="text/html">`
	if err := os.WriteFile("partial.html", []byte("<b>partial</b>"), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := &Generator{
		Config:    ConfigSection{"mimetypes": ConfigSection{"text/html": "html"}},
		Layout:    template.Must(template.New("layout").Parse(`<footer>` + embed + `</footer>`)),
		NoPlugins: true,
	}
	data := &ZasData{Path: "/index.html", embedBudget: embedBudget{expansions: maxEmbedExpansions - 1}}
	if _, err := gen.parseAndReplace(strings.NewReader(embed), data, headDropped); err != nil {
		t.Fatalf("last allowed embed: %v", err)
	}
	if err := gen.Generate("index.html", data); err == nil || !strings.Contains(err.Error(), "embed expansion limit") {
		t.Fatalf("layout embed: got %v, want expansion limit error", err)
	}
}

func TestEmbedByteLimits(t *testing.T) {
	t.Chdir(t.TempDir())
	const partial = "<b>partial</b>"
	if err := os.WriteFile("partial", []byte(partial), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := &Generator{Config: ConfigSection{"mimetypes": ConfigSection{"text/html": "html", "text/markdown": "markdown"}}}
	const htmlEmbed = `<embed src="partial" type="text/html">`
	for _, tc := range []struct {
		name   string
		embed  string
		budget embedBudget
		want   string
	}{
		{"cumulative reads", htmlEmbed + htmlEmbed, embedBudget{inputBytes: maxEmbedInputBytes - len(partial) - 1}, "embed input limit"},
		{"before insertion", htmlEmbed, embedBudget{outputBytes: maxEmbedOutputBytes - len(partial) + 1}, "embed output limit"},
		{"during Markdown conversion", `<embed src="partial" type="text/markdown">`, embedBudget{outputBytes: maxEmbedOutputBytes - 1}, "embed output limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := gen.parseAndReplace(strings.NewReader(tc.embed), &ZasData{embedBudget: tc.budget}, headDropped)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if doc.Find("embed").Length() != 1 {
				t.Fatal("the embed that exceeded the limit was removed")
			}
		})
	}
}

func TestMarkdownTwinEmbedBudget(t *testing.T) {
	t.Chdir(t.TempDir())
	const text = "short partial"
	if err := os.WriteFile("partial.md", []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := &Generator{Config: ConfigSection{"mimetypes": ConfigSection{"text/markdown": "markdown"}}}
	const embed = "<embed src=\"partial.md\" type=\"text/markdown\">\n\n"
	data := &ZasData{embedBudget: embedBudget{outputBytes: maxEmbedOutputBytes - len(text) - 1}}
	_, err := gen.expandMarkdownEmbeds([]byte(embed+embed), data, ".", 0, true)
	if err == nil || !strings.Contains(err.Error(), "embed output limit") {
		t.Fatalf("got %v, want output limit error", err)
	}
}
