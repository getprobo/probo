// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package mcp_v1

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"mime"
	"path"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	skillspkg "go.probo.inc/probo/packages/skills"
	"gopkg.in/yaml.v3"
)

const (
	skillURIScheme    = "skill://"
	skillManifestFile = "SKILL.md"
)

type (
	skillFile struct {
		resource *mcp.Resource
		content  []byte
		isText   bool
	}

	skillCatalog struct {
		skills []*skills.Skill
		files  []skillFile
	}
)

var embeddedSkillCatalog = mustLoadSkillCatalog()

func mustLoadSkillCatalog() *skillCatalog {
	catalog, err := newSkillCatalog(skillspkg.FS, "skills")
	if err != nil {
		panic(fmt.Errorf("cannot load embedded MCP skills: %w", err))
	}

	return catalog
}

func newSkillCatalog(fsys fs.FS, root string) (*skillCatalog, error) {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("cannot read skills directory: %w", err)
	}

	catalog := &skillCatalog{}

	for _, entry := range entries {
		if !entry.IsDir() {
			if entry.Name() == skillManifestFile {
				return nil, fmt.Errorf("skill %q must live in a named subdirectory", path.Join(root, entry.Name()))
			}

			continue
		}

		if err := catalog.addSkill(fsys, path.Join(root, entry.Name()), entry.Name()); err != nil {
			return nil, err
		}
	}

	return catalog, nil
}

func (c *skillCatalog) addSkill(fsys fs.FS, dir, name string) error {
	manifestPath := path.Join(dir, skillManifestFile)

	rawManifest, err := fs.ReadFile(fsys, manifestPath)
	if err != nil {
		return fmt.Errorf("cannot read %q: %w", manifestPath, err)
	}

	frontmatter, err := parseSkillFrontmatter(rawManifest)
	if err != nil {
		return fmt.Errorf("cannot parse frontmatter in %q: %w", manifestPath, err)
	}

	var resources []*skills.Resource

	err = fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}

		rel := strings.TrimPrefix(strings.TrimPrefix(p, dir), "/")
		uri := skillURIScheme + name + "/" + rel

		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("cannot read skill file %q: %w", p, err)
		}

		sum := sha256.Sum256(raw)
		resources = append(resources, &skills.Resource{
			URI:    uri,
			Digest: "sha256:" + hex.EncodeToString(sum[:]),
			Size:   int64(len(raw)),
		})

		mimeType, isText := detectSkillFileMIME(p)

		res := &mcp.Resource{
			URI:      uri,
			Name:     d.Name(),
			MIMEType: mimeType,
		}
		if rel == skillManifestFile {
			res.Name = frontmatter.Name()
			res.Description = frontmatter.Description()
		}

		c.files = append(c.files, skillFile{resource: res, content: raw, isText: isText})

		return nil
	})
	if err != nil {
		return fmt.Errorf("cannot walk skill %q: %w", name, err)
	}

	c.skills = append(c.skills, &skills.Skill{
		URI:         skillURIScheme + name + "/" + skillManifestFile,
		Frontmatter: frontmatter,
		Resources:   skills.StaticResources(resources...),
	})

	return nil
}

func (c *skillCatalog) register(srv *mcp.Server) error {
	for _, file := range c.files {
		srv.AddResource(
			file.resource,
			func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				contents := &mcp.ResourceContents{
					URI:      file.resource.URI,
					MIMEType: file.resource.MIMEType,
				}
				if file.isText {
					contents.Text = string(file.content)
				} else {
					contents.Blob = file.content
				}

				return &mcp.ReadResourceResult{
					Contents: []*mcp.ResourceContents{contents},
				}, nil
			},
		)
	}

	return skills.Add(srv, c.skills, &skills.ServerOptions{Limits: skills.BaselineLimits()})
}

func parseSkillFrontmatter(raw []byte) (skills.Frontmatter, error) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("missing opening YAML frontmatter delimiter")
	}

	rest := text[len("---\n"):]
	before, _, ok := strings.Cut(rest, "\n---\n")

	var block string
	if ok {
		block = before
	} else if strings.HasSuffix(rest, "\n---") {
		block = rest[:len(rest)-len("\n---")]
	} else {
		return nil, fmt.Errorf("missing closing YAML frontmatter delimiter")
	}

	var fm skills.Frontmatter
	if err := yaml.Unmarshal([]byte(block), &fm); err != nil {
		return nil, fmt.Errorf("cannot unmarshal YAML frontmatter: %w", err)
	}

	if fm == nil {
		return nil, fmt.Errorf("empty YAML frontmatter")
	}

	return fm, nil
}

func detectSkillFileMIME(p string) (string, bool) {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown":
		return "text/markdown", true
	case ".txt":
		return "text/plain", true
	case ".json":
		return "application/json", true
	case ".yaml", ".yml":
		return "application/yaml", true
	}

	if m := mime.TypeByExtension(path.Ext(p)); m != "" {
		return m, strings.HasPrefix(m, "text/")
	}

	return "application/octet-stream", false
}
