// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/baseurl"
)

type (
	Service struct {
		pg              *pg.Client
		baseURL         *baseurl.BaseURL
		s3Client        *awss3.Client
		presignS3Client *awss3.Client
		bucket          string
		logger          *log.Logger
	}

	Option func(*Service)
)

// WithPresignS3Client signs browser-facing download URLs with c instead of
// the client used for object operations. Use it when the S3 endpoint the
// server talks to is not reachable from browsers.
func WithPresignS3Client(c *awss3.Client) Option {
	return func(s *Service) {
		s.presignS3Client = c
	}
}

// NewService returns a file manager. New files go to bucket; existing files are
// read from the bucket recorded on their row.
func NewService(
	pgClient *pg.Client,
	baseURL *baseurl.BaseURL,
	s3Client *awss3.Client,
	bucket string,
	logger *log.Logger,
	opts ...Option,
) *Service {
	s := &Service{
		pg:              pgClient,
		baseURL:         baseURL,
		s3Client:        s3Client,
		presignS3Client: s3Client,
		bucket:          bucket,
		logger:          logger,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

// PresignClient returns the client that signs browser-facing download URLs.
func (s *Service) PresignClient() *awss3.PresignClient {
	return awss3.NewPresignClient(s.presignS3Client)
}
