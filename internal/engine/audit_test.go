package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/DiegoOF07/Diskflow/internal/engine/audit"
	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

// auditTree scans a tree holding a WSL disk in its real location and an ISO
// next to a note, and returns the engine and the scanned root.
func auditTree(t *testing.T) (*Engine, string) {
	t.Helper()
	e := newEngine(t)
	dir := t.TempDir()
	for _, f := range []string{
		"AppData/Local/wsl/{11111111}/ext4.vhdx",
		"Downloads/linux.iso",
		"Downloads/notas.txt",
	} {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scanToEnd(t, e, dir)
	return e, dir
}

// parentOf returns the id of the folder that holds the only entry named name.
func parentOf(t *testing.T, e *Engine, root, name string) int64 {
	t.Helper()
	res, err := e.Search(root, name, 10)
	if err != nil || len(res.Hits) != 1 {
		t.Fatalf("Search(%q) = %+v, %v; want one hit", name, res, err)
	}
	return res.Hits[0].ParentID
}

func TestListChildrenAnnotates(t *testing.T) {
	e, dir := auditTree(t)

	page, err := e.ListChildren(dir, parentOf(t, e, dir, "ext4.vhdx"), model.ListQuery{Sort: model.SortName, Limit: 10})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("ListChildren = %+v, %v", page, err)
	}
	disk := page.Items[0]
	if disk.Category != audit.VirtualDisk || disk.Known == nil || disk.Known.ID != "wsl-disk" || !disk.Known.Confident {
		t.Fatalf("disk = %+v (known %+v), want a confident wsl-disk", disk, disk.Known)
	}

	page, err = e.ListChildren(dir, parentOf(t, e, dir, "notas.txt"), model.ListQuery{Sort: model.SortName, Limit: 10})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("ListChildren = %+v, %v", page, err)
	}
	iso, note := page.Items[0], page.Items[1]
	if iso.Category != audit.DiskImage || iso.Known == nil || iso.Known.ID != "install-image" {
		t.Errorf("iso = %+v (known %+v), want an install-image", iso, iso.Known)
	}
	if note.Category != audit.Document || note.Known != nil {
		t.Errorf("note = %+v (known %+v), want a document with no known item", note, note.Known)
	}
}

func TestSearchAnnotates(t *testing.T) {
	e, dir := auditTree(t)

	res, err := e.Search(dir, "ext4", 10)
	if err != nil || len(res.Hits) != 1 {
		t.Fatalf("Search = %+v, %v", res, err)
	}
	if h := res.Hits[0]; h.Category != audit.VirtualDisk || h.Known == nil || h.Known.ID != "wsl-disk" {
		t.Fatalf("hit = %+v (known %+v), want a wsl-disk", h, h.Known)
	}
}

func TestRootAndTrailHaveCategories(t *testing.T) {
	e, dir := auditTree(t)

	root, err := e.Root(dir)
	if err != nil || root.Category != audit.Folder {
		t.Fatalf("Root = %+v, %v; want category folder", root, err)
	}
	trail, err := e.Trail(dir, parentOf(t, e, dir, "ext4.vhdx"))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range trail {
		if n.Category != audit.Folder {
			t.Errorf("trail node %q has category %q, want folder", n.Name, n.Category)
		}
	}
}
