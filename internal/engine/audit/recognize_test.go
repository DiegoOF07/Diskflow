package audit

import (
	"reflect"
	"testing"

	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

func name(v string) model.Signal { return model.Signal{Kind: SignalName, Value: v} }
func ext_(v string) model.Signal { return model.Signal{Kind: SignalExt, Value: v} }
func loc(v string) model.Signal  { return model.Signal{Kind: SignalLocation, Value: v} }

// The paths follow the layouts seen on real disks, with made-up names and ids.
func TestRecognize(t *testing.T) {
	const local = `C:\Users\user\AppData\Local`
	cases := []struct {
		name      string
		kind      model.Kind
		dir       string
		id        string
		confident bool
		signals   []model.Signal
	}{
		{"ext4.vhdx", model.KindFile, local + `\wsl\{11111111-2222-3333-4444-555555555555}`,
			"wsl-disk", true, []model.Signal{name("ext4.vhdx"), loc(`AppData\Local\wsl\{11111111-2222-3333-4444-555555555555}`)}},
		{"ext4.vhdx", model.KindFile, local + `\Packages\CanonicalGroupLimited.Ubuntu24.04LTS_79rhkp1fndgsc\LocalState`,
			"wsl-disk", true, []model.Signal{name("ext4.vhdx"), loc(`AppData\Local\Packages\CanonicalGroupLimited.Ubuntu24.04LTS_79rhkp1fndgsc\LocalState`)}},
		{"swap.vhdx", model.KindFile, local + `\Temp\AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE`,
			"wsl-swap", true, []model.Signal{name("swap.vhdx"), loc(`AppData\Local\Temp\AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE`)}},
		{"docker_data.vhdx", model.KindFile, local + `\Docker\wsl\disk`,
			"docker-disk", true, []model.Signal{name("docker_data.vhdx"), loc(`AppData\Local\Docker\wsl\disk`)}},
		{"userdata-qemu.img.qcow2", model.KindFile, `C:\Users\user\.android\avd\Pixel_API_35.avd`,
			"android-emulator-disk", true, []model.Signal{ext_(".qcow2"), loc(`.android\avd\Pixel_API_35.avd`)}},
		{"Test VM-disk001.vdi", model.KindFile, `C:\Users\user\VirtualBox VMs\Test VM`,
			"virtualbox-disk", true, []model.Signal{ext_(".vdi"), loc(`VirtualBox VMs\Test VM`)}},
		{"Windows 11.vmdk", model.KindFile, `C:\Users\user\Documents\Virtual Machines\Windows 11`,
			"vmware-disk", true, []model.Signal{ext_(".vmdk"), loc(`Virtual Machines\Windows 11`)}},
		{"linux-vm-amd64.vdi", model.KindFile, `C:\Users\user\Downloads\linux-vm-amd64`,
			"virtual-disk", false, []model.Signal{ext_(".vdi")}},
		{"ext4.vhdx", model.KindFile, `D:\VMs`,
			"virtual-disk", false, []model.Signal{ext_(".vhdx")}},
		{"linux-64bit.iso", model.KindFile, `C:\Users\user\Downloads`,
			"install-image", false, []model.Signal{ext_(".iso")}},
		{"userdata.img", model.KindFile, `C:\ProgramData\Google\Play Games\Images`,
			"disk-image", false, []model.Signal{ext_(".img")}},
		{"npm-cache", model.KindDir, local, "npm-cache", true, []model.Signal{name("npm-cache"), loc(`AppData\Local`)}},
		{"store", model.KindDir, local + `\pnpm`, "pnpm-store", true, []model.Signal{name("store"), loc(`AppData\Local\pnpm`)}},
		{"caches", model.KindDir, `C:\Users\user\.gradle`, "gradle-cache", true, []model.Signal{name("caches"), loc(`.gradle`)}},
		{"packages", model.KindDir, `C:\Users\user\.nuget`, "nuget-packages", true, []model.Signal{name("packages"), loc(`.nuget`)}},
		{"mod", model.KindDir, `C:\Users\user\go\pkg`, "go-modules", true, []model.Signal{name("mod"), loc(`go\pkg`)}},
		{"go-build", model.KindDir, local, "go-build-cache", true, []model.Signal{name("go-build"), loc(`AppData\Local`)}},
		{"cache", model.KindDir, local + `\pip`, "pip-cache", true, []model.Signal{name("cache"), loc(`AppData\Local\pip`)}},
		{"DXCache", model.KindDir, local + `\NVIDIA`, "nvidia-shader-cache", true, []model.Signal{name("DXCache"), loc(`AppData\Local\NVIDIA`)}},
		{"D3DSCache", model.KindDir, local, "directx-shader-cache", true, []model.Signal{name("D3DSCache"), loc(`AppData\Local`)}},
		{"Sdk", model.KindDir, local + `\Android`, "android-sdk", true, []model.Signal{name("Sdk"), loc(`AppData\Local\Android`)}},
	}
	for _, c := range cases {
		got := Recognize(c.name, c.kind, c.dir)
		want := &model.Known{ID: c.id, Confident: c.confident, Signals: c.signals}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Recognize(%q, %q)\n got %+v\nwant %+v", c.name, c.dir, got, want)
		}
	}
}

func TestRecognizeIgnoresCaseAndSeparators(t *testing.T) {
	got := Recognize("EXT4.VHDX", model.KindFile, "/c/users/user/appdata/local/packages/canonicalgroup.ubuntu/localstate")
	want := &model.Known{ID: "wsl-disk", Confident: true, Signals: []model.Signal{
		name("EXT4.VHDX"), loc(`appdata\local\packages\canonicalgroup.ubuntu\localstate`),
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestRecognizeChecksKind(t *testing.T) {
	if got := Recognize("backup.iso", model.KindDir, `C:\Users\user\Downloads`); got != nil {
		t.Errorf("a folder named like an image was recognized as %+v", got)
	}
	if got := Recognize("npm-cache", model.KindFile, `C:\Users\user\AppData\Local`); got != nil {
		t.Errorf("a file named like a cache was recognized as %+v", got)
	}
}

func TestRecognizeNone(t *testing.T) {
	for _, c := range []struct {
		name string
		kind model.Kind
		dir  string
	}{
		{"notas.txt", model.KindFile, `C:\Users\user\Documents`},
		{"cache", model.KindDir, `C:\Users\user\AppData\Local\Other`}, // right name, wrong place
		{"Local", model.KindDir, `C:\Users\user\AppData`},
	} {
		got := Recognize(c.name, c.kind, c.dir)
		if got != nil {
			t.Errorf("Recognize(%q, %q) = %+v, want nil", c.name, c.dir, got)
		}
	}
}
