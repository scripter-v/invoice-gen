# invoice-gen

Small self-contained Go CLI for generating invoices from JSON data.

It renders PDF files directly from Go. HTML output is also available for
browser-readable previews or export workflows.

## Install

Requires Go 1.26 or newer.

```sh
go install github.com/scripter-v/invoice-gen/cmd/invoice-gen@latest
```

For a local build:

```sh
go build -o bin/invoice-gen ./cmd/invoice-gen
```

## Quick Start

```sh
invoice-gen -input examples/service-usd.json
```

With no explicit output path, the file is written as
`Invoice <invoice_number>.pdf`.

Common variants:

```sh
invoice-gen -input examples/service-usd.json -output invoice.pdf
invoice-gen -input examples/service-usd.json -format html
invoice-gen -input - -output -
```

## Examples

Synthetic examples live in [examples](examples):

- [service-usd.json](examples/service-usd.json): simple USD service invoice.
- [usage-eur-tax.json](examples/usage-eur-tax.json): fractional quantities,
  decimal tax rate, European separators, and multi-line item text.
- [retail-jpy.json](examples/retail-jpy.json): whole-unit currency
  (`precision: 0`) and explicit `amount`.

A generated PDF preview is included at
[examples/usage-eur-tax.pdf](examples/usage-eur-tax.pdf).

The same examples are embedded into the binary:

```sh
invoice-gen -list-examples
invoice-gen -sample > invoice.json
invoice-gen -example usage-eur-tax > invoice.json
```

## Input Data

Input is JSON. Unknown fields are rejected so typos fail early.

The model covers invoice identity, issue/due dates, seller, buyer, line items,
tax rate, money formatting, notes, and terms. See [SPEC.md](SPEC.md) for the
full contract and the examples for copyable starting points.

Money is calculated with fixed-point minor units, not binary floating point.
`money.precision` controls money values: `2` means cents, `3` means
thousandths, and `0` means whole currency units. `quantity` and `tax_rate` are
not limited by money precision.

Line amounts are calculated as `quantity * rate` unless an item has an explicit
`amount`. If an item `rate` has more decimal places than `money.precision`, the
rate is rounded before display and calculation, and the CLI prints a warning.
`tax_rate` is a percent value, so `20` means 20%.

## Rendering

PDF is the primary output. The renderer does not require a browser, WebKit, or
external PDF tool.

HTML uses the same normalized invoice data and is intended for previews or
downstream tooling:

```sh
invoice-gen -input invoice.json -format html
```

PDF output embeds IBM Plex Sans Regular, SemiBold, and Bold, so generated PDFs
do not depend on fonts installed on the recipient's machine. HTML output keeps
the file small: it references IBM Plex Sans through Google Fonts and falls back
to Arial, Helvetica, or the browser's default sans-serif font when offline.

Custom TTF/TTC fonts can be used for PDF output:

```sh
invoice-gen -font /path/to/Regular.ttf -bold-font /path/to/Bold.ttf -input invoice.json
```

For `.ttc` collections, `-font-index` selects the regular face and
`-bold-font-index` selects the bold face.

## License

Project source code is licensed under the MIT License.

Repository: <https://github.com/scripter-v/invoice-gen>

Bundled fonts and Go dependencies are licensed separately. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), or print the embedded notices:

```sh
invoice-gen -licenses
```
