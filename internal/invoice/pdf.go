package invoice

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-pdf/fpdf"
)

type PDFOptions struct {
	FontPath      string
	FontIndex     int
	BoldFontPath  string
	BoldFontIndex int
}

const (
	pageWidth            = 612.0
	pageHeight           = 792.0
	rightColumnEdge      = 568.0
	pdfFontFamily        = "IBMPlexSans"
	pdfFontStyleSemiBold = "M"
)

func RenderPDF(w io.Writer, doc Document, opts PDFOptions) error {
	view, err := doc.MakeView()
	if err != nil {
		return err
	}
	fontBytes, semiBoldBytes, boldBytes, err := loadPDFFonts(opts)
	if err != nil {
		return err
	}

	pdf := fpdf.New("P", "pt", "Letter", "")
	pdf.SetTitle("Invoice "+doc.InvoiceNumber, false)
	pdf.SetAuthor(doc.Seller.Title, false)
	pdf.SetCreator("invoice-gen", false)
	pdf.SetMargins(36, 28, 36)
	pdf.SetAutoPageBreak(false, 28)
	pdf.AddUTF8FontFromBytes(pdfFontFamily, "", fontBytes)
	pdf.AddUTF8FontFromBytes(pdfFontFamily, pdfFontStyleSemiBold, semiBoldBytes)
	pdf.AddUTF8FontFromBytes(pdfFontFamily, "B", boldBytes)
	if pdf.Err() {
		return pdf.Error()
	}
	pdf.AddPage()
	pdf.SetFont(pdfFontFamily, "", 10.5)
	if pdf.Err() {
		return pdf.Error()
	}
	pdf.SetTextColor(18, 18, 18)

	drawHeader(pdf, view)
	itemsBottom := drawItems(pdf, view, 213)
	summaryBottom := drawSummary(pdf, view, max(itemsBottom+36, 319))
	drawNotesAndTerms(pdf, view, max(summaryBottom+32, 410))

	return pdf.Output(w)
}

func loadPDFFonts(opts PDFOptions) ([]byte, []byte, []byte, error) {
	if opts.FontPath == "" {
		return defaultRegularFont, defaultSemiBoldFont, defaultBoldFont, nil
	}

	fontPath := opts.FontPath
	if _, err := os.Stat(fontPath); err != nil {
		return nil, nil, nil, fmt.Errorf("font %q is not readable: %w", fontPath, err)
	}
	fontBytes, err := LoadFontFace(fontPath, opts.FontIndex)
	if err != nil {
		return nil, nil, nil, err
	}

	boldBytes := fontBytes
	boldPath := opts.BoldFontPath
	if boldPath == "" {
		boldPath = ResolveBoldFont(fontPath)
	}
	boldIndex := opts.BoldFontIndex
	if boldIndex < 0 {
		if isTTCPath(boldPath) {
			boldIndex = 1
		} else {
			boldIndex = 0
		}
	}
	if boldPath != "" {
		if b, err := LoadFontFace(boldPath, boldIndex); err == nil {
			boldBytes = b
		} else if opts.BoldFontPath != "" || isTTCPath(fontPath) {
			return nil, nil, nil, err
		}
	}
	return fontBytes, boldBytes, boldBytes, nil
}

func ResolveBoldFont(regular string) string {
	if isTTCPath(regular) {
		return regular
	}

	for _, path := range boldFontCandidates(regular) {
		if path == "" {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func boldFontCandidates(regular string) []string {
	if regular == "" {
		return nil
	}

	dir := filepath.Dir(regular)
	base := filepath.Base(regular)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)

	candidateBases := []string{
		strings.Replace(stem, "Regular", "Bold", 1) + ext,
		strings.Replace(stem, "regular", "bold", 1) + ext,
		stem + "-Bold" + ext,
		stem + " Bold" + ext,
	}

	replacements := map[string][]string{
		"Arial.ttf":                  {"Arial Bold.ttf", "Arial-Bold.ttf"},
		"Verdana.ttf":                {"Verdana Bold.ttf", "Verdana-Bold.ttf"},
		"Trebuchet MS.ttf":           {"Trebuchet MS Bold.ttf", "TrebuchetMS-Bold.ttf"},
		"Times New Roman.ttf":        {"Times New Roman Bold.ttf", "TimesNewRoman-Bold.ttf"},
		"DejaVuSans.ttf":             {"DejaVuSans-Bold.ttf"},
		"LiberationSans-Regular.ttf": {"LiberationSans-Bold.ttf"},
		"IBMPlexSans-Regular.ttf":    {"IBMPlexSans-Bold.ttf"},
	}
	if names, ok := replacements[base]; ok {
		candidateBases = append(names, candidateBases...)
	}

	candidates := make([]string, 0, len(candidateBases))
	seen := make(map[string]bool, len(candidateBases))
	for _, candidateBase := range candidateBases {
		if candidateBase == base || seen[candidateBase] {
			continue
		}
		seen[candidateBase] = true
		candidates = append(candidates, filepath.Join(dir, candidateBase))
	}
	return candidates
}

func drawHeader(pdf *fpdf.Fpdf, view View) {
	pdf.SetTextColor(55, 55, 55)
	y := 27.0
	for i, line := range view.SellerLines {
		if i == 0 {
			pdf.SetFont(pdfFontFamily, "B", 10)
		} else {
			pdf.SetFont(pdfFontFamily, "", 10)
		}
		text(pdf, 48, y, 330, 12, line, "L")
		y += 12.5
	}

	pdf.SetFont(pdfFontFamily, "", 28)
	text(pdf, 410, 28, 164, 31, view.Doc.Title, "R")
	pdf.SetFont(pdfFontFamily, "", 13)
	pdf.SetTextColor(120, 120, 120)
	text(pdf, 410, 62, 164, 16, "# "+view.Doc.InvoiceNumber, "R")

	pdf.SetFont(pdfFontFamily, "", 10)
	pdf.SetTextColor(125, 125, 125)
	text(pdf, 48, 125, 120, 14, "Bill To:", "L")
	y = 143
	for i, line := range view.BillToLines {
		pdf.SetTextColor(55, 55, 55)
		if i == 0 {
			pdf.SetFont(pdfFontFamily, "B", 10)
		} else {
			pdf.SetFont(pdfFontFamily, "", 10)
		}
		text(pdf, 48, y, 360, 13, line, "L")
		y += 13
	}

	pdf.SetFont(pdfFontFamily, "", 10)
	drawInfoRow(pdf, 111, "Date:", view.IssueDate)
	drawInfoRow(pdf, 132, "Due Date:", view.DueDate)
	pdf.SetFillColor(245, 245, 245)
	pdf.RoundedRect(317, 149, 269, 26, 3, "1234", "F")
	pdf.SetFont(pdfFontFamily, "B", 11)
	pdf.SetTextColor(55, 55, 55)
	text(pdf, 392, 155, 82, 14, "Balance Due:", "R")
	text(pdf, rightColumnEdge-72, 155, 72, 14, view.TotalText, "R")
}

func drawInfoRow(pdf *fpdf.Fpdf, y float64, label, value string) {
	pdf.SetFont(pdfFontFamily, "", 10)
	pdf.SetTextColor(125, 125, 125)
	valueX := rightColumnEdge - 72
	text(pdf, valueX-104, y, 82, 14, label, "R")
	pdf.SetTextColor(55, 55, 55)
	text(pdf, valueX, y, 72, 14, value, "R")
}

func drawItems(pdf *fpdf.Fpdf, view View, startY float64) float64 {
	tableX := 29.0
	pdf.SetFillColor(58, 58, 58)
	pdf.RoundedRect(tableX, startY, 554, 21, 2.5, "1234", "F")
	pdf.SetDrawColor(82, 82, 82)
	pdf.Line(358, startY, 358, startY+21)
	pdf.Line(433, startY, 433, startY+21)
	pdf.Line(508, startY, 508, startY+21)

	pdf.SetFont(pdfFontFamily, "", 10)
	pdf.SetTextColor(255, 255, 255)
	text(pdf, 44, startY+4, 305, 13, "Item", "L")
	text(pdf, 373, startY+4, 45, 13, "Quantity", "R")
	text(pdf, 463, startY+4, 30, 13, "Rate", "R")
	text(pdf, rightColumnEdge-39, startY+4, 39, 13, "Amount", "R")

	y := startY + 29
	for _, item := range view.Items {
		pdf.SetFont(pdfFontFamily, pdfFontStyleSemiBold, 10)
		pdf.SetTextColor(55, 55, 55)
		lines := splitWrapped(pdf, item.Description, 330)
		rowHeight := max(float64(len(lines))*14, 20)
		if y+rowHeight > pageHeight-155 {
			pdf.AddPage()
			y = 38
		}
		writeWrapped(pdf, 44, y, 330, 14, lines)
		pdf.SetFont(pdfFontFamily, "", 10)
		text(pdf, 373, y, 45, 14, item.Quantity, "R")
		text(pdf, 451, y, 42, 14, item.Rate, "R")
		text(pdf, rightColumnEdge-53, y, 53, 14, item.Amount, "R")
		y += rowHeight + 6
	}
	return y
}

func drawSummary(pdf *fpdf.Fpdf, view View, y float64) float64 {
	if y+84 > pageHeight-45 {
		pdf.AddPage()
		y = 44
	}
	drawTotalRow(pdf, y, "Subtotal:", view.SubtotalText)
	drawTotalRow(pdf, y+22, view.TaxLabel, view.TaxText)
	drawTotalRow(pdf, y+44, "Total:", view.TotalText)
	return y + 59
}

func drawTotalRow(pdf *fpdf.Fpdf, y float64, label, value string) {
	pdf.SetFont(pdfFontFamily, "", 10)
	pdf.SetTextColor(125, 125, 125)
	text(pdf, 405, y, 90, 14, label, "R")
	pdf.SetTextColor(55, 55, 55)
	text(pdf, rightColumnEdge-54, y, 54, 14, value, "R")
}

func drawNotesAndTerms(pdf *fpdf.Fpdf, view View, y float64) {
	if view.Doc.Notes != "" {
		if y+66 > pageHeight-40 {
			pdf.AddPage()
			y = 42
		}
		pdf.SetFont(pdfFontFamily, "", 10)
		pdf.SetTextColor(125, 125, 125)
		text(pdf, 48, y, 120, 14, "Notes:", "L")
		y += 18
		pdf.SetTextColor(55, 55, 55)
		lines := splitWrapped(pdf, view.Doc.Notes, 540)
		writeWrapped(pdf, 48, y, 540, 14, lines)
		y += max(float64(len(lines))*14, 14) + 20
	}

	if len(view.Doc.Terms) == 0 {
		return
	}
	if y+88 > pageHeight-35 {
		pdf.AddPage()
		y = 42
	}
	pdf.SetFont(pdfFontFamily, "", 10)
	pdf.SetTextColor(125, 125, 125)
	text(pdf, 48, y, 120, 14, "Terms:", "L")
	y += 17
	pdf.SetTextColor(55, 55, 55)
	for _, term := range view.Doc.Terms {
		lines := splitWrapped(pdf, term, 540)
		if y+float64(len(lines))*14 > pageHeight-32 {
			pdf.AddPage()
			y = 42
		}
		writeWrapped(pdf, 48, y, 540, 14, lines)
		y += max(float64(len(lines))*14, 14)
	}
}

func text(pdf *fpdf.Fpdf, x, y, w, h float64, s, align string) {
	pdf.SetXY(x, y)
	pdf.CellFormat(w, h, s, "", 0, align, false, 0, "")
}

func writeWrapped(pdf *fpdf.Fpdf, x, y, w, lineHeight float64, lines []string) {
	pdf.SetXY(x, y)
	for _, line := range lines {
		pdf.CellFormat(w, lineHeight, line, "", 2, "L", false, 0, "")
	}
}

func splitWrapped(pdf *fpdf.Fpdf, s string, width float64) []string {
	var out []string
	for _, paragraph := range strings.Split(s, "\n") {
		lines := pdf.SplitText(paragraph, width)
		if len(lines) == 0 {
			out = append(out, "")
			continue
		}
		out = append(out, lines...)
	}
	return out
}
