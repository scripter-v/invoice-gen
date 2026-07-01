package invoice

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFontFaceFromTTF(t *testing.T) {
	path := writeTempFont(t, "IBMPlexSans-Regular.ttf", defaultRegularFont)

	data, err := LoadFontFace(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != len(defaultRegularFont) {
		t.Fatalf("LoadFontFace returned %d bytes, want %d", len(data), len(defaultRegularFont))
	}
}

func TestLoadFontFaceRejectsNonZeroIndexForTTF(t *testing.T) {
	path := writeTempFont(t, "IBMPlexSans-Regular.ttf", defaultRegularFont)

	err := func() error {
		_, err := LoadFontFace(path, 1)
		return err
	}()
	if err == nil {
		t.Fatal("LoadFontFace accepted a non-zero index for a TTF font")
	}
}

func TestResolveBoldFontFindsSiblingFont(t *testing.T) {
	dir := t.TempDir()
	regularPath := filepath.Join(dir, "IBMPlexSans-Regular.ttf")
	boldPath := filepath.Join(dir, "IBMPlexSans-Bold.ttf")
	if err := os.WriteFile(regularPath, defaultRegularFont, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(boldPath, defaultBoldFont, 0o644); err != nil {
		t.Fatal(err)
	}

	if got := ResolveBoldFont(regularPath); got != boldPath {
		t.Fatalf("ResolveBoldFont() = %q, want %q", got, boldPath)
	}
}

func TestDefaultFontFacesAreDistinct(t *testing.T) {
	if len(defaultRegularFont) == 0 || len(defaultSemiBoldFont) == 0 || len(defaultBoldFont) == 0 {
		t.Fatal("default font faces must be embedded")
	}
	if string(defaultRegularFont) == string(defaultSemiBoldFont) {
		t.Fatal("default regular and semibold fonts are identical")
	}
	if string(defaultSemiBoldFont) == string(defaultBoldFont) {
		t.Fatal("default semibold and bold fonts are identical")
	}
}

func TestResolveBoldFontDoesNotSearchSystemFontDirectories(t *testing.T) {
	regularPath := writeTempFont(t, "Custom-Regular.ttf", defaultRegularFont)

	if got := ResolveBoldFont(regularPath); got != "" {
		t.Fatalf("ResolveBoldFont() = %q, want no system fallback", got)
	}
}

func TestResolveBoldFontUsesTTCCollectionPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Family.ttc")

	if got := ResolveBoldFont(path); got != path {
		t.Fatalf("ResolveBoldFont() = %q, want %q", got, path)
	}
}

func writeTempFont(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
