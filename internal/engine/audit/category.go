// Package audit explains what an entry is from its name, kind and location:
// a broad category for every entry, and known items (virtual disks, caches…)
// recognized by a catalog of rules. It only reads index metadata, never files.
package audit

import (
	"strings"

	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

// Categories. They are stable: the UI maps them to icons and labels.
const (
	Folder      = "folder"
	VirtualDisk = "virtual-disk"
	DiskImage   = "disk-image"
	Archive     = "archive"
	Video       = "video"
	Image       = "image"
	Audio       = "audio"
	Document    = "document"
	Code        = "code"
	Data        = "data"
	Executable  = "executable"
	Other       = "other"
)

var byExt = map[string]string{}

func init() {
	for cat, exts := range map[string]string{
		VirtualDisk: ".vhdx .vhd .vmdk .vdi .qcow2",
		DiskImage:   ".iso .img .ova .ovf",
		Archive:     ".zip .7z .rar .tar .gz .tgz .bz2 .xz .zst",
		Video:       ".mp4 .mkv .mov .avi .webm .wmv",
		Image:       ".png .jpg .jpeg .gif .webp .bmp .tiff .heic .psd .raw",
		Audio:       ".mp3 .wav .flac .ogg .m4a .aac",
		Document:    ".pdf .doc .docx .xls .xlsx .ppt .pptx .odt .txt .md",
		Code:        ".go .ts .js .vue .py .rs .java .kt .c .cpp .h .cs .html .css",
		Data:        ".db .sqlite .json .csv .xml .yaml .yml .parquet .log",
		Executable:  ".exe .msi .dll .sys .bat .ps1 .appx .msix",
	} {
		for _, ext := range strings.Fields(exts) {
			byExt[ext] = cat
		}
	}
}

// Category returns the category of an entry from its kind and extension.
func Category(name string, kind model.Kind) string {
	switch kind {
	case model.KindDir:
		return Folder
	case model.KindFile:
		if cat, ok := byExt[ext(name)]; ok {
			return cat
		}
	}
	return Other
}

// ext returns the lowercase extension of name with its dot, or "" when it has
// none. A leading dot starts a hidden name (".gitignore"), not an extension.
func ext(name string) string {
	i := strings.LastIndexByte(name, '.')
	if i <= 0 {
		return ""
	}
	return strings.ToLower(name[i:])
}
