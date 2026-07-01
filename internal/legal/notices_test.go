package legal

import (
	"strings"
	"testing"
)

func TestNoticesIncludesProjectFontAndDependencyLicenses(t *testing.T) {
	text := Notices("SIL OPEN FONT LICENSE test marker")

	for _, want := range []string{
		"MIT License",
		"invoice-gen contributors",
		"IBM Plex Sans",
		"IBMPlexSans-Regular.ttf",
		"SIL OPEN FONT LICENSE test marker",
		"IBMPlexSans-SemiBold.ttf",
		"IBMPlexSans-Bold.ttf",
		"github.com/go-pdf/fpdf",
		"The Go-PDF authors",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("Notices() does not contain %q", want)
		}
	}
}
