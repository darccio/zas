package zas

import (
	"errors"
	"html/template"
	"os"
	"strings"
	"testing"
)

func TestEmbedOperationBudgetAcrossRenderPasses(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("footer.html", []byte("<footer>footer</footer>"), 0o644); err != nil {
		t.Fatal(err)
	}
	const tag = `<embed src="footer.html" type="text/html">`
	if err := os.WriteFile("partial.html", []byte("<section>"+tag+"</section>"), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := &Generator{
		Config:    DefaultConfig(),
		Layout:    template.Must(template.New("layout").Parse("<body>{{.Body}}\n" + tag + "</body>")),
		NoPlugins: true,
	}
	data := &ZasData{Path: "/index.html"}
	// The twin includes a nested footer and the HTML body has a direct
	// footer. The layout must share the budget for those three operations.
	data.embeds.operations = maxEmbedOperations - 3
	twin, err := gen.expandMarkdownEmbeds([]byte(strings.Replace(tag, "footer.html", "partial.html", 1)), data, ".", 0, true)
	if err != nil || !strings.Contains(string(twin), "<footer>") {
		t.Fatalf("Markdown expansion = %q, %v", twin, err)
	}
	doc, err := gen.parseAndReplace(strings.NewReader(tag), data, headDropped)
	if err != nil || doc.Find("footer").Length() != 1 {
		t.Fatalf("body expansion did not insert its footer: %v", err)
	}
	if err := gen.Generate("index.md", data); err == nil || !strings.Contains(err.Error(), "embed operation budget") {
		t.Fatalf("layout error = %v, want operation budget error", err)
	}
	if _, err := os.Stat(gen.BuildDeployPath(data.Path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed layout should not publish a page; stat error = %v", err)
	}
}

func TestEmbedByteBudgetBeforeInsertion(t *testing.T) {
	t.Chdir(t.TempDir())
	const partial = "<p>footer</p>"
	if err := os.WriteFile("footer.html", []byte(partial), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := &Generator{Config: ConfigSection{"mimetypes": ConfigSection{"text/html": "html"}}}
	const tag = `<embed src="footer.html" type="text/html">`
	for _, remaining := range []int{len(partial) - 1, len(partial)} {
		data := &ZasData{}
		data.embeds.bytes = maxEmbedBytes - remaining
		doc, err := gen.parseAndReplace(strings.NewReader(tag), data, headDropped)
		if !errors.Is(err, errEmbedBytes) {
			t.Fatalf("HTML expansion with %d bytes left: %v, want byte budget error", remaining, err)
		}
		if doc != nil && doc.Find("p").Length() != 0 {
			t.Fatal("over-budget fragment was inserted")
		}
		data = &ZasData{}
		data.embeds.bytes = maxEmbedBytes - remaining
		if _, err := gen.expandMarkdownEmbeds([]byte(tag), data, ".", 0, true); !errors.Is(err, errEmbedBytes) {
			t.Fatalf("Markdown expansion with %d bytes left: %v, want byte budget error", remaining, err)
		}
	}
}
