package guard

import (
	"sort"
	"strings"
)

// StructureFiles contains the regular, non-ignored files visible in one
// snapshot. Studio and the CLI use the same matcher in every snapshot mode.
type StructureFiles []string

func ProjectStructure(s *Snapshot, p Policy) StructureFiles {
	files := make(StructureFiles, 0, len(s.Files))
	for f, entry := range s.Files {
		if (entry.Mode == "100644" || entry.Mode == "100755") && !ignored(p, f) {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	return files
}

// FirstMatch returns a stable example for both the rule check and its preview.
func (files StructureFiles) FirstMatch(pattern string) string {
	literal := func(p string) bool { return !strings.ContainsAny(p, "*?[\\") }
	if literal(pattern) {
		i := sort.SearchStrings(files, pattern)
		if i < len(files) && files[i] == pattern {
			return pattern
		}
		return ""
	}
	if folder, ok := strings.CutSuffix(pattern, "/**/*"); ok && literal(folder) {
		prefix := folder + "/"
		i := sort.SearchStrings(files, prefix)
		if i < len(files) && strings.HasPrefix(files[i], prefix) {
			return files[i]
		}
		return ""
	}
	for _, file := range files {
		if Match(pattern, file) {
			return file
		}
	}
	return ""
}
