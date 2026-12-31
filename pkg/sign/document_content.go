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

package sign

import (
	"context"
	"fmt"
	"time"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/coredata"
)

// DocumentContent is the presentable document payload for the public API.
type DocumentContent struct {
	Version     *coredata.DocumentVersion
	ConsentText string
	PdfURL      string
	Kind        string
}

// GetDocumentContent loads the presentable version and related fields for cfg.
func (s *Service) GetDocumentContent(
	ctx context.Context,
	cfg *coredata.Agreement,
) (*DocumentContent, error) {
	dv, err := s.GetCurrentPresentableVersion(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot get document content: %w", err)
	}

	pdfURL := ""

	if dv.FileID != nil {
		url, err := s.GeneratePDFURL(ctx, *dv.FileID, time.Hour)
		if err != nil {
			s.logger.ErrorCtx(ctx, "cannot generate PDF URL", log.Error(err))
		} else {
			pdfURL = url
		}
	}

	return &DocumentContent{
		Version:     dv,
		ConsentText: buildConsentText(cfg, dv),
		PdfURL:      pdfURL,
		Kind:        cfg.Kind.String(),
	}, nil
}
