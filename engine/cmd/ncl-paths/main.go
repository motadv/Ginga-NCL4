package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"ncl4/engine/ncl/document"
	"ncl4/engine/shell/bundle"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: ncl-paths <bundle folder> [bundle folder ...]")
		os.Exit(1)
	}
	byFolder := make(map[string]loadResult)
	for _, folder := range os.Args[1:] {
		result, err := inspectBundle(bundle.At(folder))
		if err != nil {
			result.Error = err.Error()
		}
		byFolder[folder] = result
	}
	if err := json.NewEncoder(os.Stdout).Encode(byFolder); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type loadResult struct {
	WireInterfaces []string          `json:"wireInterfaces,omitempty"`
	WirePaths      []string          `json:"wirePaths,omitempty"`
	Paths          []string          `json:"paths,omitempty"`
	MediaTypes     map[string]string `json:"mediaTypes,omitempty"`
	Error          string            `json:"error,omitempty"`
}

func inspectBundle(loc bundle.Location) (loadResult, error) {
	result, err := bundle.Load(loc, "")
	if err != nil {
		return loadResult{}, err
	}
	docs := result.WireDocuments()
	if len(docs) == 0 {
		return loadResult{}, fmt.Errorf("the bundle has no document to bind")
	}
	info := loadResult{MediaTypes: make(map[string]string)}
	root := docs[0].Body
	for i, d := range docs {
		compose := ""
		if i > 0 {
			compose = strings.TrimPrefix(d.Body, root+"/")
		}
		info.walk(d.Document, d.Body, compose)
	}
	slices.Sort(info.Paths)
	slices.Sort(info.WirePaths)
	slices.Sort(info.WireInterfaces)
	return info, nil
}

func (info *loadResult) walk(doc *document.Document, body, compose string) {
	var walk func(*document.Node)
	walk = func(n *document.Node) {
		wire, path := body, compose
		if n != doc.Body {
			wire += "/" + n.Path
			if path == "" {
				path = n.Path
			} else {
				path += "/" + n.Path
			}
		} else if path == "" {
			path = n.Path
		}
		info.WirePaths = append(info.WirePaths, wire)
		for _, port := range n.Ports {
			info.WireInterfaces = append(info.WireInterfaces, wire+"/"+port.ID)
		}
		for _, port := range n.SwitchPorts {
			info.WireInterfaces = append(info.WireInterfaces, wire+"/"+port.ID)
		}
		if n.Media != nil {
			for _, area := range n.Media.Areas {
				info.WireInterfaces = append(info.WireInterfaces, wire+"/"+string(area.Anchor()))
			}
		}
		if path != "" {
			info.Paths = append(info.Paths, path)
			if n.Media != nil {
				info.MediaTypes[path] = n.Media.MIME()
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(doc.Body)
}
