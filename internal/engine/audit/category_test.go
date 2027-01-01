package audit

import (
	"testing"

	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

func TestCategory(t *testing.T) {
	cases := []struct {
		name string
		kind model.Kind
		want string
	}{
		{"ext4.vhdx", model.KindFile, VirtualDisk},
		{"Win11_24H2.iso", model.KindFile, DiskImage},
		{"fotos.zip", model.KindFile, Archive},
		{"Foo.MKV", model.KindFile, Video},
		{"captura.png", model.KindFile, Image},
		{"cancion.flac", model.KindFile, Audio},
		{"tesis.pdf", model.KindFile, Document},
		{"main.go", model.KindFile, Code},
		{"diskflow.db", model.KindFile, Data},
		{"setup.exe", model.KindFile, Executable},
		{"fotos.png", model.KindDir, Folder},
		{"enlace.iso", model.KindLink, Other},
		{"raro.xyz", model.KindFile, Other},
	}
	for _, c := range cases {
		if got := Category(c.name, c.kind); got != c.want {
			t.Errorf("Category(%q, %v) = %q, want %q", c.name, c.kind, got, c.want)
		}
	}
}

func TestCategoryEdgeNames(t *testing.T) {
	for _, name := range []string{".gitignore", "LICENSE", "archivo.", ""} {
		if got := Category(name, model.KindFile); got != Other {
			t.Errorf("Category(%q) = %q, want %q", name, got, Other)
		}
	}
}
