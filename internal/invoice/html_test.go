package invoice

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderHTMLUsesRemoteFontStylesheet(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-HTML-001",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Service", "quantity": 1, "rate": 10}
		],
		"tax_rate": 0
	}`)

	var out bytes.Buffer
	if err := RenderHTML(&out, *doc); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;600;700&display=swap",
		`font-family: "IBM Plex Sans", Arial, Helvetica, sans-serif`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("HTML output does not contain %q", want)
		}
	}
}
