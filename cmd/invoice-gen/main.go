package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	embeddedexamples "github.com/scripter-v/invoice-gen/examples"
	"github.com/scripter-v/invoice-gen/internal/invoice"
	"github.com/scripter-v/invoice-gen/internal/legal"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	inputPath := flag.String("input", "", "JSON invoice data path, or - for stdin")
	outputPath := flag.String("output", "", "output path, or - for stdout")
	format := flag.String("format", "", "output format: pdf or html; default comes from -output extension")
	fontPath := flag.String("font", "", "TTF/TTC font path for PDF output")
	fontIndex := flag.Int("font-index", 0, "font face index for .ttc font collections")
	boldFontPath := flag.String("bold-font", "", "bold TTF/TTC font path for PDF output")
	boldFontIndex := flag.Int("bold-font-index", -1, "bold font face index for .ttc collections; -1 auto-selects 1 for TTC and 0 otherwise")
	sample := flag.Bool("sample", false, "print the default embedded example JSON and exit")
	exampleName := flag.String("example", "", "print an embedded example JSON by name and exit")
	listExamples := flag.Bool("list-examples", false, "list embedded example names and exit")
	licenses := flag.Bool("licenses", false, "print license and third-party notices and exit")
	flag.Parse()

	if *licenses {
		return printLicenses(os.Stdout)
	}
	if *listExamples {
		return printExampleNames(os.Stdout)
	}
	if *exampleName != "" {
		return printExample(os.Stdout, *exampleName)
	}
	if *sample {
		return printExample(os.Stdout, embeddedexamples.DefaultName)
	}

	if *inputPath == "" && flag.NArg() > 0 {
		*inputPath = flag.Arg(0)
	}
	if *outputPath == "" && flag.NArg() > 1 {
		*outputPath = flag.Arg(1)
	}
	if *inputPath == "" {
		return fmt.Errorf("pass -input invoice.json, or use -sample/-example to print an example")
	}

	doc, err := readDocument(*inputPath)
	if err != nil {
		return err
	}
	printWarnings(os.Stderr, doc.Warnings())

	outPath, outFormat, err := resolveOutput(*outputPath, *format, doc.InvoiceNumber)
	if err != nil {
		return err
	}

	if outPath != "-" {
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
	}

	switch outFormat {
	case "html":
		return writeOutput(outPath, func(w io.Writer) error {
			return invoice.RenderHTML(w, *doc)
		})
	case "pdf":
		return writeOutput(outPath, func(w io.Writer) error {
			return invoice.RenderPDF(w, *doc, invoice.PDFOptions{
				FontPath:      *fontPath,
				FontIndex:     *fontIndex,
				BoldFontPath:  *boldFontPath,
				BoldFontIndex: *boldFontIndex,
			})
		})
	}
	return nil
}

func resolveOutput(outputPath, format, invoiceNumber string) (string, string, error) {
	outFormat := strings.ToLower(strings.TrimSpace(format))
	if outFormat == "" {
		outFormat = "pdf"
		if outputPath != "" {
			outFormat = formatFromOutput(outputPath)
		}
	}
	if outFormat != "pdf" && outFormat != "html" {
		return "", "", fmt.Errorf("unsupported format %q; use pdf or html", outFormat)
	}

	outPath := outputPath
	if outPath == "" {
		outPath = defaultOutputPath(invoiceNumber, outFormat)
	}
	return outPath, outFormat, nil
}

func readDocument(path string) (*invoice.Document, error) {
	var r io.Reader
	var file *os.File
	if path == "-" {
		r = os.Stdin
	} else {
		var err error
		file, err = os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		r = file
	}
	doc, err := invoice.LoadJSON(r)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	return doc, nil
}

func writeOutput(path string, render func(io.Writer) error) error {
	if path == "-" {
		return render(os.Stdout)
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	if err := render(file); err != nil {
		return err
	}
	return file.Close()
}

func printWarnings(w io.Writer, warnings []string) {
	for _, warning := range warnings {
		fmt.Fprintln(w, "warning:", warning)
	}
}

func printExampleNames(w io.Writer) error {
	for _, name := range embeddedexamples.Names() {
		if _, err := fmt.Fprintln(w, name); err != nil {
			return err
		}
	}
	return nil
}

func printExample(w io.Writer, name string) error {
	data, err := embeddedexamples.Read(name)
	if err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		_, err = fmt.Fprintln(w)
	}
	return err
}

func printLicenses(w io.Writer) error {
	_, err := io.WriteString(w, legal.Notices(invoice.DefaultFontLicense()))
	return err
}

func formatFromOutput(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".html") {
		return "html"
	}
	return "pdf"
}

func defaultOutputPath(invoiceNumber, format string) string {
	ext := ".pdf"
	if format == "html" {
		ext = ".html"
	}
	return "Invoice " + safeFilename(invoiceNumber) + ext
}

func safeFilename(s string) string {
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "\n", " ", "\r", " ")
	s = strings.TrimSpace(replacer.Replace(s))
	if s == "" {
		return "invoice"
	}
	return s
}
