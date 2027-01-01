package audit

import (
	"path"
	"slices"
	"strings"

	"github.com/DiegoOF07/Diskflow/internal/engine/model"
)

// Kinds of model.Signal.
const (
	SignalName     = "name"
	SignalExt      = "ext"
	SignalLocation = "location"
	SignalChild    = "child"
	SignalSibling  = "sibling"
)

// Recognize returns the known item an entry is, from its name, kind and the
// absolute path of the folder that holds it, or nil when no rule matches.
func Recognize(name string, kind model.Kind, dir string) *model.Known {
	lower := strings.ToLower(name)
	segs := segments(dir)
	for _, r := range rules {
		if r.kind != kind {
			continue
		}
		var signals []model.Signal
		switch {
		case r.names != nil && slices.Contains(r.names, lower):
			signals = append(signals, model.Signal{Kind: SignalName, Value: name})
		case r.exts != nil && slices.Contains(r.exts, ext(name)):
			signals = append(signals, model.Signal{Kind: SignalExt, Value: ext(name)})
		default:
			continue
		}
		if r.dir != "" {
			where, ok := matchSuffix(segs, segments(r.dir))
			if !ok {
				continue
			}
			signals = append(signals, model.Signal{Kind: SignalLocation, Value: where})
		}
		return &model.Known{ID: r.id, Confident: r.confident, Signals: signals}
	}
	return nil
}

// segments splits a Windows or Unix path into its non-empty parts.
func segments(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '\\' || r == '/' })
}

// matchSuffix reports whether the last segments of segs match the glob
// segments of pattern, ignoring case, and returns that stretch of the real path.
func matchSuffix(segs, pattern []string) (string, bool) {
	if len(segs) < len(pattern) {
		return "", false
	}
	tail := segs[len(segs)-len(pattern):]
	for i, p := range pattern {
		if ok, _ := path.Match(strings.ToLower(p), strings.ToLower(tail[i])); !ok {
			return "", false
		}
	}
	return strings.Join(tail, `\`), true
}
