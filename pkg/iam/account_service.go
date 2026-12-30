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

package iam

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"go.gearno.de/crypto/uuid"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/packages/emails"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/filevalidation"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/iam/avatar"
	"go.probo.inc/probo/pkg/imageutil"
	"go.probo.inc/probo/pkg/mail"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/statelesstoken"
	"go.probo.inc/probo/pkg/validator"
)

type (
	AccountService struct {
		*Service
	}

	EmailConfirmationData struct {
		IdentityID gid.GID   `json:"uid"`
		Email      mail.Addr `json:"email"`
	}

	EmailChangeData struct {
		IdentityID   gid.GID   `json:"uid"`
		CurrentEmail mail.Addr `json:"current_email"`
		NewEmail     mail.Addr `json:"new_email"`
	}

	ChangeEmailRequest struct {
		NewEmail mail.Addr
		Password string
		// AcceptLanguage picks the email language when the identity has no locale.
		AcceptLanguage string
	}

	UpdateIdentityRequest struct {
		FullName string `json:"fullName"`
	}

	UpdateAvatarRequest struct {
		File UploadedFile
	}

	UpdateLocaleRequest struct {
		Locale string `json:"locale"`
	}
)

// SupportedIdentityLocales are short URL locale tags accepted for
// Identity.locale. Keep in sync with the compliance-portal URL_LOCALES list and
// with the catalogs in packages/emails/_locales.
var SupportedIdentityLocales = []string{
	"en", "fr", "ar", "de", "es", "id", "it", "ja", "ko", "nl", "pl", "pt", "sv", "tr", "uk", "zh",
}

const (
	TokenTypeEmailConfirmation = "email_confirmation"
	TokenTypeEmailChange       = "email_change"
)

var (
	avatarValidator = filevalidation.NewValidator(
		filevalidation.WithMimeTypes(imageutil.ContentTypeJPEG, imageutil.ContentTypePNG),
		filevalidation.WithMaxFileSize(avatar.MaxFileSize),
	)

	errAvatarTooLarge = errors.New("avatar file exceeds maximum size")
)

func NewAccountService(svc *Service) *AccountService {
	return &AccountService{Service: svc}
}

func (req ChangeEmailRequest) Validate() error {
	v := validator.New()

	v.Check(req.Password, "password", validator.NotEmpty(), validator.MaxLen(255)) // We cannot use PasswordValidator here because legacy password may not be aligned with the current password policy, therefore we at least enforce a maximum length to mitigate DDoS attacks.

	return v.Error()
}

func (req *UpdateIdentityRequest) Validate() error {
	req.FullName = strings.TrimSpace(req.FullName)

	v := validator.New()

	v.Check(req.FullName, "full_name", validator.NotEmpty(), validator.MinLen(2), validator.MaxLen(255))

	return v.Error()
}

func (req *UpdateAvatarRequest) Validate() error {
	if err := avatarValidator.Validate(req.File.Filename, req.File.ContentType, req.File.Size); err != nil {
		return validator.ValidationErrors{
			&validator.ValidationError{
				Field:   "file",
				Code:    validator.ErrorCodeInvalidFormat,
				Message: err.Error(),
				Value:   req.File.Filename,
			},
		}
	}

	return nil
}

func (req UpdateLocaleRequest) Validate() error {
	v := validator.New()

	v.Check(
		req.Locale,
		"locale",
		validator.NotEmpty(),
		validator.MaxLen(8),
		validator.OneOfSlice(SupportedIdentityLocales),
	)

	return v.Error()
}

func readAvatarBytes(r io.Reader) ([]byte, error) {
	payload, err := io.ReadAll(io.LimitReader(r, avatar.MaxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read avatar file: %w", err)
	}

	if int64(len(payload)) > avatar.MaxFileSize {
		return nil, errAvatarTooLarge
	}

	return payload, nil
}

// ChangeEmail sends a confirmation link to the new address. The identity keeps
// its current, verified address until that link is used.
func (s AccountService) ChangeEmail(ctx context.Context, identityID gid.GID, req *ChangeEmailRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			identity := &coredata.Identity{}

			err := identity.LoadByID(ctx, tx, identityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			isPasswordMatch, err := s.hp.ComparePasswordAndHash([]byte(req.Password), identity.HashedPassword)
			if err != nil {
				return fmt.Errorf("cannot compare password: %w", err)
			}

			if !isPasswordMatch {
				return NewInvalidPasswordError("invalid password")
			}

			// An address that already belongs to an identity can never be
			// confirmed. Send nothing, and report success so the response
			// does not reveal which addresses have an account.
			owner := &coredata.Identity{}
			if err := owner.LoadByEmail(ctx, tx, req.NewEmail); err == nil {
				return nil
			} else if !errors.Is(err, coredata.ErrResourceNotFound) {
				return fmt.Errorf("cannot load identity by email: %w", err)
			}

			confirmationToken, err := statelesstoken.NewToken(
				s.tokenSecret,
				TokenTypeEmailChange,
				s.emailConfirmationTokenValidity,
				EmailChangeData{
					IdentityID:   identity.ID,
					CurrentEmail: identity.EmailAddress,
					NewEmail:     req.NewEmail,
				},
			)
			if err != nil {
				return fmt.Errorf("cannot generate confirmation token: %w", err)
			}

			token := &coredata.Token{
				ID:          gid.New(gid.NilTenant, coredata.TokenEntityType),
				HashedValue: HashToken(confirmationToken),
				CreatedAt:   time.Now(),
			}
			if err := token.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert token: %w", err)
			}

			emailPresenter := emails.NewPresenter(
				s.baseURL,
				identity.FullName,
				emails.MatchLocale(identity.Locale, &req.AcceptLanguage),
			)

			subject, textBody, htmlBody, err := emailPresenter.RenderConfirmEmail(ctx, "/auth/verify-email", confirmationToken)
			if err != nil {
				return fmt.Errorf("cannot render confirmation email: %w", err)
			}

			confirmationEmail := coredata.NewEmail(
				identity.FullName,
				req.NewEmail,
				subject,
				textBody,
				htmlBody,
				nil,
			)

			err = confirmationEmail.Insert(ctx, tx)
			if err != nil {
				return fmt.Errorf("cannot insert confirmation email: %w", err)
			}

			return nil
		},
	)
}

// VerifyEmail confirms the address in a sign-up confirmation token, or applies
// the email change in an email change token.
func (s AccountService) VerifyEmail(ctx context.Context, token string) (*coredata.Identity, bool, error) {
	if payload, err := statelesstoken.ValidateToken[EmailConfirmationData](s.tokenSecret, TokenTypeEmailConfirmation, token); err == nil {
		return s.confirmEmail(ctx, payload.Data)
	}

	if payload, err := statelesstoken.ValidateToken[EmailChangeData](s.tokenSecret, TokenTypeEmailChange, token); err == nil {
		return s.confirmEmailChange(ctx, token, payload.Data)
	}

	return nil, false, NewInvalidTokenError()
}

func (s AccountService) confirmEmail(ctx context.Context, data EmailConfirmationData) (*coredata.Identity, bool, error) {
	var (
		identity      = &coredata.Identity{}
		newlyVerified bool
	)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			err := identity.LoadByIDForUpdate(ctx, tx, data.IdentityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(data.IdentityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			if identity.EmailAddress != data.Email {
				return NewEmailVerificationMismatchError()
			}

			if identity.EmailAddressVerified {
				return nil
			}

			identity.EmailAddressVerified = true
			identity.UpdatedAt = time.Now()

			err = identity.Update(ctx, tx)
			if err != nil {
				return fmt.Errorf("cannot update identity: %w", err)
			}

			newlyVerified = true

			return nil
		},
	)
	if err != nil {
		return nil, false, err
	}

	return identity, newlyVerified, nil
}

// confirmEmailChange applies the change once: the token is deleted with the
// change. It also requires the identity to still have the address the token
// was issued for, so a token from an earlier change cannot apply after a
// later one.
func (s AccountService) confirmEmailChange(
	ctx context.Context,
	tokenString string,
	data EmailChangeData,
) (*coredata.Identity, bool, error) {
	identity := &coredata.Identity{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			token := &coredata.Token{}
			if err := token.LoadByHashedValueForUpdate(ctx, tx, HashToken(tokenString)); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewInvalidTokenError()
				}

				return fmt.Errorf("cannot load token: %w", err)
			}

			err := identity.LoadByIDForUpdate(ctx, tx, data.IdentityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(data.IdentityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			if identity.EmailAddress != data.CurrentEmail {
				return NewEmailVerificationMismatchError()
			}

			identity.EmailAddress = data.NewEmail
			identity.EmailAddressVerified = true
			identity.UpdatedAt = time.Now()

			err = identity.Update(ctx, tx)
			if err != nil {
				if err == coredata.ErrResourceAlreadyExists {
					return NewIdentityAlreadyExistsError(data.NewEmail)
				}

				return fmt.Errorf("cannot update identity: %w", err)
			}

			if err := token.Delete(ctx, tx); err != nil {
				return fmt.Errorf("cannot delete token: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, false, err
	}

	return identity, true, nil
}

// ResendVerificationEmail writes in the identity's locale, or in the language
// of acceptLanguage when it has none.
func (s AccountService) ResendVerificationEmail(ctx context.Context, email mail.Addr, acceptLanguage string) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			identity := &coredata.Identity{}
			if err := identity.LoadByEmail(ctx, tx, email); err != nil {
				if err == coredata.ErrResourceNotFound {
					return nil // Don't leak information about non-existent identities
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			if identity.EmailAddressVerified {
				return nil // Don't leak information about already-verified identities
			}

			confirmationToken, err := statelesstoken.NewToken(
				s.tokenSecret,
				TokenTypeEmailConfirmation,
				s.emailConfirmationTokenValidity,
				EmailConfirmationData{IdentityID: identity.ID, Email: identity.EmailAddress},
			)
			if err != nil {
				return fmt.Errorf("cannot generate confirmation token: %w", err)
			}

			emailPresenter := emails.NewPresenter(
				s.baseURL,
				identity.FullName,
				emails.MatchLocale(identity.Locale, &acceptLanguage),
			)

			subject, textBody, htmlBody, err := emailPresenter.RenderConfirmEmail(ctx, "/auth/verify-email", confirmationToken)
			if err != nil {
				return fmt.Errorf("cannot render confirmation email: %w", err)
			}

			confirmationEmail := coredata.NewEmail(
				identity.FullName,
				identity.EmailAddress,
				subject,
				textBody,
				htmlBody,
				nil,
			)

			if err := confirmationEmail.Insert(ctx, tx); err != nil {
				return fmt.Errorf("cannot insert confirmation email: %w", err)
			}

			return nil
		},
	)
}

func (s *AccountService) ListPendingInvitations(
	ctx context.Context,
	userID gid.GID,
	cursor *page.Cursor[coredata.InvitationOrderField],
) (*page.Page[*coredata.Invitation, coredata.InvitationOrderField], error) {
	var (
		scope       = coredata.NewScopeFromObjectID(userID)
		invitations coredata.Invitations
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			profile := coredata.MembershipProfile{}

			err := profile.LoadByID(ctx, conn, scope, userID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(userID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			onlyPending := coredata.NewInvitationFilter([]coredata.InvitationStatus{coredata.InvitationStatusPending})

			err = invitations.LoadByUserID(ctx, conn, scope, userID, cursor, onlyPending)
			if err != nil {
				return fmt.Errorf("cannot load invitations: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(invitations, cursor), nil
}

func (s AccountService) ChangePassword(ctx context.Context, identityID gid.GID, currentSessionID gid.GID, req *ChangePasswordRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}

	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			identity := &coredata.Identity{}

			err := identity.LoadByID(ctx, tx, identityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			isLegacyPasswordMatch, err := s.hp.ComparePasswordAndHash([]byte(req.CurrentPassword), identity.HashedPassword)
			if err != nil {
				return fmt.Errorf("cannot compare legacy password: %w", err)
			}

			if !isLegacyPasswordMatch {
				return NewInvalidPasswordError("invalid current password")
			}

			newPasswordHash, err := s.hp.HashPassword([]byte(req.NewPassword))
			if err != nil {
				return fmt.Errorf("cannot hash new password: %w", err)
			}

			identity.HashedPassword = newPasswordHash
			identity.UpdatedAt = time.Now()

			err = identity.Update(ctx, tx)
			if err != nil {
				return fmt.Errorf("cannot update identity: %w", err)
			}

			sessions := coredata.Sessions{}
			if _, err := sessions.ExpireAllForIdentityExceptOneSession(ctx, tx, identity.ID, currentSessionID); err != nil {
				return fmt.Errorf("cannot expire other sessions: %w", err)
			}

			// TODO: email to notify identity that their password has been changed

			return nil
		},
	)
}

func (s AccountService) CountSessions(ctx context.Context, identityID gid.GID) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			sessions := coredata.Sessions{}

			count, err = sessions.CountByIdentityID(ctx, conn, identityID)
			if err != nil {
				return fmt.Errorf("cannot count sessions: %w", err)
			}

			return nil
		},
	)

	return count, err
}

func (s AccountService) ListSessions(
	ctx context.Context,
	identityID gid.GID,
	cursor *page.Cursor[coredata.SessionOrderField],
) (*page.Page[*coredata.Session, coredata.SessionOrderField], error) {
	var sessions coredata.Sessions

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := sessions.LoadByIdentityID(ctx, conn, identityID, cursor)
			if err != nil {
				return fmt.Errorf("cannot load sessions: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(sessions, cursor), nil
}

func (s AccountService) GetIdentity(ctx context.Context, identityID gid.GID) (*coredata.Identity, error) {
	identity := &coredata.Identity{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := identity.LoadByID(ctx, conn, identityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) UpdateIdentity(ctx context.Context, identityID gid.GID, req *UpdateIdentityRequest) (*coredata.Identity, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	identity := &coredata.Identity{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			err := identity.LoadByID(ctx, tx, identityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			identity.FullName = req.FullName
			identity.UpdatedAt = time.Now()

			if err := identity.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot update identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) GetIdentitiesByIDs(
	ctx context.Context,
	identityIDs []gid.GID,
) (coredata.Identities, error) {
	var identities coredata.Identities

	if len(identityIDs) == 0 {
		return identities, nil
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := identities.LoadByIDs(ctx, conn, identityIDs); err != nil {
				return fmt.Errorf("cannot load identities: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identities, nil
}

func (s AccountService) GetFilesByIDs(
	ctx context.Context,
	scope coredata.Scoper,
	fileIDs ...gid.GID,
) (coredata.Files, error) {
	var files coredata.Files

	if len(fileIDs) == 0 {
		return files, nil
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := files.LoadActiveByIDs(ctx, conn, scope, fileIDs); err != nil {
				return fmt.Errorf("cannot load files: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return files, nil
}

func (s AccountService) UpdateAvatar(
	ctx context.Context,
	identityID gid.GID,
	req *UpdateAvatarRequest,
) (*coredata.Identity, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	payload, err := readAvatarBytes(req.File.Content)
	if err != nil {
		return nil, validator.ValidationErrors{
			&validator.ValidationError{
				Field:   "file",
				Code:    validator.ErrorCodeInvalidFormat,
				Message: err.Error(),
				Value:   req.File.Filename,
			},
		}
	}

	normalized, err := imageutil.Downscale(bytes.NewReader(payload), avatar.MaxEdge)
	if err != nil {
		return nil, validator.ValidationErrors{
			&validator.ValidationError{
				Field:   "file",
				Code:    validator.ErrorCodeInvalidFormat,
				Message: err.Error(),
				Value:   req.File.Filename,
			},
		}
	}

	now := time.Now()
	fileID := gid.New(gid.NilTenant, coredata.FileEntityType)
	objectKey := uuid.MustNewV7()
	scope := coredata.NewScope(gid.NilTenant, gid.Nil)

	avatarFile := &coredata.File{
		ID:             fileID,
		OrganizationID: gid.Nil,
		BucketName:     s.bucket,
		MimeType:       normalized.ContentType,
		FileName:       req.File.Filename,
		FileKey:        objectKey.String(),
		FileSize:       int64(len(normalized.Bytes)),
		Visibility:     coredata.FileVisibilityPublic,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	fileSize, err := s.fm.PutFile(
		ctx,
		avatarFile,
		bytes.NewReader(normalized.Bytes),
		map[string]string{
			"file-id":     fileID.String(),
			"identity-id": identityID.String(),
			"type":        "identity-avatar",
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot upload avatar file: %w", err)
	}

	avatarFile.FileSize = fileSize

	identity := &coredata.Identity{}

	err = s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := identity.LoadByID(ctx, tx, identityID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			if err := avatarFile.Insert(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot insert avatar file: %w", err)
			}

			if identity.AvatarFileID != nil {
				previous := coredata.File{ID: *identity.AvatarFileID}
				if err := previous.SoftDelete(ctx, tx, scope); err != nil {
					return fmt.Errorf("cannot soft-delete previous avatar file: %w", err)
				}
			}

			identity.AvatarFileID = &avatarFile.ID
			identity.UpdatedAt = now

			if err := identity.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot update identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) DeleteAvatar(
	ctx context.Context,
	identityID gid.GID,
) (*coredata.Identity, error) {
	identity := &coredata.Identity{}
	scope := coredata.NewScope(gid.NilTenant, gid.Nil)

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			if err := identity.LoadByID(ctx, tx, identityID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			// Forget the directory photo so the next SCIM sync sends it again.
			scimPhoto := &coredata.SCIMProfilePhoto{}
			if err := scimPhoto.DeleteByIdentityID(ctx, tx, identityID); err != nil {
				return fmt.Errorf("cannot reset scim profile photos: %w", err)
			}

			if identity.AvatarFileID == nil {
				return nil
			}

			previous := coredata.File{ID: *identity.AvatarFileID}
			if err := previous.SoftDelete(ctx, tx, scope); err != nil {
				return fmt.Errorf("cannot soft-delete avatar file: %w", err)
			}

			identity.AvatarFileID = nil
			identity.UpdatedAt = time.Now()

			if err := identity.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot update identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) UpdateLocale(ctx context.Context, identityID gid.GID, req *UpdateLocaleRequest) (*coredata.Identity, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	identity := &coredata.Identity{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			err := identity.LoadByID(ctx, tx, identityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			identity.Locale = &req.Locale
			identity.UpdatedAt = time.Now()

			if err := identity.Update(ctx, tx); err != nil {
				return fmt.Errorf("cannot update identity locale: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) GetIdentityForMembership(ctx context.Context, membershipID gid.GID) (*coredata.Identity, error) {
	var (
		scope    = coredata.NewScopeFromObjectID(membershipID)
		identity = &coredata.Identity{}
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			membership := &coredata.Membership{}

			err := membership.LoadByID(ctx, conn, scope, membershipID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewMembershipNotFoundError(membershipID)
				}

				return fmt.Errorf("cannot load membership: %w", err)
			}

			err = identity.LoadByID(ctx, conn, membership.IdentityID)
			if err != nil {
				if err == coredata.ErrResourceNotFound {
					return NewIdentityNotFoundError(membership.IdentityID)
				}

				return fmt.Errorf("cannot load identity: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s AccountService) ListInvitingOrganizations(ctx context.Context, identityID gid.GID) ([]*coredata.Organization, error) {
	var organizations coredata.Organizations

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			loaded, err := page.LoadAll(
				ctx,
				page.OrderBy[coredata.OrganizationOrderField]{
					Field:     coredata.OrganizationOrderFieldName,
					Direction: page.OrderDirectionAsc,
				},
				func(ctx context.Context, cursor *page.Cursor[coredata.OrganizationOrderField]) ([]*coredata.Organization, error) {
					var batch coredata.Organizations
					if err := batch.LoadByIdentityIDWithPendingInvitation(ctx, conn, coredata.NewNoScope(), identityID, cursor); err != nil {
						return nil, fmt.Errorf("cannot load inviting organizations: %w", err)
					}

					return batch, nil
				},
			)
			if err != nil {
				return err
			}

			organizations = loaded

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return organizations, nil
}

func (s AccountService) ListOrganizations(ctx context.Context, identityID gid.GID) ([]*coredata.Organization, error) {
	var organizations coredata.Organizations

	orderBy := page.OrderBy[coredata.OrganizationOrderField]{
		Field:     coredata.OrganizationOrderFieldCreatedAt,
		Direction: page.OrderDirectionDesc,
	}
	cursor := page.NewCursor(1000, nil, page.Head, orderBy)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := organizations.LoadByIdentityID(ctx, conn, coredata.NewNoScope(), identityID, cursor)
			if err != nil {
				return fmt.Errorf("cannot load organizations: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return organizations, nil
}

func (s AccountService) GetMembershipForOrganization(
	ctx context.Context,
	identityID gid.GID,
	organizationID gid.GID,
) (*coredata.Membership, error) {
	membership := &coredata.Membership{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			identity := &coredata.Identity{}

			if err := identity.LoadByID(ctx, tx, identityID); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return NewIdentityNotFoundError(identityID)
				}

				return fmt.Errorf("cannot load identity %q: %w", identityID, err)
			}

			if err := membership.LoadByIdentityIDAndOrganizationID(
				ctx,
				tx,
				coredata.NewScopeFromObjectID(organizationID),
				identityID,
				organizationID,
			); err != nil {
				return fmt.Errorf("cannot load membership: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return membership, nil
}

func (s AccountService) ListSAMLConfigurationsForEmail(
	ctx context.Context,
	email mail.Addr,
) (coredata.SAMLConfigurations, error) {
	samlConfigurations := coredata.SAMLConfigurations{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			err := samlConfigurations.LoadVerifiedByEmailDomain(ctx, conn, email.Domain())
			if err != nil {
				return fmt.Errorf("cannot load saml configurations: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return samlConfigurations, nil
}

func (s AccountService) CountSAMLConfigurationsForEmail(
	ctx context.Context,
	email mail.Addr,
) (int, error) {
	var (
		count              int
		samlConfigurations coredata.SAMLConfigurations
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			count, err = samlConfigurations.CountVerifiedByEmailDomain(ctx, conn, email.Domain())
			if err != nil {
				return fmt.Errorf("cannot count saml configurations: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *AccountService) ListProfilesForIdentity(
	ctx context.Context,
	identityID gid.GID,
	cursor *page.Cursor[coredata.MembershipProfileOrderField],
	filter *coredata.MembershipProfileFilter,
) (*page.Page[*coredata.MembershipProfile, coredata.MembershipProfileOrderField], error) {
	var (
		profiles = coredata.MembershipProfiles{}
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := profiles.LoadByIdentityID(ctx, conn, identityID, cursor, filter); err != nil {
				return fmt.Errorf("cannot load profiles: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(profiles, cursor), nil
}

func (s AccountService) CountProfiles(
	ctx context.Context,
	identityID gid.GID,
	filter *coredata.MembershipProfileFilter,
) (int, error) {
	var (
		count int
	)

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) (err error) {
			profiles := coredata.MembershipProfiles{}

			count, err = profiles.CountByIdentityID(ctx, conn, identityID, filter)
			if err != nil {
				return fmt.Errorf("cannot count profiles: %w", err)
			}

			return nil
		},
	)

	return count, err
}
