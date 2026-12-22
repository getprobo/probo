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
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	skillspkg "go.probo.inc/probo/packages/skills"
)

func TestMustLoadSkillCatalog_PublishesEveryPackageSkill(t *testing.T) {
	t.Parallel()

	manifests, err := fs.Glob(skillspkg.FS, "skills/*/SKILL.md")
	require.NoError(t, err)
	require.NotEmpty(t, manifests)

	catalog := mustLoadSkillCatalog()
	require.Len(t, catalog.skills, len(manifests))

	var skill *skills.Skill

	for _, s := range catalog.skills {
		if s.URI == "skill://architecture-diagrams/SKILL.md" {
			skill = s
			break
		}
	}

	require.NotNil(t, skill)
	assert.Equal(t, "architecture-diagrams", skill.Frontmatter["name"])
	assert.Contains(t, skill.Frontmatter["description"], "Mermaid")
	resources, ok := skill.Resources.List()
	require.True(t, ok)
	require.Len(t, resources, 2)

	assert.Equal(t, "skill://architecture-diagrams/SKILL.md", resources[0].URI)
	assert.Equal(t, "skill://architecture-diagrams/references/diagram-templates.md", resources[1].URI)

	for _, res := range resources {
		assert.True(t, len(res.Digest) == len("sha256:")+64, "digest format: %s", res.Digest)
		assert.Greater(t, res.Size, int64(0))
	}
}

func TestSkillCatalog_ResourcesReadAndDigestMatch(t *testing.T) {
	t.Parallel()

	catalog := mustLoadSkillCatalog()

	capabilities := &mcp.ServerCapabilities{
		Resources: &mcp.ResourceCapabilities{ListChanged: false},
	}
	capabilities.AddExtension(skills.ExtensionID, nil)

	srv := mcp.NewServer(
		&mcp.Implementation{Name: "test", Version: "v0"},
		&mcp.ServerOptions{Capabilities: capabilities},
	)
	require.NoError(t, catalog.register(srv))

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()

	serverSession, err := srv.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)

	defer func() { _ = serverSession.Close() }()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)

	defer func() { _ = clientSession.Close() }()

	var entries []*skills.Resource

	for _, skill := range catalog.skills {
		resources, ok := skill.Resources.List()
		require.True(t, ok)

		entries = append(entries, resources...)
	}

	listed, err := clientSession.ListResources(ctx, &mcp.ListResourcesParams{})
	require.NoError(t, err)
	require.Len(t, listed.Resources, len(entries))

	for _, entry := range entries {
		readRes, err := clientSession.ReadResource(ctx, &mcp.ReadResourceParams{URI: entry.URI})
		require.NoError(t, err)
		require.Len(t, readRes.Contents, 1)

		content := readRes.Contents[0]
		assert.Equal(t, entry.URI, content.URI)
		assert.NotEmpty(t, content.MIMEType)

		raw := content.Blob
		if raw == nil {
			raw = []byte(content.Text)
		}

		sum := sha256.Sum256(raw)
		assert.Equal(t, entry.Size, int64(len(raw)))
		assert.Equal(t, entry.Digest, "sha256:"+hex.EncodeToString(sum[:]))
	}
}

func TestSkillCatalog_ExtensionMethods(t *testing.T) {
	t.Parallel()

	catalog := mustLoadSkillCatalog()

	capabilities := &mcp.ServerCapabilities{
		Resources: &mcp.ResourceCapabilities{ListChanged: false},
	}
	capabilities.AddExtension(skills.ExtensionID, nil)

	srv := mcp.NewServer(
		&mcp.Implementation{Name: "test", Version: "v0"},
		&mcp.ServerOptions{Capabilities: capabilities},
	)
	require.NoError(t, catalog.register(srv))

	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := srv.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)

	defer func() { _ = serverSession.Close() }()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0"}, nil)
	require.NoError(t, skills.AddMethods(client))

	clientSession, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)

	defer func() { _ = clientSession.Close() }()

	listed, err := skills.ListPage(ctx, clientSession, nil, nil)
	require.NoError(t, err)
	require.Len(t, listed.Skills, len(catalog.skills))

	listedURIs := make([]string, 0, len(listed.Skills))
	for _, s := range listed.Skills {
		listedURIs = append(listedURIs, s.URI)
	}

	assert.Contains(t, listedURIs, "skill://architecture-diagrams/SKILL.md")

	got, err := skills.Get(ctx, clientSession, &skills.GetSkillParams{
		URI: "skill://architecture-diagrams/SKILL.md",
	})
	require.NoError(t, err)
	assert.Equal(t, "skill://architecture-diagrams/SKILL.md", got.Skill.URI)

	_, err = skills.Get(ctx, clientSession, &skills.GetSkillParams{
		URI: "skill://does-not-exist/SKILL.md",
	})
	require.Error(t, err)
}

func TestNewSkillCatalog_ValidationErrors(t *testing.T) {
	t.Parallel()

	t.Run("mismatched directory name", func(t *testing.T) {
		t.Parallel()

		fsys := fstest.MapFS{
			"skills/wrong-dir/SKILL.md": &fstest.MapFile{
				Data: []byte("---\nname: right-name\ndescription: test\n---\n# Test\n"),
			},
		}
		catalog, err := newSkillCatalog(fsys, "skills")
		require.NoError(t, err)

		srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
		err = catalog.register(srv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not match URI name")
	})

	t.Run("missing frontmatter", func(t *testing.T) {
		t.Parallel()

		fsys := fstest.MapFS{
			"skills/no-fm/SKILL.md": &fstest.MapFile{
				Data: []byte("# No frontmatter\n"),
			},
		}
		_, err := newSkillCatalog(fsys, "skills")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "frontmatter")
	})

	t.Run("publishes every skill in the directory", func(t *testing.T) {
		t.Parallel()

		fsys := fstest.MapFS{
			"skills/first/SKILL.md": &fstest.MapFile{
				Data: []byte("---\nname: first\ndescription: first skill\n---\n# First\n"),
			},
			"skills/second/SKILL.md": &fstest.MapFile{
				Data: []byte("---\nname: second\ndescription: second skill\n---\n# Second\n"),
			},
		}
		catalog, err := newSkillCatalog(fsys, "skills")
		require.NoError(t, err)
		require.Len(t, catalog.skills, 2)
		assert.Equal(t, "skill://first/SKILL.md", catalog.skills[0].URI)
		assert.Equal(t, "skill://second/SKILL.md", catalog.skills[1].URI)
	})
}
