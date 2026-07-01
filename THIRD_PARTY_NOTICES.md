# Third-Party Notices

The `invoice-gen` source code is licensed under the MIT License unless a file
states otherwise.

## IBM Plex Sans

Default bundled fonts:

- `internal/invoice/assets/fonts/ibm-plex-sans/IBMPlexSans-Regular.ttf`
- `internal/invoice/assets/fonts/ibm-plex-sans/IBMPlexSans-SemiBold.ttf`
- `internal/invoice/assets/fonts/ibm-plex-sans/IBMPlexSans-Bold.ttf`

Source: <https://github.com/IBM/plex>

License: SIL Open Font License 1.1, with Reserved Font Name "Plex".

The full license text is included at:

- `internal/invoice/assets/fonts/ibm-plex-sans/LICENSE.txt`

The vendored fonts are embedded into generated PDFs by default. HTML output
does not embed the vendored font files; it links to the Google Fonts stylesheet
for IBM Plex Sans and uses CSS fallback fonts when the remote stylesheet is not
available. Generated invoice documents may be distributed under the user's
chosen terms, but embedded font software remains under OFL.

## go-pdf/fpdf

Dependency:

- `github.com/go-pdf/fpdf`

Source: <https://github.com/go-pdf/fpdf>

License: MIT License.

The full dependency license is also printed by:

```sh
invoice-gen -licenses
```
