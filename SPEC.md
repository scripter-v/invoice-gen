# invoice-gen Project Specification

## Purpose

`invoice-gen` is a small self-contained Go CLI that turns structured invoice
data into a PDF invoice. It also supports HTML output for previewing,
debugging, or browser-based workflows.

The project is intentionally narrow: it should produce a clean service-style
invoice from JSON without requiring a browser engine, external templates, or
fonts installed on the target machine.

## Product Principles

- The binary should be useful by itself after installation.
- Input data should be explicit, portable, and easy to generate from scripts.
- Money math must be deterministic and must not use binary floating point.
- Rendering should produce a conventional service invoice, but the layout
  contract is semantic rather than pixel-perfect.
- PDF generation is the primary path. HTML is a secondary export format.
- The project should work on macOS and Linux without OS-specific font paths or
  platform assumptions.
- Personal or real business data must not be committed as examples.
- Project code, templates, HTML, and CSS must be authored for this project or
  come from declared dependencies under their licenses. They must not be copied
  from third-party invoice generators, PDFs, webpages, or other documents.

## User Workflow

The expected workflow is:

1. Prepare invoice data as JSON.
2. Run `invoice-gen -input invoice.json`.
3. Receive `Invoice <invoice_number>.pdf` unless another output is requested.

Common variants:

```sh
invoice-gen -input invoice.json -output invoice.pdf
invoice-gen -input invoice.json -format html
invoice-gen -input - -output -
invoice-gen -example usage-eur-tax > invoice.json
```

The CLI supports embedded examples so a built binary can demonstrate its input
format without the repository checkout.

## CLI Contract

The command name is `invoice-gen`.

Supported flags:

- `-input`: JSON input path, or `-` for stdin.
- `-output`: output path, or `-` for stdout.
- `-format`: explicit output format, `pdf` or `html`.
- `-font`: optional custom TTF/TTC regular font for PDF output.
- `-font-index`: face index for TTC regular fonts.
- `-bold-font`: optional custom TTF/TTC bold font for PDF output.
- `-bold-font-index`: face index for TTC bold fonts.
- `-sample`: print the default embedded JSON example.
- `-example`: print a named embedded JSON example.
- `-list-examples`: list available embedded examples.
- `-licenses`: print project license and third-party notices.

Format selection rules:

- If `-format` is set, it decides the renderer.
- If `-format` is omitted and `-output` ends with `.html`, HTML is rendered.
- Otherwise PDF is rendered.
- If `-output` is omitted, the default path is
  `Invoice <invoice_number>.pdf` or `Invoice <invoice_number>.html`,
  matching the selected format.
- An explicit `-output` path is respected even if its extension is unusual.

Warnings are printed to stderr. They should not make generation fail unless the
input is invalid or rendering cannot complete.

## Input Model

The input format is JSON decoded with unknown fields rejected. This is deliberate:
typos in financial documents should fail early.

Top-level fields:

```json
{
  "title": "INVOICE",
  "invoice_number": "DEMO-001",
  "issue_date": "2026-04-01",
  "due_date": "2026-04-15",
  "seller": {
    "title": "Seller Ltd",
    "lines": ["Address line", "Tax ID: ..."]
  },
  "bill_to": {
    "title": "Client Inc",
    "lines": ["Address line", "Contact line"]
  },
  "items": [
    {
      "description": "Service description",
      "quantity": 1,
      "rate": 100
    }
  ],
  "tax_rate": 20,
  "money": {
    "symbol": "$",
    "symbol_position": "prefix",
    "symbol_separator": "",
    "thousands_separator": ",",
    "decimal_separator": ".",
    "precision": 2
  },
  "notes": "Optional free text",
  "terms": ["Optional term line", "", "Another paragraph"]
}
```

Required fields:

- `invoice_number`
- `issue_date`
- `due_date`
- `seller.title`
- `bill_to.title`
- at least one `items` entry

Party blocks are intentionally simple. `seller` and `bill_to` have a bold
`title` and arbitrary non-bold `lines`. The generator does not model address,
tax ID, bank, or contact fields as separate concepts.

Item descriptions may contain newlines. `terms` is a list of lines; empty
strings are preserved so the user can explicitly create paragraph breaks.

Dates are accepted in a small set of common formats and rendered as
`Jan 2, 2006`. If a date cannot be parsed, the original string is rendered.

## Decimal And Money Model

All numeric input that can affect money uses a custom decimal type backed by
integer coefficients and decimal scale. JSON numbers and quoted JSON strings are
both accepted.

The money model uses fixed-point minor units:

- `money.precision: 2` means cents.
- `money.precision: 3` means thousandths.
- `money.precision: 0` means whole currency units.

`money.precision` applies only to money values: rates, explicit amounts,
subtotal, tax, and total. It does not limit `quantity` or `tax_rate`.

Calculation rules:

- Item `rate` is rounded to `money.precision` before display.
- If no explicit item `amount` is provided, line amount is calculated from the
  rounded rate and exact quantity, then rounded to minor units.
- If explicit item `amount` is provided, it is rounded to `money.precision` and
  used as-is.
- `subtotal` is the fixed-point sum of line amounts.
- `tax_rate` is a percent value, so `20` means 20%.
- `tax` is calculated from fixed-point subtotal and exact `tax_rate`, then
  rounded to minor units.
- `total` is fixed-point subtotal plus fixed-point tax.
- Overflow is an error.

If a rate has more fractional digits than `money.precision`, the CLI prints a
warning that the displayed and calculated rate is rounded. This keeps the
visible invoice internally consistent: displayed `rate * quantity` should match
the displayed line `amount` after the invoice's rounding rules.

Rounding is half-up.

## Rendering Model

The rendering pipeline is:

1. Decode and validate JSON into `Document`.
2. Normalize defaults.
3. Calculate totals and build a renderer-neutral `View`.
4. Render `View` as PDF or HTML.

The PDF renderer is the source of truth for production output. It renders
directly in Go using `github.com/go-pdf/fpdf` with point-based Letter page
coordinates. No browser, WebKit, or external renderer is required.

The HTML renderer uses the same normalized view model. It exists so users can
inspect output in a browser, compare layout, or feed HTML into their own tools.
It is not a separate data path.

Layout contract:

The invoice is a single-column business document on Letter paper with restrained
typography, generous page margins, and a mostly white background. The visual
weight should come from hierarchy, alignment, and a few neutral gray shapes
rather than from decorative elements.

The top area has two logical columns. The seller block sits at the upper left;
its first line is bold and the remaining lines are regular text. The invoice
identity sits at the upper right: a large title, with the invoice number below
it in smaller muted text. Both sides should share the same top baseline closely
enough to read as one header.

Below the header, the left side contains the `Bill To:` label and the buyer
block. The buyer block follows the same rule as the seller block: bold first
line, regular remaining lines. The right side contains invoice metadata. Date
labels and values are arranged as compact rows, with labels muted and values
right-aligned.

The balance due appears near the date rows in a light gray rounded rectangle.
Its label and value are bold. The value is right-aligned to the same right edge
used by the date values, item amounts, subtotal, tax, and total. This shared
right edge is an important part of the layout.

The item table spans the main content width below the header area. It has four
columns:

- `Item`: the dominant left column, wide enough for service descriptions.
- `Quantity`: compact, numeric, right-aligned.
- `Rate`: compact, money, right-aligned.
- `Amount`: compact, money, right-aligned to the document's main numeric edge.

The table header is a dark neutral band with white text and slightly rounded
outer corners. Column separators may be visible in the header, but body rows
should stay light and uncluttered. Item descriptions are semibold; numeric body
cells use regular text. Multi-line descriptions wrap within the item column and
increase row height as needed.

The summary block sits below the table and is aligned to the right, not full
width. It contains subtotal, tax, and total rows. Labels are muted and
right-aligned; values are darker and right-aligned to the same numeric edge as
the amount column and balance due.

Notes and terms follow after the summary as plain text sections aligned with
the left content margin. Section labels are muted. Notes are free text and may
contain explicit newlines. Terms are rendered as user-provided lines; empty
terms are preserved so the user can intentionally create paragraph breaks.

If content does not fit on one page, the renderer may continue on additional
pages. Content should preserve reading order: remaining items first, then
summary, then notes and terms.

Exact spacing, font sizes, and coordinates are implementation details. They can
be adjusted as long as this semantic layout remains intact.

## Fonts And Assets

The default font family is IBM Plex Sans from `IBM/plex`.

The repository vendors the required regular, semibold, and bold TTF files under:

```text
internal/invoice/assets/fonts/ibm-plex-sans/
```

Those files are embedded into the Go binary with `go:embed`. Regular is used
for normal text, Bold is used for strong emphasis, and SemiBold is reserved for
item descriptions.

PDF output embeds the fonts into the generated PDF, so the document does not
depend on fonts installed on the recipient's machine. HTML output does not
embed vendored font files. Instead it links to the Google Fonts stylesheet for
IBM Plex Sans with weights 400, 600, and 700, then falls back to Arial,
Helvetica, or the browser's default sans-serif font if the remote stylesheet is
unavailable.

Custom fonts are optional. A user may pass regular and bold TTF/TTC files via
CLI flags. When only a regular font is provided, the program tries conservative
sibling-name conventions for a bold face. It does not search global OS font
directories.

Font licensing is kept with the vendored font files. IBM Plex Sans is licensed
under the SIL Open Font License 1.1 with Reserved Font Name "Plex". The project
license and third-party notices are also available from the binary through
`invoice-gen -licenses`. Generated invoice documents may be distributed under
the user's chosen terms, but embedded font software remains under OFL.

## Examples

Examples live in `examples/*.json` and are embedded into the binary.

They serve three purposes:

- documentation of the input format;
- CLI smoke-test data;
- safe public fixtures without personal information.

Current examples cover:

- USD with prefix currency symbol and no symbol separator;
- EUR with suffix symbol, fractional quantity, tax, and multi-line item text;
- JPY with zero money precision and explicit item amount.

Example names must be path-safe. The examples package rejects names containing
path separators.

## Validation And Errors

Validation should reject:

- missing required invoice identity fields;
- missing party titles;
- empty item list;
- empty item descriptions;
- negative quantity, rate, amount, or tax rate;
- invalid money precision;
- unsupported symbol positions;
- unknown JSON fields.

Warnings should report recoverable precision decisions, especially rates with
more fractional digits than the invoice money precision.

## Portability

The project should avoid platform-specific assumptions.

In particular:

- no hardcoded macOS font paths;
- no hardcoded Linux font paths;
- no dependency on system font availability;
- no dependency on a GUI, browser, or external PDF tool;
- normal Go cross-compilation should work for supported targets.

The main runtime dependencies are input/output files and optional custom fonts
specified by the user.

## Repository Structure

Expected structure:

```text
cmd/invoice-gen/          CLI entrypoint and CLI-level tests
examples/                 embedded synthetic JSON examples
internal/invoice/         invoice model, math, rendering, font loading
internal/invoice/assets/  vendored embedded runtime assets
README.md                 short user-facing guide
SPEC.md                   project specification and design source
```

The `internal/invoice` package owns the reusable invoice logic. The CLI should
stay thin: argument parsing, file IO, warning output, and dispatch to renderers.

## Testing Strategy

Tests should focus on contracts rather than visual pixel snapshots.

Important test areas:

- JSON validation and unknown-field rejection;
- decimal parsing and rounding;
- fixed-point line amount, subtotal, tax, and total calculations;
- fractional quantities;
- zero-precision and high-precision currencies;
- explicit amounts overriding calculated amounts;
- warnings for rounded rates;
- CLI output-format resolution;
- embedded examples load and validate;
- embedded fonts load and render in PDF.

Visual checks are useful during development, but they should not be the only
guardrail. The core risk is financial inconsistency, so math tests deserve more
coverage than layout tests.

## Build And Distribution

The module targets Go 1.26 or newer.

Local install:

```sh
go install github.com/scripter-v/invoice-gen/cmd/invoice-gen@latest
```

Local build:

```sh
go build -o bin/invoice-gen ./cmd/invoice-gen
```

Smaller release-style build:

```sh
go build -trimpath -ldflags="-s -w -buildid=" -o bin/invoice-gen ./cmd/invoice-gen
```

Because examples and default PDF fonts are embedded, the built binary does not
need repository files at runtime for normal generation. HTML output can be
generated offline, but exact IBM Plex Sans rendering requires browser access to
the linked remote stylesheet; otherwise it uses the CSS fallback stack.

## Non-Goals

The project is not intended to be:

- a full accounting system;
- a tax-compliance engine;
- a multi-template document designer;
- a browser-to-PDF wrapper;
- a pixel-perfect clone of a particular invoice generator;
- a storage layer for customers, products, or invoice history.

Those features can be built around the CLI by generating JSON input.

## Extension Points

Reasonable future extensions:

- additional named templates, as long as they share the same validated model;
- optional page sizes;
- configurable labels for localization;
- richer date formatting options;
- JSON Schema generation for editor support;
- machine-readable warnings or dry-run validation mode.

Extensions should preserve the current principles: deterministic fixed-point
math, self-contained default assets, and a thin CLI over reusable invoice logic.
