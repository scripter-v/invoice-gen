package invoice

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

type Document struct {
	Title         string      `json:"title,omitempty"`
	InvoiceNumber string      `json:"invoice_number"`
	IssueDate     string      `json:"issue_date"`
	DueDate       string      `json:"due_date"`
	Seller        Party       `json:"seller"`
	BillTo        Party       `json:"bill_to"`
	Items         []Item      `json:"items"`
	TaxRate       Decimal     `json:"tax_rate,omitempty"`
	Money         MoneyFormat `json:"money,omitempty"`
	Notes         string      `json:"notes,omitempty"`
	Terms         []string    `json:"terms,omitempty"`
}

type Party struct {
	Title string   `json:"title"`
	Lines []string `json:"lines,omitempty"`
}

type Item struct {
	Description string   `json:"description"`
	Quantity    Decimal  `json:"quantity"`
	Rate        Decimal  `json:"rate"`
	Amount      *Decimal `json:"amount,omitempty"`
}

type Totals struct {
	Subtotal Money
	Tax      Money
	Total    Money
}

type View struct {
	Doc          Document
	SellerLines  []string
	BillToLines  []string
	Items        []ItemView
	Totals       Totals
	IssueDate    string
	DueDate      string
	TaxLabel     string
	SubtotalText string
	TaxText      string
	TotalText    string
}

type ItemView struct {
	Description string
	Quantity    string
	Rate        string
	Amount      string
}

func LoadJSON(r io.Reader) (*Document, error) {
	var doc Document
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	if err := doc.NormalizeAndValidate(); err != nil {
		return nil, err
	}
	return &doc, nil
}

func (d *Document) NormalizeAndValidate() error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		d.Title = "INVOICE"
	}
	d.InvoiceNumber = strings.TrimSpace(d.InvoiceNumber)
	if d.InvoiceNumber == "" {
		return fmt.Errorf("invoice_number is required")
	}
	if strings.TrimSpace(d.IssueDate) == "" {
		return fmt.Errorf("issue_date is required")
	}
	if strings.TrimSpace(d.DueDate) == "" {
		return fmt.Errorf("due_date is required")
	}
	if strings.TrimSpace(d.Seller.Title) == "" {
		return fmt.Errorf("seller.title is required")
	}
	if strings.TrimSpace(d.BillTo.Title) == "" {
		return fmt.Errorf("bill_to.title is required")
	}
	if len(d.Items) == 0 {
		return fmt.Errorf("items must contain at least one item")
	}
	if d.TaxRate.Sign() < 0 {
		return fmt.Errorf("tax_rate must not be negative")
	}
	for i, item := range d.Items {
		if strings.TrimSpace(item.Description) == "" {
			return fmt.Errorf("items[%d].description is required", i)
		}
		if item.Quantity.Sign() < 0 {
			return fmt.Errorf("items[%d].quantity must not be negative", i)
		}
		if item.Rate.Sign() < 0 {
			return fmt.Errorf("items[%d].rate must not be negative", i)
		}
		if item.Amount != nil && item.Amount.Sign() < 0 {
			return fmt.Errorf("items[%d].amount must not be negative", i)
		}
	}
	d.Money = d.Money.withDefaults()
	if err := d.Money.validate(); err != nil {
		return err
	}
	if _, err := d.Totals(); err != nil {
		return err
	}
	return nil
}

func (d Document) MakeView() (View, error) {
	totals, err := d.Totals()
	if err != nil {
		return View{}, err
	}
	items := make([]ItemView, 0, len(d.Items))
	for _, item := range d.Items {
		rate, err := d.Money.RateMoney(item.Rate)
		if err != nil {
			return View{}, err
		}
		amount, err := d.Money.LineAmount(item)
		if err != nil {
			return View{}, err
		}
		items = append(items, ItemView{
			Description: item.Description,
			Quantity:    FormatQuantity(item.Quantity),
			Rate:        d.Money.Format(rate),
			Amount:      d.Money.Format(amount),
		})
	}
	return View{
		Doc:          d,
		SellerLines:  d.Seller.InvoiceLines(),
		BillToLines:  d.BillTo.InvoiceLines(),
		Items:        items,
		Totals:       totals,
		IssueDate:    FormatDate(d.IssueDate),
		DueDate:      FormatDate(d.DueDate),
		TaxLabel:     fmt.Sprintf("Tax (%s%%):", d.TaxRate.String()),
		SubtotalText: d.Money.Format(totals.Subtotal),
		TaxText:      d.Money.Format(totals.Tax),
		TotalText:    d.Money.Format(totals.Total),
	}, nil
}

func (d Document) Warnings() []string {
	money := d.Money.withDefaults()
	precision := money.precision()
	var warnings []string
	for i, item := range d.Items {
		if item.Rate.FractionalDigits() <= precision {
			continue
		}
		rounded, err := money.RateMoney(item.Rate)
		if err != nil {
			continue
		}
		if item.Amount == nil {
			warnings = append(warnings, fmt.Sprintf(
				"items[%d].rate %s has more decimal places than money.precision=%d; using rounded rate %s for calculation and display",
				i,
				item.Rate.String(),
				precision,
				money.Format(rounded),
			))
			continue
		}
		warnings = append(warnings, fmt.Sprintf(
			"items[%d].rate %s has more decimal places than money.precision=%d; displaying rounded rate %s; explicit amount is unchanged",
			i,
			item.Rate.String(),
			precision,
			money.Format(rounded),
		))
	}
	return warnings
}

func (d Document) Totals() (Totals, error) {
	var subtotal Money
	for _, item := range d.Items {
		amount, err := d.Money.LineAmount(item)
		if err != nil {
			return Totals{}, err
		}
		subtotal, err = addMoney(subtotal, amount)
		if err != nil {
			return Totals{}, err
		}
	}
	tax, err := d.Money.TaxAmount(subtotal, d.TaxRate)
	if err != nil {
		return Totals{}, err
	}
	total, err := addMoney(subtotal, tax)
	if err != nil {
		return Totals{}, err
	}
	return Totals{
		Subtotal: subtotal,
		Tax:      tax,
		Total:    total,
	}, nil
}

func (p Party) InvoiceLines() []string {
	var lines []string
	if title := strings.TrimSpace(p.Title); title != "" {
		lines = append(lines, title)
	}
	lines = append(lines, nonEmptyLines(p.Lines)...)
	return lines
}

func FormatQuantity(v Decimal) string {
	return v.String()
}

func FormatDate(s string) string {
	s = strings.TrimSpace(s)
	layouts := []string{
		"2006-01-02",
		time.RFC3339,
		"Jan 2, 2006",
		"January 2, 2006",
		"02.01.2006",
		"2006/01/02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("Jan 2, 2006")
		}
	}
	return s
}

func nonEmptyLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
