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
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
)

var ErrPublicFileNotFound = errors.New("public file not found")

// FTR: publicFileContentSecurityPolicy stops script in a public file opened
// directly, since public files share the app origin. Inline styles stay
// allowed so SVG logos render.
const publicFileContentSecurityPolicy = "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; sandbox"

func (s *Service) ServePublicFile(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
	fileID gid.GID,
) error {
	file, err := s.GetPublicFile(ctx, fileID)
	if err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return ErrPublicFileNotFound
		}

		return err
	}

	conds := FileConditions{
		IfNoneMatch: r.Header.Get("If-None-Match"),
		IfRange:     r.Header.Get("If-Range"),
		Range:       r.Header.Get("Range"),
	}
	if ifModifiedSince := r.Header.Get("If-Modified-Since"); ifModifiedSince != "" {
		if t, parseErr := http.ParseTime(ifModifiedSince); parseErr == nil {
			conds.IfModifiedSince = t
		}
	}

	obj, err := s.OpenFile(ctx, file, conds)
	if err != nil {
		return fmt.Errorf("cannot open public file: %w", err)
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Security-Policy", publicFileContentSecurityPolicy)

	if obj.ETag != "" {
		w.Header().Set("ETag", obj.ETag)
	}

	if obj.NotModified {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}

	if obj.RangeNotSatisfiable {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", file.FileSize))
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)

		return nil
	}

	defer func() { _ = obj.Body.Close() }()

	w.Header().Set("Content-Type", file.MimeType)
	w.Header().Set("Content-Disposition", attachmentContentDisposition(file.FileName))
	w.Header().Set("Content-Length", strconv.FormatInt(obj.ContentLength, 10))

	if !obj.LastModified.IsZero() {
		w.Header().Set("Last-Modified", obj.LastModified.UTC().Format(http.TimeFormat))
	}

	if obj.PartialContent {
		w.Header().Set("Content-Range", obj.ContentRange)
		w.WriteHeader(http.StatusPartialContent)
	}

	if _, err := io.Copy(w, obj.Body); err != nil {
		// FTR: The response status and headers are already written at this point,
		// so returning the error would make the caller render a JSON 500
		// body into an already-started (and possibly partial) response.
		// Log it and stop instead.
		s.logger.ErrorCtx(ctx, "cannot stream public file", log.Error(err), log.String("file_id", fileID.String()))
		return nil
	}

	return nil
}
