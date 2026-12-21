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

package tag

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/page"
	"go.probo.inc/probo/pkg/slicesx"
	"go.probo.inc/probo/pkg/validator"
)

const (
	nameMaxLength = 100
)

type (
	Service struct {
		pg *pg.Client
	}

	CreateTagRequest struct {
		OrganizationID gid.GID
		Name           string
		Color          *string
	}

	UpdateTagRequest struct {
		ID   gid.GID
		Name *string
		// Color is left unchanged when nil and cleared when it points to nil
		// or to an empty string.
		Color **string
	}

	AttachRequest struct {
		ResourceID gid.GID
		TagID      gid.GID
		IdentityID *gid.GID
	}

	DetachRequest struct {
		ResourceID gid.GID
		TagID      gid.GID
		IdentityID *gid.GID
	}

	AttachResult struct {
		Tag        *coredata.Tag
		Assignment *coredata.TagAssignment
	}

	DetachResult struct {
		Tag *coredata.Tag
		// Detached is false when the tag was not attached.
		Detached bool
	}

	// ApplyRequest is one save of tag edits for a resource. Attaches, detaches,
	// and new names share one asset history row.
	ApplyRequest struct {
		ResourceID     gid.GID
		OrganizationID gid.GID
		AttachIDs      []gid.GID
		DetachIDs      []gid.GID
		CreateNames    []string
		IdentityID     *gid.GID
	}

	ApplyResult struct {
		Attached []*coredata.Tag
		Detached []*coredata.Tag
		Created  []*coredata.Tag
	}
)

func NewService(pgClient *pg.Client) *Service {
	return &Service{
		pg: pgClient,
	}
}

func (req *CreateTagRequest) Validate() error {
	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))
	v.Check(req.Name, "name", validator.Required(), validator.SafeText(nameMaxLength))
	v.Check(req.Color, "color", validator.HexColor())

	return v.Error()
}

func (req *UpdateTagRequest) Validate() error {
	v := validator.New()

	v.Check(req.ID, "id", validator.Required(), validator.GID(coredata.TagEntityType))
	v.Check(req.Name, "name", validator.NotEmpty(), validator.SafeText(nameMaxLength))
	v.Check(req.Color, "color", validator.HexColor())

	return v.Error()
}

func (req *AttachRequest) Validate() error {
	v := validator.New()

	v.Check(req.ResourceID, "resource_id", validator.Required(), validator.GID(TaggableEntityTypes...))
	v.Check(req.TagID, "tag_id", validator.Required(), validator.GID(coredata.TagEntityType))

	return v.Error()
}

func (req *DetachRequest) Validate() error {
	v := validator.New()

	v.Check(req.ResourceID, "resource_id", validator.Required(), validator.GID(TaggableEntityTypes...))
	v.Check(req.TagID, "tag_id", validator.Required(), validator.GID(coredata.TagEntityType))

	return v.Error()
}

func (req *ApplyRequest) Validate() error {
	v := validator.New()

	v.Check(req.ResourceID, "resource_id", validator.Required(), validator.GID(TaggableEntityTypes...))
	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))

	for i, id := range req.AttachIDs {
		v.Check(id, fmt.Sprintf("attach_tag_ids.%d", i), validator.Required(), validator.GID(coredata.TagEntityType))
	}

	for i, id := range req.DetachIDs {
		v.Check(id, fmt.Sprintf("detach_tag_ids.%d", i), validator.Required(), validator.GID(coredata.TagEntityType))
	}

	for i, name := range req.CreateNames {
		v.Check(name, fmt.Sprintf("create_names.%d", i), validator.Required(), validator.SafeText(nameMaxLength))
	}

	if len(req.AttachIDs) == 0 && len(req.DetachIDs) == 0 && len(req.CreateNames) == 0 {
		v.Check(req.AttachIDs, "attach_tag_ids", func(any) *validator.ValidationError {
			return &validator.ValidationError{
				Code:    validator.ErrorCodeRequired,
				Message: "at least one of attach_tag_ids, detach_tag_ids, or create_names is required",
			}
		})
	}

	return v.Error()
}

func (s *Service) Get(
	ctx context.Context,
	scope coredata.Scoper,
	tagID gid.GID,
) (*coredata.Tag, error) {
	tag := &coredata.Tag{}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := tag.LoadByID(ctx, conn, scope, tagID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

func (s *Service) ListForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
	cursor *page.Cursor[coredata.TagOrderField],
) (*page.Page[*coredata.Tag, coredata.TagOrderField], error) {
	var tags coredata.Tags

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, organizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := tags.LoadByOrganizationID(ctx, conn, scope, organization.ID, cursor); err != nil {
				return fmt.Errorf("cannot load tags: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(tags, cursor), nil
}

func (s *Service) CountForOrganizationID(
	ctx context.Context,
	scope coredata.Scoper,
	organizationID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			tags := &coredata.Tags{}

			var err error

			count, err = tags.CountByOrganizationID(ctx, conn, scope, organizationID)
			if err != nil {
				return fmt.Errorf("cannot count tags: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *Service) Create(
	ctx context.Context,
	scope coredata.Scoper,
	req CreateTagRequest,
) (*coredata.Tag, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	now := time.Now()

	color := req.Color
	if color != nil && *color == "" {
		color = nil
	}

	tag := &coredata.Tag{
		ID:             gid.New(scope.GetTenantID(), coredata.TagEntityType),
		OrganizationID: req.OrganizationID,
		Name:           req.Name,
		Color:          color,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := tag.Insert(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot create tag: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

func (s *Service) Update(
	ctx context.Context,
	scope coredata.Scoper,
	req UpdateTagRequest,
) (*coredata.Tag, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	tag := &coredata.Tag{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			// The row lock blocks concurrent attaches until the vectors are refreshed.
			if err := tag.LoadByIDForUpdate(ctx, conn, scope, req.ID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			nameChanged := req.Name != nil && *req.Name != tag.Name

			if req.Name != nil {
				tag.Name = *req.Name
			}

			if req.Color != nil {
				color := *req.Color
				if color != nil && *color == "" {
					color = nil
				}

				tag.Color = color
			}

			tag.UpdatedAt = time.Now()

			if err := tag.Update(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot update tag: %w", err)
			}

			if !nameChanged {
				return nil
			}

			resourceIDs, err := coredata.LoadResourceIDsByTagID(ctx, conn, scope, tag.ID)
			if err != nil {
				return err
			}

			if err := coredata.RefreshSearchTagVectors(ctx, conn, resourceIDs); err != nil {
				return fmt.Errorf("cannot refresh search tag vectors: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return tag, nil
}

func (s *Service) Delete(
	ctx context.Context,
	scope coredata.Scoper,
	tagID gid.GID,
) error {
	return s.pg.WithTx(
		ctx,
		func(ctx context.Context, conn pg.Tx) error {
			// The row lock blocks concurrent attaches until the vectors are refreshed.
			tag := &coredata.Tag{}
			if err := tag.LoadByIDForUpdate(ctx, conn, scope, tagID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			resourceIDs, err := coredata.LoadResourceIDsByTagID(ctx, conn, scope, tag.ID)
			if err != nil {
				return err
			}

			if err := tag.Delete(ctx, conn, scope); err != nil {
				return fmt.Errorf("cannot delete tag: %w", err)
			}

			if err := coredata.RefreshSearchTagVectors(ctx, conn, resourceIDs); err != nil {
				return fmt.Errorf("cannot refresh search tag vectors: %w", err)
			}

			return nil
		},
	)
}

// Attach puts the tag on the resource. Attaching a tag that is already present
// returns the existing assignment.
func (s *Service) Attach(
	ctx context.Context,
	scope coredata.Scoper,
	req AttachRequest,
) (*AttachResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	result := &AttachResult{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			// Hold the tag row until history is written. A rename waits, so the
			// name read here matches the later snapshot.
			tag := &coredata.Tag{}
			if err := tag.LoadByIDForUpdate(ctx, tx, scope, req.TagID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			result.Tag = tag

			indexed, err := coredata.LockSearchResourceIfIndexed(ctx, tx, req.ResourceID)
			if err != nil {
				return err
			}

			if !indexed {
				return fmt.Errorf("cannot attach tag to %s: %w", req.ResourceID, coredata.ErrResourceNotFound)
			}

			existing := &coredata.TagAssignment{}

			err = existing.LoadByResourceIDAndTagID(ctx, tx, scope, req.ResourceID, tag.ID)
			switch {
			case err == nil:
				result.Assignment = existing

				return nil
			case !errors.Is(err, coredata.ErrResourceNotFound):
				return fmt.Errorf("cannot load tag assignment: %w", err)
			}

			assignment := &coredata.TagAssignment{
				ID:             gid.New(scope.GetTenantID(), coredata.TagAssignmentEntityType),
				OrganizationID: tag.OrganizationID,
				ResourceID:     req.ResourceID,
				TagID:          tag.ID,
				CreatedAt:      time.Now(),
			}

			if err := assignment.Insert(ctx, tx, scope); err != nil {
				if errors.Is(err, coredata.ErrResourceAlreadyExists) {
					if err := existing.LoadByResourceIDAndTagID(ctx, tx, scope, req.ResourceID, tag.ID); err != nil {
						return fmt.Errorf("cannot load existing tag assignment: %w", err)
					}

					result.Assignment = existing

					return nil
				}

				return fmt.Errorf("cannot attach tag: %w", err)
			}

			result.Assignment = assignment

			if err := coredata.RefreshSearchTagVector(ctx, tx, req.ResourceID); err != nil {
				return fmt.Errorf("cannot refresh search tag vector: %w", err)
			}

			if err := recordAssetTagChange(
				ctx,
				tx,
				scope,
				req.ResourceID,
				tag.OrganizationID,
				tag.Name,
				true,
				req.IdentityID,
				assignment.CreatedAt,
			); err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Detach removes the tag from the resource. Detaching a tag that is not
// attached succeeds and reports Detached false.
func (s *Service) Detach(
	ctx context.Context,
	scope coredata.Scoper,
	req DetachRequest,
) (*DetachResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	result := &DetachResult{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			// Hold the tag row until history is written. A rename waits, so the
			// name read here matches the later snapshot.
			tag := &coredata.Tag{}
			if err := tag.LoadByIDForUpdate(ctx, tx, scope, req.TagID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			result.Tag = tag

			// Same lock order as DeleteSearchResource: resource lock, then assignments.
			if _, err := coredata.LockSearchResourceIfIndexed(ctx, tx, req.ResourceID); err != nil {
				return err
			}

			assignment := &coredata.TagAssignment{}

			err := assignment.DeleteByResourceIDAndTagID(ctx, tx, scope, req.ResourceID, req.TagID)
			switch {
			case err == nil:
				result.Detached = true

				if err := coredata.RefreshSearchTagVector(ctx, tx, req.ResourceID); err != nil {
					return fmt.Errorf("cannot refresh search tag vector: %w", err)
				}

				if err := recordAssetTagChange(
					ctx,
					tx,
					scope,
					req.ResourceID,
					tag.OrganizationID,
					tag.Name,
					false,
					req.IdentityID,
					time.Now(),
				); err != nil {
					return err
				}
			case !errors.Is(err, coredata.ErrResourceNotFound):
				return fmt.Errorf("cannot detach tag: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// Apply attaches, detaches, and creates tags for one resource in a single
// transaction. The asset history gains one row for every name that changed.
func (s *Service) Apply(
	ctx context.Context,
	scope coredata.Scoper,
	req ApplyRequest,
) (*ApplyResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	req.AttachIDs = slicesx.Uniq(req.AttachIDs)
	req.DetachIDs = slicesx.Uniq(req.DetachIDs)
	req.CreateNames = slicesx.Uniq(req.CreateNames)

	result := &ApplyResult{}

	err := s.pg.WithTx(
		ctx,
		func(ctx context.Context, tx pg.Tx) error {
			// Tag rows first, then the search resource, matching attach.
			// Sorted ids keep two saves from locking the same tags in opposite order.
			if err := lockTags(ctx, tx, scope, append(append([]gid.GID{}, req.DetachIDs...), req.AttachIDs...)); err != nil {
				return err
			}

			if err := coredata.LockSearchResource(ctx, tx, req.ResourceID); err != nil {
				return err
			}

			indexed, err := coredata.SearchResourceExists(ctx, tx, req.ResourceID)
			if err != nil {
				return err
			}

			if !indexed {
				return fmt.Errorf("cannot apply tags to %s: %w", req.ResourceID, coredata.ErrResourceNotFound)
			}

			byID, err := loadTagsByID(ctx, tx, scope, append(append([]gid.GID{}, req.DetachIDs...), req.AttachIDs...))
			if err != nil {
				return err
			}

			observedAt := time.Now()
			changes := make([]coredata.AssetTagChange, 0, len(req.DetachIDs)+len(req.AttachIDs)+len(req.CreateNames))
			changed := false

			for _, tagID := range req.DetachIDs {
				row := byID[tagID]
				assignment := &coredata.TagAssignment{}

				err := assignment.DeleteByResourceIDAndTagID(ctx, tx, scope, req.ResourceID, tagID)
				if errors.Is(err, coredata.ErrResourceNotFound) {
					continue
				}

				if err != nil {
					return fmt.Errorf("cannot detach tag: %w", err)
				}

				result.Detached = append(result.Detached, row)
				changes = append(changes, coredata.AssetTagChange{
					AssetID: req.ResourceID,
					Name:    row.Name,
					Added:   false,
				})
				changed = true
			}

			for _, tagID := range req.AttachIDs {
				row := byID[tagID]

				added, err := attachTag(ctx, tx, scope, req.ResourceID, row, observedAt)
				if err != nil {
					return err
				}

				result.Attached = append(result.Attached, row)

				if !added {
					continue
				}

				changes = append(changes, coredata.AssetTagChange{
					AssetID: req.ResourceID,
					Name:    row.Name,
					Added:   true,
				})
				changed = true
			}

			if len(req.CreateNames) > 0 {
				created := coredata.Tags{}
				if err := created.UpsertByOrganizationAndNames(
					ctx,
					tx,
					scope,
					req.OrganizationID,
					req.CreateNames,
					observedAt,
				); err != nil {
					return err
				}

				for _, row := range created {
					added, err := attachTag(ctx, tx, scope, req.ResourceID, row, observedAt)
					if err != nil {
						return err
					}

					result.Created = append(result.Created, row)

					if !added {
						continue
					}

					changes = append(changes, coredata.AssetTagChange{
						AssetID: req.ResourceID,
						Name:    row.Name,
						Added:   true,
					})
					changed = true
				}
			}

			if changed {
				if err := coredata.RefreshSearchTagVector(ctx, tx, req.ResourceID); err != nil {
					return fmt.Errorf("cannot refresh search tag vector: %w", err)
				}
			}

			return recordAssetTagChanges(
				ctx,
				tx,
				scope,
				req.OrganizationID,
				changes,
				req.IdentityID,
				observedAt,
			)
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *Service) ListForResourceID(
	ctx context.Context,
	scope coredata.Scoper,
	resourceID gid.GID,
	cursor *page.Cursor[coredata.TagOrderField],
) (*page.Page[*coredata.Tag, coredata.TagOrderField], error) {
	var tags coredata.Tags

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			if err := tags.LoadByResourceID(ctx, conn, scope, resourceID, cursor); err != nil {
				return fmt.Errorf("cannot load tags for resource: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(tags, cursor), nil
}

func (s *Service) CountForResourceID(
	ctx context.Context,
	scope coredata.Scoper,
	resourceID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			tags := &coredata.Tags{}

			var err error

			count, err = tags.CountByResourceID(ctx, conn, scope, resourceID)
			if err != nil {
				return fmt.Errorf("cannot count tags for resource: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

type SearchRequest struct {
	OrganizationID gid.GID
	Query          string
	// ListableEntityTypes is the set of entity types the caller may list.
	// Search keeps the intersection with the query's type filter. An empty
	// set matches nothing.
	ListableEntityTypes []uint16
}

// entityTypesForSearch intersects the query's type filter with the types the
// caller may list. An empty query filter means every listable type. An empty
// listable set matches nothing, because the SQL filter treats an empty type
// list as every type.
func entityTypesForSearch(requested []uint16, listable []uint16) []uint16 {
	if len(listable) == 0 {
		return nil
	}

	if len(requested) == 0 {
		return listable
	}

	allowed := make(map[uint16]struct{}, len(listable))
	for _, entityType := range listable {
		allowed[entityType] = struct{}{}
	}

	matched := make([]uint16, 0, len(requested))
	for _, entityType := range requested {
		if _, ok := allowed[entityType]; !ok {
			continue
		}

		matched = append(matched, entityType)
	}

	return matched
}

func (req *SearchRequest) parse() (ParsedQuery, error) {
	parsed, err := ParseQuery(req.Query)
	if err != nil {
		return ParsedQuery{}, err
	}

	v := validator.New()

	v.Check(req.OrganizationID, "organization_id", validator.Required(), validator.GID(coredata.OrganizationEntityType))

	for _, selector := range parsed.Tags {
		v.Check(selector.Name, "query", validator.Required(), validator.SafeText(nameMaxLength))
	}

	if parsed.Text != "" {
		v.Check(parsed.Text, "query", validator.SafeText(nameMaxLength*4))
	}

	if err := v.Error(); err != nil {
		return ParsedQuery{}, err
	}

	return parsed, nil
}

func (s *Service) Search(
	ctx context.Context,
	scope coredata.Scoper,
	req SearchRequest,
	cursor *page.Cursor[coredata.SearchResultOrderField],
) (*page.Page[*coredata.SearchResult, coredata.SearchResultOrderField], error) {
	parsed, err := req.parse()
	if err != nil {
		return nil, err
	}

	if parsed.Text != "" {
		cursor = &page.Cursor[coredata.SearchResultOrderField]{
			Size:     cursor.Size,
			Position: cursor.Position,
			Key:      cursor.Key,
			OrderBy: []page.OrderBy[coredata.SearchResultOrderField]{
				{
					Field:     coredata.SearchResultOrderFieldRank,
					Direction: page.OrderDirectionDesc,
				},
			},
		}
	}

	entityTypes := entityTypesForSearch(parsed.EntityTypes, req.ListableEntityTypes)
	if len(entityTypes) == 0 {
		var results coredata.SearchResults

		return page.NewPage(results, cursor), nil
	}

	var results coredata.SearchResults

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			if err := results.LoadByOrganizationIDAndSelectors(
				ctx,
				conn,
				scope,
				organization.ID,
				parsed.Tags,
				entityTypes,
				parsed.Text,
				cursor,
			); err != nil {
				return fmt.Errorf("cannot search tagged resources: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(results, cursor), nil
}

func (s *Service) CountSearch(
	ctx context.Context,
	scope coredata.Scoper,
	req SearchRequest,
) (int, error) {
	parsed, err := req.parse()
	if err != nil {
		return 0, err
	}

	entityTypes := entityTypesForSearch(parsed.EntityTypes, req.ListableEntityTypes)
	if len(entityTypes) == 0 {
		return 0, nil
	}

	var count int

	err = s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			organization := &coredata.Organization{}
			if err := organization.LoadByID(ctx, conn, scope, req.OrganizationID); err != nil {
				return fmt.Errorf("cannot load organization: %w", err)
			}

			results := &coredata.SearchResults{}

			var err error

			count, err = results.CountByOrganizationIDAndSelectors(
				ctx,
				conn,
				scope,
				organization.ID,
				parsed.Tags,
				entityTypes,
				parsed.Text,
			)
			if err != nil {
				return fmt.Errorf("cannot count tagged resources: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// LoadByResourceIDs returns tags keyed by resource ID for dataloader / field
// resolvers. Ready for the follow-up PR that wires tags onto entity types.
func (s *Service) LoadByResourceIDs(
	ctx context.Context,
	scope coredata.Scoper,
	resourceIDs []gid.GID,
) (map[gid.GID][]*coredata.Tag, error) {
	result := make(map[gid.GID][]*coredata.Tag, len(resourceIDs))
	if len(resourceIDs) == 0 {
		return result, nil
	}

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var assignments coredata.TagAssignments
			if err := assignments.LoadByResourceIDs(ctx, conn, scope, resourceIDs); err != nil {
				return fmt.Errorf("cannot load tag assignments: %w", err)
			}

			tagIDs := make([]gid.GID, 0, len(assignments))

			seen := make(map[gid.GID]struct{}, len(assignments))
			for _, assignment := range assignments {
				if _, ok := seen[assignment.TagID]; ok {
					continue
				}

				seen[assignment.TagID] = struct{}{}
				tagIDs = append(tagIDs, assignment.TagID)
			}

			var tags coredata.Tags
			if err := tags.LoadByIDs(ctx, conn, scope, tagIDs); err != nil {
				return fmt.Errorf("cannot load tags: %w", err)
			}

			tagsByID := make(map[gid.GID]*coredata.Tag, len(tags))
			for _, tag := range tags {
				tagsByID[tag.ID] = tag
			}

			for _, assignment := range assignments {
				tag, ok := tagsByID[assignment.TagID]
				if !ok {
					continue
				}

				result[assignment.ResourceID] = append(result[assignment.ResourceID], tag)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ListAssignmentsForTagID returns a page of assignments for the given tag.
func (s *Service) ListAssignmentsForTagID(
	ctx context.Context,
	scope coredata.Scoper,
	tagID gid.GID,
	cursor *page.Cursor[coredata.TagAssignmentOrderField],
) (*page.Page[*coredata.TagAssignment, coredata.TagAssignmentOrderField], error) {
	var assignments coredata.TagAssignments

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			tag := &coredata.Tag{}
			if err := tag.LoadByID(ctx, conn, scope, tagID); err != nil {
				return fmt.Errorf("cannot load tag: %w", err)
			}

			if err := assignments.LoadByTagID(ctx, conn, scope, tagID, cursor); err != nil {
				return fmt.Errorf("cannot list tag assignments: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return page.NewPage(assignments, cursor), nil
}

// CountAssignmentsForTagID returns how many resources are assigned the tag.
func (s *Service) CountAssignmentsForTagID(
	ctx context.Context,
	scope coredata.Scoper,
	tagID gid.GID,
) (int, error) {
	var count int

	err := s.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			assignments := &coredata.TagAssignments{}

			var err error

			count, err = assignments.CountByTagID(ctx, conn, scope, tagID)
			if err != nil {
				return fmt.Errorf("cannot count tag assignments: %w", err)
			}

			return nil
		},
	)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func loadTagsByID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	ids []gid.GID,
) (map[gid.GID]*coredata.Tag, error) {
	unique := slicesx.Uniq(ids)
	rows := coredata.Tags{}

	if err := rows.LoadByIDs(ctx, conn, scope, unique); err != nil {
		return nil, fmt.Errorf("cannot load tags: %w", err)
	}

	byID := make(map[gid.GID]*coredata.Tag, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	if len(byID) != len(unique) {
		return nil, coredata.ErrResourceNotFound
	}

	return byID, nil
}

func attachTag(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	resourceID gid.GID,
	row *coredata.Tag,
	observedAt time.Time,
) (bool, error) {
	existing := &coredata.TagAssignment{}

	err := existing.LoadByResourceIDAndTagID(ctx, conn, scope, resourceID, row.ID)
	switch {
	case err == nil:
		return false, nil
	case !errors.Is(err, coredata.ErrResourceNotFound):
		return false, fmt.Errorf("cannot load tag assignment: %w", err)
	}

	assignment := &coredata.TagAssignment{
		ID:             gid.New(scope.GetTenantID(), coredata.TagAssignmentEntityType),
		OrganizationID: row.OrganizationID,
		ResourceID:     resourceID,
		TagID:          row.ID,
		CreatedAt:      observedAt,
	}

	if err := assignment.Insert(ctx, conn, scope); err != nil {
		if errors.Is(err, coredata.ErrResourceAlreadyExists) {
			return false, nil
		}

		return false, fmt.Errorf("cannot attach tag: %w", err)
	}

	return true, nil
}

func lockTags(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	ids []gid.GID,
) error {
	slices.SortFunc(ids, func(left gid.GID, right gid.GID) int {
		return strings.Compare(left.String(), right.String())
	})
	ids = slices.Compact(ids)

	for _, id := range ids {
		if err := coredata.LockID(ctx, conn, scope, "tags", id); err != nil {
			return fmt.Errorf("cannot lock tag: %w", err)
		}
	}

	return nil
}

func recordAssetTagChange(
	ctx context.Context,
	conn pg.Tx,
	scope coredata.Scoper,
	resourceID gid.GID,
	organizationID gid.GID,
	tagName string,
	added bool,
	identityID *gid.GID,
	observedAt time.Time,
) error {
	return recordAssetTagChanges(
		ctx,
		conn,
		scope,
		organizationID,
		[]coredata.AssetTagChange{{
			AssetID: resourceID,
			Name:    tagName,
			Added:   added,
		}},
		identityID,
		observedAt,
	)
}

func recordAssetTagChanges(
	ctx context.Context,
	conn pg.Tx,
	scope coredata.Scoper,
	organizationID gid.GID,
	changes []coredata.AssetTagChange,
	identityID *gid.GID,
	observedAt time.Time,
) error {
	assetChanges := make([]coredata.AssetTagChange, 0, len(changes))

	for _, change := range changes {
		if change.AssetID.EntityType() != coredata.AssetEntityType {
			continue
		}

		assetChanges = append(assetChanges, change)
	}

	if len(assetChanges) == 0 {
		return nil
	}

	actorID, err := actorProfileID(ctx, conn, scope, identityID, organizationID)
	if err != nil {
		return err
	}

	assetIDs := make([]gid.GID, len(assetChanges))
	for i, change := range assetChanges {
		assetIDs[i] = change.AssetID
	}

	names, err := coredata.TagNamesByResourceID(ctx, conn, scope, slicesx.Uniq(assetIDs))
	if err != nil {
		return err
	}

	events, err := coredata.NewAssetTagChangeEvents(
		scope.GetTenantID(),
		organizationID,
		assetChanges,
		names,
		nil,
		actorID,
		observedAt,
	)
	if err != nil {
		return err
	}

	if err := events.Insert(ctx, conn, scope); err != nil {
		return fmt.Errorf("cannot insert asset tag change events: %w", err)
	}

	return nil
}

func actorProfileID(
	ctx context.Context,
	conn pg.Querier,
	scope coredata.Scoper,
	identityID *gid.GID,
	organizationID gid.GID,
) (*gid.GID, error) {
	if identityID == nil {
		return nil, nil
	}

	profile := &coredata.MembershipProfile{}
	if err := profile.LoadByIdentityIDAndOrganizationID(
		ctx,
		conn,
		scope,
		*identityID,
		organizationID,
	); err != nil {
		if errors.Is(err, coredata.ErrResourceNotFound) {
			return nil, nil
		}

		return nil, fmt.Errorf("cannot load actor profile: %w", err)
	}

	return &profile.ID, nil
}
