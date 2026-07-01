package examples

import (
	"bytes"
	"testing"

	"github.com/scripter-v/invoice-gen/internal/invoice"
)

func TestEmbeddedExamplesLoad(t *testing.T) {
	names := Names()
	if len(names) != 3 {
		t.Fatalf("Names() = %v, want 3 examples", names)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			data, err := Read(name)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := invoice.LoadJSON(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := doc.MakeView(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDefaultExampleIsEmbedded(t *testing.T) {
	data, err := Read("")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"invoice_number": "DEMO-USD-001"`)) {
		t.Fatalf("default example does not look like %s", DefaultName)
	}
}
