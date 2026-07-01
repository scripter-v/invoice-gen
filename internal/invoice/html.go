package invoice

import (
	"html/template"
	"io"
	"strings"
)

var invoiceTemplate = template.Must(template.New("invoice").Funcs(template.FuncMap{
	"lines": splitLines,
}).Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Invoice {{.Doc.InvoiceNumber}}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;600;700&display=swap">
  <style>
    @page { size: Letter; margin: 0; }
    html, body { margin: 0; padding: 0; background: #fff; color: #111; }
    body { font-family: "IBM Plex Sans", Arial, Helvetica, sans-serif; font-size: 13px; line-height: 1.35; }
    .page { box-sizing: border-box; width: 8.5in; min-height: 11in; padding: 0.27in 0.4in 0.35in 0.48in; }
    .top { display: grid; grid-template-columns: 1fr 2.4in; column-gap: 0.35in; align-items: start; }
    .seller div, .bill-lines div, .terms div { margin: 0; }
    .seller div:first-child, .bill-lines div:first-child { font-weight: 700; }
    .invoice-head { text-align: right; padding-top: 0.08in; color: #4a4a4a; }
    .invoice-title { font-size: 36px; line-height: 1; letter-spacing: 0; margin-bottom: 8px; }
    .invoice-number { color: #777; font-size: 18px; }
    .details { display: grid; grid-template-columns: 1fr 2.8in; column-gap: 0.45in; margin-top: 0.51in; }
    .dates { display: grid; grid-template-columns: 0.95in 1fr; row-gap: 10px; align-items: baseline; }
    .dates .label { color: #777; text-align: right; padding-right: 14px; }
    .dates .value { color: #333; text-align: right; padding-right: 16px; }
    .balance { grid-column: 1 / 3; display: grid; grid-template-columns: 1fr 1.2in; align-items: baseline; margin-top: 2px; padding: 7px 16px; background: #f4f4f4; border-radius: 4px; font-weight: 700; }
    .balance .label { color: #333; text-align: right; padding-right: 20px; }
    .balance .value { color: #333; text-align: right; }
    .section-title { color: #777; margin-bottom: 8px; }
    .bill-lines div { margin-bottom: 2px; }
    table.items { width: 100%; border-collapse: separate; border-spacing: 0; margin-top: 0.53in; table-layout: fixed; }
    table.items th { background: #3a3a3a; color: #fff; font-weight: 400; text-align: left; padding: 7px 16px; border-right: 1px solid #555; }
    table.items th:first-child { border-radius: 4px 0 0 4px; }
    table.items th:last-child { border-right: 0; border-radius: 0 4px 4px 0; }
    table.items th.num, table.items td.num { text-align: right; }
    table.items td { color: #333; vertical-align: top; padding: 12px 16px 7px; }
    table.items td.description { font-weight: 600; }
    table.items .description { width: 61%; }
    table.items .quantity { width: 14%; }
    table.items .rate { width: 12%; }
    table.items .amount { width: 13%; }
    .summary { box-sizing: border-box; width: 2.2in; margin-left: auto; margin-top: 0.49in; padding-right: 16px; }
    .summary-row { display: grid; grid-template-columns: 1fr 1.05in; margin-bottom: 11px; }
    .summary-label { color: #777; text-align: right; padding-right: 18px; }
    .summary-value { color: #333; text-align: right; }
    .notes { margin-top: 0.39in; }
    .terms { margin-top: 0.2in; }
    .terms div:empty::before { content: "\00a0"; }
    .label-heading { color: #777; margin-bottom: 6px; }
    .paragraph, .terms div { max-width: 7.5in; }
  </style>
</head>
<body>
  <main class="page">
    <section class="top">
      <div class="seller">
        {{range .SellerLines}}<div>{{.}}</div>{{end}}
      </div>
      <div class="invoice-head">
        <div class="invoice-title">{{.Doc.Title}}</div>
        <div class="invoice-number"># {{.Doc.InvoiceNumber}}</div>
      </div>
    </section>

    <section class="details">
      <div>
        <div class="section-title">Bill To:</div>
        <div class="bill-lines">{{range .BillToLines}}<div>{{.}}</div>{{end}}</div>
      </div>
      <div class="dates">
        <div class="label">Date:</div><div class="value">{{.IssueDate}}</div>
        <div class="label">Due Date:</div><div class="value">{{.DueDate}}</div>
        <div class="balance"><div class="label">Balance Due:</div><div class="value">{{.TotalText}}</div></div>
      </div>
    </section>

    <table class="items">
      <thead>
        <tr>
          <th class="description">Item</th>
          <th class="quantity num">Quantity</th>
          <th class="rate num">Rate</th>
          <th class="amount num">Amount</th>
        </tr>
      </thead>
      <tbody>
        {{range .Items}}
        <tr>
          <td class="description">{{range lines .Description}}{{.}}<br>{{end}}</td>
          <td class="quantity num">{{.Quantity}}</td>
          <td class="rate num">{{.Rate}}</td>
          <td class="amount num">{{.Amount}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>

    <section class="summary">
      <div class="summary-row"><div class="summary-label">Subtotal:</div><div class="summary-value">{{.SubtotalText}}</div></div>
      <div class="summary-row"><div class="summary-label">{{.TaxLabel}}</div><div class="summary-value">{{.TaxText}}</div></div>
      <div class="summary-row"><div class="summary-label">Total:</div><div class="summary-value">{{.TotalText}}</div></div>
    </section>

    {{if .Doc.Notes}}
    <section class="notes">
      <div class="label-heading">Notes:</div>
      <div class="paragraph">{{range lines .Doc.Notes}}{{.}}<br>{{end}}</div>
    </section>
    {{end}}

    {{if .Doc.Terms}}
    <section class="terms">
      <div class="label-heading">Terms:</div>
      {{range .Doc.Terms}}<div>{{.}}</div>{{end}}
    </section>
    {{end}}
  </main>
</body>
</html>
`))

func RenderHTML(w io.Writer, doc Document) error {
	view, err := doc.MakeView()
	if err != nil {
		return err
	}
	return invoiceTemplate.Execute(w, view)
}

func splitLines(s string) []string {
	parts := strings.Split(s, "\n")
	if len(parts) == 0 {
		return []string{""}
	}
	return parts
}
