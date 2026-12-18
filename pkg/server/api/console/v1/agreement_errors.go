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

package console_v1

import (
	"context"
	"errors"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/sign"
	"go.probo.inc/probo/pkg/validator"
)

func mapSigningMutationError(ctx context.Context, err error) error {
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return gqlx.InvalidValidationErrors(ctx, validationErrors)
	}

	switch {
	case errors.Is(err, sign.ErrAgreementNotFound), errors.Is(err, sign.ErrDocumentNotFound), errors.Is(err, coredata.ErrResourceNotFound):
		return gqlx.NotFound(ctx, err)
	case errors.Is(err, sign.ErrAgreementAlreadyExists), errors.Is(err, sign.ErrAgreementStateConflict), errors.Is(err, sign.ErrAlreadyRevoked):
		return gqlx.Conflict(ctx, err)
	case errors.Is(err, sign.ErrDocumentNotPublished), errors.Is(err, sign.ErrDocumentNotPresentable), errors.Is(err, sign.ErrVersionNotPresentable):
		return gqlx.Invalid(ctx, err)
	}

	return nil
}
