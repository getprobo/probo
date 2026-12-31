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

package filemanager

import (
	"context"
	"fmt"
	"io"
	"time"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

// SaveFileRequest describes a file whose bytes are at hand. The caller validates
// the name, type and size against its own rules before calling SaveFile.
type SaveFileRequest struct {
	OrganizationID gid.GID
	FileName       string
	MimeType       string
	Content        io.Reader
}

// SaveFile stores the content and records it as a private file.
func (s *Service) SaveFile(
	ctx context.Context,
	scope coredata.Scoper,
	req SaveFileRequest,
) (*coredata.File, error) {
	var (
		file   *coredata.File
		stored bool
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, tx, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			now := time.Now()
			file = &coredata.File{
				ID:             gid.New(scope.GetTenantID(), coredata.FileEntityType),
				OrganizationID: organization.ID,
				BucketName:     s.bucket,
				MimeType:       req.MimeType,
				FileName:       req.FileName,
				FileKey:        uuid.MustNewV7().String(),
				Visibility:     coredata.FileVisibilityPrivate,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			stored = true

			size, err := s.PutFile(
				ctx,
				file,
				req.Content,
				map[string]string{
					"type":            "file",
					"organization-id": organization.ID.String(),
				},
			)
			if err != nil {
				return fmt.Errorf("cannot store file: %w", err)
			}

			file.FileSize = size

			if err := file.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert file: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		if stored {
			s.deleteUnreferencedObject(ctx, file)
		}

		return nil, err
	}

	return file, nil
}
