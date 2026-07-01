package invoice

import _ "embed"

//go:embed assets/fonts/ibm-plex-sans/IBMPlexSans-Regular.ttf
var defaultRegularFont []byte

//go:embed assets/fonts/ibm-plex-sans/IBMPlexSans-SemiBold.ttf
var defaultSemiBoldFont []byte

//go:embed assets/fonts/ibm-plex-sans/IBMPlexSans-Bold.ttf
var defaultBoldFont []byte

//go:embed assets/fonts/ibm-plex-sans/LICENSE.txt
var defaultFontLicense string

func DefaultFontLicense() string {
	return defaultFontLicense
}
