package engine

import (
	"github.com/DiegoOF07/Diskflow/internal/engine/audit"
	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

// The audit is applied when nodes are read, not stored with the scan, so a
// better catalog also explains the indexes saved by older versions.

// annotate sets n's category and, when dir (the absolute path of the folder
// that holds n) is known, the known item it is.
func annotate(n *model.Node, dir string) {
	kind := model.ParseKind(n.Kind)
	n.Category = audit.Category(n.Name, kind)
	if dir != "" {
		n.Known = audit.Recognize(n.Name, kind, dir)
	}
}

// withCategories sets the category of every node; it is for listings whose
// folders vary or do not matter, such as a trail.
func withCategories(nodes []model.Node, err error) ([]model.Node, error) {
	for i := range nodes {
		annotate(&nodes[i], "")
	}
	return nodes, err
}
