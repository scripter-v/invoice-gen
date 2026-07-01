package invoice

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRenderPDFUsesEmbeddedDefaultFonts(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-PDF-001",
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
	if err := RenderPDF(&out, *doc, PDFOptions{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("%PDF-")) {
		t.Fatalf("PDF output does not start with %%PDF-")
	}
}

func TestRenderPDFReportsUnreadableCustomFont(t *testing.T) {
	doc := loadTestDocument(t, `{
		"invoice_number": "T-PDF-002",
		"issue_date": "2026-07-01",
		"due_date": "2026-07-15",
		"seller": {"title": "Seller"},
		"bill_to": {"title": "Buyer"},
		"items": [
			{"description": "Service", "quantity": 1, "rate": 10}
		],
		"tax_rate": 0
	}`)

	err := RenderPDF(io.Discard, *doc, PDFOptions{FontPath: "/no/such/font.ttf"})
	if err == nil {
		t.Fatal("RenderPDF succeeded with an unreadable custom font")
	}
	if !strings.Contains(err.Error(), "is not readable") {
		t.Fatalf("error = %v, want unreadable font error", err)
	}
}
