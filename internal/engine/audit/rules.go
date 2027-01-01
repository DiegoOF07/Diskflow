package audit

import "github.com/DiegoOF07/Diskflow/internal/engine/model"

// rule recognizes one kind of known item. Every condition it sets must hold.
// Names and exts are lowercase; dir is a suffix of the parent folder's path,
// one glob per segment.
type rule struct {
	id        string
	kind      model.Kind
	names     []string
	exts      []string
	dir       string
	confident bool
}

// rules are tried in order and the first match wins, so specific rules go
// before the generic ones that only look at the extension. One id may have
// several rules, one per location.
var rules = []rule{
	{id: "wsl-disk", kind: model.KindFile, names: []string{"ext4.vhdx"}, dir: `AppData\Local\wsl\*`, confident: true},
	{id: "wsl-disk", kind: model.KindFile, names: []string{"ext4.vhdx"}, dir: `AppData\Local\Packages\*\LocalState`, confident: true},
	{id: "wsl-swap", kind: model.KindFile, names: []string{"swap.vhdx"}, dir: `AppData\Local\Temp\*`, confident: true},
	{id: "docker-disk", kind: model.KindFile, names: []string{"docker_data.vhdx", "ext4.vhdx"}, dir: `AppData\Local\Docker\wsl\*`, confident: true},
	{id: "android-emulator-disk", kind: model.KindFile, exts: []string{".img", ".qcow2"}, dir: `.android\avd\*.avd`, confident: true},
	{id: "virtualbox-disk", kind: model.KindFile, exts: []string{".vdi", ".vmdk", ".vhd"}, dir: `VirtualBox VMs\*`, confident: true},
	{id: "vmware-disk", kind: model.KindFile, exts: []string{".vmdk"}, dir: `Virtual Machines\*`, confident: true},
	{id: "virtual-disk", kind: model.KindFile, exts: []string{".vhdx", ".vhd", ".vmdk", ".vdi", ".qcow2"}},
	{id: "install-image", kind: model.KindFile, exts: []string{".iso", ".ova", ".ovf"}},
	{id: "disk-image", kind: model.KindFile, exts: []string{".img"}},

	{id: "npm-cache", kind: model.KindDir, names: []string{"npm-cache"}, dir: `AppData\Local`, confident: true},
	{id: "pnpm-store", kind: model.KindDir, names: []string{"store"}, dir: `AppData\Local\pnpm`, confident: true},
	{id: "gradle-cache", kind: model.KindDir, names: []string{"caches"}, dir: `.gradle`, confident: true},
	{id: "nuget-packages", kind: model.KindDir, names: []string{"packages"}, dir: `.nuget`, confident: true},
	{id: "go-modules", kind: model.KindDir, names: []string{"mod"}, dir: `go\pkg`, confident: true},
	{id: "go-build-cache", kind: model.KindDir, names: []string{"go-build"}, dir: `AppData\Local`, confident: true},
	{id: "pip-cache", kind: model.KindDir, names: []string{"cache"}, dir: `AppData\Local\pip`, confident: true},
	{id: "nvidia-shader-cache", kind: model.KindDir, names: []string{"dxcache", "glcache"}, dir: `AppData\Local\NVIDIA`, confident: true},
	{id: "directx-shader-cache", kind: model.KindDir, names: []string{"d3dscache"}, dir: `AppData\Local`, confident: true},
	{id: "android-sdk", kind: model.KindDir, names: []string{"sdk"}, dir: `AppData\Local\Android`, confident: true},
}
