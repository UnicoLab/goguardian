package main

import (
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type structureEntry struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type structureResult struct {
	Matches  map[string]string `json:"matches,omitempty"`
	Children []structureEntry  `json:"children,omitempty"`
	Total    int               `json:"total"`
}

type studioBrowseIndex struct {
	ignore []string
	files  guard.StructureFiles
}

// Browse the existing snapshot by name only. The client never supplies an OS
// path to open. Only regular, non-ignored files or their parents appear here.
func (s *liveStudio) structure(policy []byte, directory string, offset int, browse, refresh bool) (structureResult, error) {
	var out structureResult
	if (directory != "" && (!fs.ValidPath(directory) || directory == "." || strings.ContainsAny(directory, "\\\x00"))) || offset < 0 {
		return out, fmt.Errorf("choose a folder inside this project")
	}
	p, _, err := importPolicy(policy, "draft.json")
	if err != nil {
		return out, err
	}
	var files guard.StructureFiles
	if browse && !refresh && s.browseIndex != nil && slices.Equal(s.browseIndex.ignore, p.Ignore) {
		files = s.browseIndex.files
	} else {
		snap, err := guard.NewSnapshot(s.root, "worktree", "", s.git)
		if err != nil {
			return out, err
		}
		defer snap.Close()
		files = guard.ProjectStructure(snap, p)
		if browse {
			s.browseIndex = &studioBrowseIndex{p.Ignore, files}
		}
	}
	if !browse {
		out.Matches = make(map[string]string, len(p.RequiredPaths))
		for _, pattern := range p.RequiredPaths {
			out.Matches[pattern] = files.FirstMatch(pattern)
		}
		return out, nil
	}
	prefix := ""
	if directory != "" {
		prefix = directory + "/"
	}
	names := map[string]string{}
	for i := sort.SearchStrings(files, prefix); i < len(files) && strings.HasPrefix(files[i], prefix); i++ {
		name, _, isFolder := strings.Cut(strings.TrimPrefix(files[i], prefix), "/")
		if isFolder {
			names[name] = "folder"
		} else {
			names[name] = "file"
		}
	}
	entries := make([]structureEntry, 0, len(names))
	for name, kind := range names {
		entries = append(entries, structureEntry{name, kind})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind == "folder"
		}
		return entries[i].Name < entries[j].Name
	})
	out.Total = len(entries)
	start := min(offset, out.Total)
	out.Children = entries[start : start+min(80, out.Total-start)]
	return out, nil
}
