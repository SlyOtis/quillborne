package handler

import (
	"context"
	"errors"
	"os"
	"slices"
	"time"

	"github.com/SlyOtis/quillborne/internal/db"
	"github.com/google/uuid"
	sdb "github.com/nimling/samna-auth-middleware/v2/disciple/sdb"
	"github.com/uptrace/bun"
)

var errNoOwner = errors.New("SERVER_OWNER_ID is not a UUID")

type Writer struct {
	ActorID uuid.UUID
	OwnerID uuid.UUID
	Access  *sdb.AccessClaim
}

type membership struct {
	ownerClaim  *uuid.UUID
	memberClaim *uuid.UUID
	owners      []uuid.UUID
	members     []uuid.UUID
	guards      []db.Guard
}

func postWriter(ctx context.Context, actorID uuid.UUID, ownerID *uuid.UUID) (*Writer, error) {
	serverOwnerID, err := uuid.Parse(os.Getenv("SERVER_OWNER_ID"))
	if err != nil {
		return nil, errNoOwner
	}
	if ownerID == nil {
		ownerID = &serverOwnerID
	}
	ac, err := sdb.Instance().MutationAccess(ctx, actorID, serverOwnerID, sdb.OBJECT_TYPE_ORGANIZATION, sdb.ACCESS_EXECUTE)
	if err != nil {
		return nil, err
	}
	if ac == nil || ac.UserClaimID == nil || ac.ClaimID == nil {
		return nil, sdb.ErrNoAccess
	}
	stamp := *ac
	stamp.OwnerID = *ownerID
	return &Writer{ActorID: actorID, OwnerID: *ownerID, Access: &stamp}, nil
}

func postOwnerBinding(ctx context.Context, tx bun.Tx, w *Writer, objectType string, objectID uuid.UUID, access sdb.ClaimAccess) error {
	t := sdb.ObjectType(objectType)
	binding := sdb.ClaimObject{
		ClaimID:    *w.Access.ClaimID,
		ObjectID:   &objectID,
		ObjectType: &t,
		Access:     &access,
		OwnerID:    w.OwnerID,
		RootID:     w.Access.RootID,
		CreatedBy:  w.Access.UserClaimID,
		Inherits:   true,
	}
	return sdb.Instance().NewInsert().Model(&binding).Access(w.Access).Conn(tx).Scan(ctx, &binding)
}

func postClaim(ctx context.Context, tx bun.Tx, w *Writer, name, description string, access sdb.ClaimAccess) (uuid.UUID, error) {
	claim := sdb.Claim{
		Name:        name,
		Description: &description,
		Access:      access,
		Inherits:    false,
		Type:        sdb.CLAIM_TYPE_USER,
		OwnerID:     w.OwnerID,
	}
	if err := sdb.Instance().NewInsert().Model(&claim).Access(w.Access).Conn(tx).Scan(ctx, &claim); err != nil {
		return uuid.Nil, err
	}
	return claim.ID, nil
}

func putBindings(ctx context.Context, tx bun.Tx, w *Writer, objectType string, objectID uuid.UUID, want map[uuid.UUID]sdb.ClaimAccess, managed []uuid.UUID) error {
	if len(managed) > 0 {
		existing, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{
			ObjectType: sdb.ObjectType(objectType),
			ObjectIDs:  []uuid.UUID{objectID},
			ClaimIDs:   managed,
		})
		if err != nil {
			return err
		}
		for _, binding := range existing {
			if binding.DeletedAt != nil {
				continue
			}
			access, wanted := want[binding.ClaimID]
			if wanted && binding.Access != nil && *binding.Access == access {
				delete(want, binding.ClaimID)
				continue
			}
			gone := sdb.ClaimObject{ID: binding.ID, ClaimID: binding.ClaimID}
			if err := sdb.Instance().NewDelete().Model(&gone).Access(w.Access).Conn(tx).Scan(ctx, &gone); err != nil {
				return err
			}
		}
	}
	t := sdb.ObjectType(objectType)
	for claimID, access := range want {
		a := access
		binding := sdb.ClaimObject{
			ClaimID:    claimID,
			ObjectID:   &objectID,
			ObjectType: &t,
			Access:     &a,
			OwnerID:    w.OwnerID,
			RootID:     w.Access.RootID,
			CreatedBy:  w.Access.UserClaimID,
			Inherits:   true,
		}
		if err := sdb.Instance().NewInsert().Model(&binding).Access(w.Access).Conn(tx).Scan(ctx, &binding); err != nil {
			return err
		}
	}
	return nil
}

func getMemberships(ctx context.Context, campaignIDs []uuid.UUID) (map[uuid.UUID]membership, error) {
	held := map[uuid.UUID]membership{}
	if len(campaignIDs) == 0 {
		return held, nil
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.OBJECT_TYPE_ORGANIZATION, ObjectIDs: campaignIDs})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(bindings, func(a, b sdb.ClaimObject) int { return a.CreatedAt.Compare(b.CreatedAt) })
	bound := map[uuid.UUID][]uuid.UUID{}
	claims := make([]uuid.UUID, 0)
	guarded := map[uuid.UUID]bool{}
	for _, binding := range bindings {
		if binding.DeletedAt != nil || binding.ObjectID == nil || binding.EffectiveAccess == nil {
			continue
		}
		campaign := held[*binding.ObjectID]
		claimID := binding.ClaimID
		switch {
		case *binding.EffectiveAccess == sdb.ACCESS_READ:
			if guarded[claimID] {
				continue
			}
			guarded[claimID] = true
			campaign.guards = append(campaign.guards, db.Guard{ID: claimID, UserIDs: []uuid.UUID{}})
		case *binding.EffectiveAccess&sdb.ACCESS_MEMBER == 0:
			continue
		case *binding.EffectiveAccess&sdb.ACCESS_OWNER != 0:
			if campaign.ownerClaim != nil {
				continue
			}
			campaign.ownerClaim = &claimID
		default:
			if campaign.memberClaim != nil {
				continue
			}
			campaign.memberClaim = &claimID
		}
		held[*binding.ObjectID] = campaign
		if _, ok := bound[claimID]; !ok {
			claims = append(claims, claimID)
		}
		bound[claimID] = append(bound[claimID], *binding.ObjectID)
	}
	if len(claims) == 0 {
		return held, nil
	}
	grants, err := sdb.Instance().GetGrants(ctx, sdb.GrantFilters{ClaimIDs: claims, NoClients: true})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(grants, func(a, b sdb.UserClaim) int { return a.CreatedAt.Compare(b.CreatedAt) })
	now := time.Now()
	for _, grant := range grants {
		if grant.DeletedAt != nil || (grant.StartsAt != nil && grant.StartsAt.After(now)) || (grant.EndsAt != nil && !grant.EndsAt.After(now)) {
			continue
		}
		for _, campaignID := range bound[grant.ClaimID] {
			campaign := held[campaignID]
			switch {
			case guarded[grant.ClaimID]:
				for i := range campaign.guards {
					if campaign.guards[i].ID == grant.ClaimID {
						campaign.guards[i].UserIDs = append(campaign.guards[i].UserIDs, grant.UserID)
					}
				}
			case campaign.ownerClaim != nil && *campaign.ownerClaim == grant.ClaimID:
				campaign.owners = append(campaign.owners, grant.UserID)
			default:
				campaign.members = append(campaign.members, grant.UserID)
			}
			held[campaignID] = campaign
		}
	}
	if len(guarded) == 0 {
		return held, nil
	}
	guardIDs := make([]uuid.UUID, 0, len(guarded))
	for id := range guarded {
		guardIDs = append(guardIDs, id)
	}
	named, err := sdb.Instance().GetClaimsMany(ctx, guardIDs, nil)
	if err != nil {
		return nil, err
	}
	for campaignID, campaign := range held {
		kept := campaign.guards[:0]
		for _, guard := range campaign.guards {
			for _, claim := range named {
				if claim.ID != guard.ID || claim.DeletedAt != nil || claim.OwnerID != campaignID {
					continue
				}
				guard.Name = claim.Name
				if claim.Description != nil {
					guard.Description = *claim.Description
				}
				kept = append(kept, guard)
			}
		}
		campaign.guards = kept
		held[campaignID] = campaign
	}
	return held, nil
}

func GetVisible(ctx context.Context, objectType string, campaignID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	visible := make(map[uuid.UUID]bool, len(ids))
	if len(ids) == 0 {
		return visible, nil
	}
	memberships, err := getMemberships(ctx, []uuid.UUID{campaignID})
	if err != nil {
		return nil, err
	}
	memberClaim := memberships[campaignID].memberClaim
	if memberClaim == nil {
		return visible, nil
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{
		ObjectType: sdb.ObjectType(objectType),
		ObjectIDs:  ids,
		ClaimIDs:   []uuid.UUID{*memberClaim},
	})
	if err != nil {
		return nil, err
	}
	for _, binding := range bindings {
		if binding.DeletedAt == nil && binding.ObjectID != nil && binding.Access != nil && *binding.Access&sdb.ACCESS_READ != 0 {
			visible[*binding.ObjectID] = true
		}
	}
	return visible, nil
}

func putGrants(ctx context.Context, tx bun.Tx, w *Writer, claimID uuid.UUID, users []uuid.UUID) error {
	grants, err := sdb.Instance().GetGrants(ctx, sdb.GrantFilters{ClaimIDs: []uuid.UUID{claimID}, NoClients: true})
	if err != nil {
		return err
	}
	want := map[uuid.UUID]bool{}
	for _, user := range users {
		want[user] = true
	}
	for _, grant := range grants {
		if grant.DeletedAt != nil {
			continue
		}
		if want[grant.UserID] {
			delete(want, grant.UserID)
			continue
		}
		gone := sdb.UserClaim{ID: grant.ID, ClaimID: claimID}
		if err := sdb.Instance().NewDelete().Model(&gone).Access(w.Access).Conn(tx).Scan(ctx, &gone); err != nil {
			return err
		}
	}
	for user := range want {
		grant := sdb.UserClaim{ClaimID: claimID, UserID: user}
		if err := sdb.Instance().NewInsert().Model(&grant).Access(w.Access).Conn(tx).Scan(ctx, &grant); err != nil {
			return err
		}
	}
	return nil
}

func postGrant(ctx context.Context, tx bun.Tx, w *Writer, claimID, userID uuid.UUID) (uuid.UUID, error) {
	grant := sdb.UserClaim{ClaimID: claimID, UserID: userID}
	err := sdb.Instance().NewInsert().Model(&grant).Access(w.Access).Conn(tx).Scan(ctx, &grant)
	return grant.ID, err
}

func deleteGrant(ctx context.Context, tx bun.Tx, w *Writer, claimID, userID uuid.UUID) error {
	grants, err := sdb.Instance().GetGrants(ctx, sdb.GrantFilters{ClaimIDs: []uuid.UUID{claimID}, UserIDs: []uuid.UUID{userID}, NoClients: true})
	if err != nil {
		return err
	}
	for _, grant := range grants {
		if grant.DeletedAt != nil {
			continue
		}
		gone := sdb.UserClaim{ID: grant.ID, ClaimID: claimID}
		if err := sdb.Instance().NewDelete().Model(&gone).Access(w.Access).Conn(tx).Scan(ctx, &gone); err != nil {
			return err
		}
	}
	return nil
}

type rowShare struct {
	claimID *uuid.UUID
	db.Share
}

func getShares(ctx context.Context, objectType string, objectIDs []uuid.UUID) (map[uuid.UUID]rowShare, error) {
	shares := make(map[uuid.UUID]rowShare, len(objectIDs))
	for _, objectID := range objectIDs {
		shares[objectID] = rowShare{Share: db.Share{ShareUsers: []uuid.UUID{}, ShareCampaigns: []uuid.UUID{}}}
	}
	if len(objectIDs) == 0 {
		return shares, nil
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.ObjectType(objectType), ObjectIDs: objectIDs})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(bindings, func(a, b sdb.ClaimObject) int { return a.CreatedAt.Compare(b.CreatedAt) })
	bound := make([]sdb.ClaimObject, 0, len(bindings))
	claimIDs := make([]uuid.UUID, 0)
	seen := map[uuid.UUID]bool{}
	for _, binding := range bindings {
		if binding.DeletedAt != nil || binding.ObjectID == nil || binding.EffectiveAccess == nil || *binding.EffectiveAccess&sdb.ACCESS_READ == 0 {
			continue
		}
		bound = append(bound, binding)
		if !seen[binding.ClaimID] {
			seen[binding.ClaimID] = true
			claimIDs = append(claimIDs, binding.ClaimID)
		}
	}
	if len(claimIDs) == 0 {
		return shares, nil
	}
	claims, err := sdb.Instance().GetClaimsMany(ctx, claimIDs, nil)
	if err != nil {
		return nil, err
	}
	readerIDs := make([]uuid.UUID, 0)
	for _, claim := range claims {
		if claim.DeletedAt == nil && claim.Type == sdb.CLAIM_TYPE_USER && claim.Access == sdb.ACCESS_READ && !claim.Inherits {
			readerIDs = append(readerIDs, claim.ID)
		}
	}
	readers := map[uuid.UUID]bool{}
	if len(readerIDs) > 0 {
		held, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ClaimIDs: readerIDs})
		if err != nil {
			return nil, err
		}
		rows := map[uuid.UUID]map[uuid.UUID]bool{}
		elsewhere := map[uuid.UUID]bool{}
		for _, binding := range held {
			if binding.DeletedAt != nil || binding.ObjectID == nil || binding.ObjectType == nil {
				continue
			}
			switch {
			case string(*binding.ObjectType) == objectType:
				if rows[binding.ClaimID] == nil {
					rows[binding.ClaimID] = map[uuid.UUID]bool{}
				}
				rows[binding.ClaimID][*binding.ObjectID] = true
			case objectType == db.OBJECT_TYPE_RESOURCE && string(*binding.ObjectType) == db.OBJECT_TYPE_ASSET:
			default:
				elsewhere[binding.ClaimID] = true
			}
		}
		for _, claimID := range readerIDs {
			readers[claimID] = !elsewhere[claimID] && len(rows[claimID]) == 1
		}
	}
	shareIDs := make([]uuid.UUID, 0)
	for _, binding := range bound {
		share := shares[*binding.ObjectID]
		if share.claimID != nil || binding.Scope != nil || !readers[binding.ClaimID] {
			continue
		}
		claimID := binding.ClaimID
		share.claimID = &claimID
		shares[*binding.ObjectID] = share
		shareIDs = append(shareIDs, claimID)
	}
	organizations, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: sdb.OBJECT_TYPE_ORGANIZATION, ClaimIDs: claimIDs})
	if err != nil {
		return nil, err
	}
	organizationIDs := make([]uuid.UUID, 0)
	for _, binding := range organizations {
		if binding.DeletedAt == nil && binding.ObjectID != nil && !slices.Contains(organizationIDs, *binding.ObjectID) {
			organizationIDs = append(organizationIDs, *binding.ObjectID)
		}
	}
	campaigns, err := getCampaigns(ctx, organizationIDs)
	if err != nil {
		return nil, err
	}
	memberships, err := getMemberships(ctx, organizationIDs)
	if err != nil {
		return nil, err
	}
	players := map[uuid.UUID]uuid.UUID{}
	for _, campaign := range campaigns {
		if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
			players[*memberClaim] = campaign.ID
		}
	}
	for _, binding := range bound {
		campaignID, ok := players[binding.ClaimID]
		if !ok {
			continue
		}
		share := shares[*binding.ObjectID]
		if !slices.Contains(share.ShareCampaigns, campaignID) {
			share.ShareCampaigns = append(share.ShareCampaigns, campaignID)
			shares[*binding.ObjectID] = share
		}
	}
	if len(shareIDs) == 0 {
		return shares, nil
	}
	grants, err := sdb.Instance().GetGrants(ctx, sdb.GrantFilters{ClaimIDs: shareIDs, NoClients: true})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(grants, func(a, b sdb.UserClaim) int { return a.CreatedAt.Compare(b.CreatedAt) })
	holders := map[uuid.UUID][]uuid.UUID{}
	now := time.Now()
	for _, grant := range grants {
		if grant.DeletedAt != nil || (grant.StartsAt != nil && grant.StartsAt.After(now)) || (grant.EndsAt != nil && !grant.EndsAt.After(now)) {
			continue
		}
		if !slices.Contains(holders[grant.ClaimID], grant.UserID) {
			holders[grant.ClaimID] = append(holders[grant.ClaimID], grant.UserID)
		}
	}
	for objectID, share := range shares {
		if share.claimID != nil {
			if users, ok := holders[*share.claimID]; ok {
				share.ShareUsers = users
				shares[objectID] = share
			}
		}
	}
	return shares, nil
}

func putShare(ctx context.Context, tx bun.Tx, w *Writer, objectType string, objectID uuid.UUID, share *db.Share, fixed map[uuid.UUID]sdb.ClaimAccess, fixedManaged []uuid.UUID) error {
	want := map[uuid.UUID]sdb.ClaimAccess{}
	managed := append([]uuid.UUID{}, fixedManaged...)
	for claimID, access := range fixed {
		want[claimID] = access
	}
	read := sdb.ACCESS_READ
	current, err := getShares(ctx, objectType, []uuid.UUID{objectID})
	if err != nil {
		return err
	}
	previous := current[objectID]
	if len(share.ShareCampaigns) > 0 {
		campaigns, err := getCampaigns(ctx, share.ShareCampaigns)
		if err != nil {
			return err
		}
		memberships, err := getMemberships(ctx, share.ShareCampaigns)
		if err != nil {
			return err
		}
		for _, campaign := range campaigns {
			for _, claimID := range []*uuid.UUID{memberships[campaign.ID].ownerClaim, memberships[campaign.ID].memberClaim} {
				if claimID == nil {
					continue
				}
				managed = append(managed, *claimID)
				want[*claimID] = want[*claimID] | read
			}
		}
	}
	if previous.claimID == nil && len(share.ShareUsers) > 0 {
		claimID, err := postClaim(ctx, tx, w, "Readers", "Read on one shared page", sdb.ACCESS_READ)
		if err != nil {
			return err
		}
		previous.claimID = &claimID
	}
	if previous.claimID != nil {
		managed = append(managed, *previous.claimID)
		want[*previous.claimID] = want[*previous.claimID] | read
		if err := putGrants(ctx, tx, w, *previous.claimID, share.ShareUsers); err != nil {
			return err
		}
	}
	if len(previous.ShareCampaigns) > 0 {
		memberships, err := getMemberships(ctx, previous.ShareCampaigns)
		if err != nil {
			return err
		}
		for _, campaignID := range previous.ShareCampaigns {
			for _, claimID := range []*uuid.UUID{memberships[campaignID].ownerClaim, memberships[campaignID].memberClaim} {
				if claimID != nil {
					managed = append(managed, *claimID)
				}
			}
		}
	}
	page := map[uuid.UUID]sdb.ClaimAccess{}
	for claimID, access := range want {
		page[claimID] = access
	}
	if err := putBindings(ctx, tx, w, objectType, objectID, want, managed); err != nil {
		return err
	}
	if objectType != db.OBJECT_TYPE_RESOURCE {
		return nil
	}
	attached := make([]uuid.UUID, 0)
	if err := tx.NewSelect().Model((*db.ObjectAsset)(nil)).Column("asset_id").
		Where("object_id = ?", objectID).
		Where("object_type IN (?)", bun.In(getObjectTypes(db.OBJECT_TYPE_RESOURCE))).
		Scan(ctx, &attached); err != nil {
		return err
	}
	for _, assetID := range attached {
		if err := putAssetShare(ctx, tx, w, assetID, objectType, objectID, page, managed); err != nil {
			return err
		}
	}
	return nil
}

func getPageShare(ctx context.Context, objectType string, objectIDs []uuid.UUID) (map[uuid.UUID]sdb.ClaimAccess, error) {
	shared := map[uuid.UUID]sdb.ClaimAccess{}
	if len(objectIDs) == 0 {
		return shared, nil
	}
	if objectType == db.OBJECT_TYPE_CAMPAIGN {
		campaigns, err := getCampaigns(ctx, objectIDs)
		if err != nil {
			return nil, err
		}
		memberships, err := getMemberships(ctx, objectIDs)
		if err != nil {
			return nil, err
		}
		for _, campaign := range campaigns {
			if ownerClaim := memberships[campaign.ID].ownerClaim; ownerClaim != nil {
				shared[*ownerClaim] = shared[*ownerClaim] | sdb.ACCESS_ALL
			}
			if memberClaim := memberships[campaign.ID].memberClaim; memberClaim != nil {
				shared[*memberClaim] = shared[*memberClaim] | sdb.ACCESS_READ
			}
		}
		return shared, nil
	}
	bindings, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: db.OBJECT_TYPE_RESOURCE, ObjectIDs: objectIDs})
	if err != nil {
		return nil, err
	}
	for _, binding := range bindings {
		if binding.DeletedAt == nil && binding.Access != nil && *binding.Access&sdb.ACCESS_READ != 0 {
			shared[binding.ClaimID] = shared[binding.ClaimID] | sdb.ACCESS_READ
		}
	}
	return shared, nil
}

func putAssetShare(ctx context.Context, tx bun.Tx, w *Writer, assetID uuid.UUID, objectType string, objectID uuid.UUID, page map[uuid.UUID]sdb.ClaimAccess, managed []uuid.UUID) error {
	asset := db.Asset{ID: assetID}
	if err := tx.NewSelect().Model(&asset).Column("id", "sa_parent_id").WherePK().Scan(ctx); err != nil {
		return err
	}
	if _, err := sdb.Instance().MutationAccess(ctx, w.ActorID, assetID, db.OBJECT_TYPE_ASSET, sdb.ACCESS_OWNER); err != nil {
		if errors.Is(err, sdb.ErrNoAccess) || errors.Is(err, sdb.ErrNotFound) {
			return nil
		}
		return err
	}
	if asset.ParentID == uuid.Nil || asset.ParentID == asset.ID {
		return nil
	}
	folder, err := sdb.Instance().GetBindings(ctx, sdb.BindingFilters{ObjectType: db.OBJECT_TYPE_ASSET, ObjectIDs: []uuid.UUID{asset.ParentID}})
	if err != nil {
		return err
	}
	want := map[uuid.UUID]sdb.ClaimAccess{}
	for _, binding := range folder {
		if binding.DeletedAt == nil && binding.Access != nil {
			want[binding.ClaimID] = *binding.Access
		}
	}
	others := make([]db.ObjectAsset, 0)
	if err := tx.NewSelect().Model(&others).Column("object_id", "object_type").
		Where("asset_id = ?", assetID).
		Where("object_id <> ?", objectID).
		Where("object_type IN (?)", bun.In(append(getObjectTypes(db.OBJECT_TYPE_RESOURCE), getObjectTypes(db.OBJECT_TYPE_CAMPAIGN)...))).
		Scan(ctx); err != nil {
		return err
	}
	elsewhere := map[string][]uuid.UUID{}
	for _, other := range others {
		table, _ := GetObjectTable(other.ObjectType)
		elsewhere[table] = append(elsewhere[table], other.ObjectID)
	}
	for claimID, access := range page {
		want[claimID] = want[claimID] | access
	}
	for table, ids := range elsewhere {
		shared, err := getPageShare(ctx, table, ids)
		if err != nil {
			return err
		}
		for claimID, access := range shared {
			want[claimID] = want[claimID] | access
		}
	}
	reach := append([]uuid.UUID{}, managed...)
	for claimID := range want {
		reach = append(reach, claimID)
	}
	return putBindings(ctx, tx, w, db.OBJECT_TYPE_ASSET, assetID, want, reach)
}

func postGuard(ctx context.Context, tx bun.Tx, w *Writer, campaignID uuid.UUID, name, description string) (uuid.UUID, error) {
	claimID, err := postClaim(ctx, tx, w, name, description, sdb.ACCESS_READ)
	if err != nil {
		return uuid.Nil, err
	}
	return claimID, putBindings(ctx, tx, w, string(sdb.OBJECT_TYPE_ORGANIZATION), campaignID, map[uuid.UUID]sdb.ClaimAccess{claimID: sdb.ACCESS_READ}, nil)
}
