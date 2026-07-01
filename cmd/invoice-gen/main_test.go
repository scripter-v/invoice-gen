package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestResolveOutputUsesFormatForDefaultExtension(t *testing.T) {
	path, format, err := resolveOutput("", "html", "DEMO-EUR-004")
	if err != nil {
		t.Fatal(err)
	}
	if path != "Invoice DEMO-EUR-004.html" || format != "html" {
		t.Fatalf("resolveOutput() = %q, %q; want html default output", path, format)
	}
}

func TestResolveOutputDefaultsToPDF(t *testing.T) {
	path, format, err := resolveOutput("", "", "INV-001")
	if err != nil {
		t.Fatal(err)
	}
	if path != "Invoice INV-001.pdf" || format != "pdf" {
		t.Fatalf("resolveOutput() = %q, %q; want pdf default output", path, format)
	}
}

func TestResolveOutputInfersFormatFromExplicitOutput(t *testing.T) {
	path, format, err := resolveOutput("preview.html", "", "INV-001")
	if err != nil {
		t.Fatal(err)
	}
	if path != "preview.html" || format != "html" {
		t.Fatalf("resolveOutput() = %q, %q; want explicit html output", path, format)
	}
}

func TestResolveOutputHonorsExplicitOutputPathWithExplicitFormat(t *testing.T) {
	path, format, err := resolveOutput("custom-name.pdf", "html", "INV-001")
	if err != nil {
		t.Fatal(err)
	}
	if path != "custom-name.pdf" || format != "html" {
		t.Fatalf("resolveOutput() = %q, %q; want explicit path and format", path, format)
	}
}

func TestResolveOutputRejectsUnsupportedFormat(t *testing.T) {
	if _, _, err := resolveOutput("", "txt", "INV-001"); err == nil {
		t.Fatal("resolveOutput accepted an unsupported format")
	}
}

func TestPrintLicensesIncludesEmbeddedNotices(t *testing.T) {
	var out bytes.Buffer
	if err := printLicenses(&out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"invoice-gen license and third-party notices",
		"IBM Plex Sans",
		"SIL OPEN FONT LICENSE",
		"github.com/go-pdf/fpdf",
		"MIT License",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("printLicenses() output does not contain %q", want)
		}
	}
}
