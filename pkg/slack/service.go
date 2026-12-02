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

package slack

import (
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
)

type Service struct {
	pg                 *pg.Client
	logger             *log.Logger
	slackSigningSecret string
	// FTR: slackAPIBaseURL is the SLACK provider registration's Endpoints.APIBase,
	// threaded in by probod so a deployment that repoints the Slack connector
	// moves these calls too. See NewClient.
	slackAPIBaseURL string
}

func NewService(
	pg *pg.Client,
	slackSigningSecret string,
	slackAPIBaseURL string,
	logger *log.Logger,
) *Service {
	return &Service{
		pg:                 pg,
		logger:             logger,
		slackSigningSecret: slackSigningSecret,
		slackAPIBaseURL:    slackAPIBaseURL,
	}
}

func (s *Service) GetSlackClient() *Client {
	return NewClient(s.slackAPIBaseURL, s.logger)
}

func (s *Service) GetSlackSigningSecret() string {
	return s.slackSigningSecret
}
