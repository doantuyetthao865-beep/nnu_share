package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalculateContributorRebateUsesActualCostAndRate(t *testing.T) {
	got, err := CalculateContributorRebate(10, 90)
	require.NoError(t, err)
	require.Equal(t, 9.0, got)
}

func TestCalculateContributorRebateRejectsInvalidRate(t *testing.T) {
	_, err := CalculateContributorRebate(10, 100.01)
	require.ErrorIs(t, err, ErrContributorInvalidRate)
}

func TestSubmitResourceUsesTrustedModeAfterGroupApproval(t *testing.T) {
	repo := &contributorGroupServiceStub{
		member: &ContributorGroupMember{GroupID: 70, UserID: 11, Role: ContributorMemberRoleMember, Status: ContributorMemberStatusActive},
		group:  &ContributorGroup{ID: 7, GroupID: 70, ReviewMode: ContributorReviewModeTrustedAfterApproval, ReviewStatus: ContributorGroupStatusApproved},
	}
	svc := NewContributorGroupService(repo, nil)
	resource, err := svc.SubmitResource(context.Background(), 11, 7, SubmitContributorResourceRequest{
		Name: "api", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
	})
	require.NoError(t, err)
	require.Equal(t, ContributorResourceStatusApproved, resource.ReviewStatus)
	require.Equal(t, int64(70), resource.GroupID)
}

func TestSubmitResourceNormalizesAPIKeyTypeAlias(t *testing.T) {
	repo := &contributorGroupServiceStub{
		member: &ContributorGroupMember{GroupID: 70, UserID: 11, Role: ContributorMemberRoleOwner, Status: ContributorMemberStatusActive},
		group:  &ContributorGroup{ID: 7, GroupID: 70, ReviewMode: ContributorReviewModeAlwaysReview, ReviewStatus: ContributorGroupStatusDraft},
	}
	svc := NewContributorGroupService(repo, nil)

	_, err := svc.SubmitResource(context.Background(), 11, 7, SubmitContributorResourceRequest{
		Name: "shared channel", Platform: PlatformOpenAI, Type: "api_key",
		Credentials: map[string]any{"base_url": "https://upstream.example/v1", "api_key": "secret"},
	})

	require.NoError(t, err)
	require.Equal(t, AccountTypeAPIKey, repo.submittedRequest.Type)
}

func TestSubmitResourceRejectsUnsupportedAccountType(t *testing.T) {
	repo := &contributorGroupServiceStub{
		member: &ContributorGroupMember{GroupID: 70, UserID: 11, Role: ContributorMemberRoleOwner, Status: ContributorMemberStatusActive},
		group:  &ContributorGroup{ID: 7, GroupID: 70, ReviewMode: ContributorReviewModeAlwaysReview, ReviewStatus: ContributorGroupStatusDraft},
	}
	svc := NewContributorGroupService(repo, nil)

	_, err := svc.SubmitResource(context.Background(), 11, 7, SubmitContributorResourceRequest{
		Name: "invalid", Platform: PlatformOpenAI, Type: "subscription",
	})

	require.ErrorIs(t, err, ErrContributorInvalidState)
}

func TestRemovedMemberCannotUpdateOrDisableContributorResource(t *testing.T) {
	repo := &contributorGroupServiceStub{
		group:    &ContributorGroup{ID: 7, GroupID: 70, ReviewMode: ContributorReviewModeAlwaysReview, ReviewStatus: ContributorGroupStatusApproved},
		member:   &ContributorGroupMember{GroupID: 70, UserID: 11, Status: ContributorMemberStatusRemoved},
		resource: &ContributorResource{ID: 31, GroupID: 70, OwnerUserID: 11},
	}
	svc := NewContributorGroupService(repo, nil)
	_, err := svc.UpdateResource(context.Background(), 11, 31, SubmitContributorResourceRequest{Name: "changed"})
	require.ErrorIs(t, err, ErrContributorNotAuthorized)
	require.ErrorIs(t, svc.DisableResource(context.Background(), 11, 31, "", false), ErrContributorNotAuthorized)
}

func TestOwnerCanSubmitDraftContributorGroupForReview(t *testing.T) {
	repo := &contributorGroupServiceStub{
		group:  &ContributorGroup{ID: 7, GroupID: 70, CreatorUserID: 11, ReviewStatus: ContributorGroupStatusDraft},
		member: &ContributorGroupMember{GroupID: 70, UserID: 11, Role: ContributorMemberRoleOwner, Status: ContributorMemberStatusActive},
	}
	svc := NewContributorGroupService(repo, nil)
	require.NoError(t, svc.SubmitGroup(context.Background(), 11, 7))
	require.Equal(t, ContributorGroupStatusPending, repo.submittedStatus)
}

type contributorGroupServiceStub struct {
	member           *ContributorGroupMember
	group            *ContributorGroup
	resource         *ContributorResource
	memberGroupID    int64
	submittedStatus  string
	submittedRequest SubmitContributorResourceRequest
}

func (s *contributorGroupServiceStub) CreateGroup(context.Context, *ContributorGroup, string, string, string) error {
	return nil
}
func (s *contributorGroupServiceStub) GetGroup(context.Context, int64) (*ContributorGroup, error) {
	return s.group, nil
}
func (s *contributorGroupServiceStub) GetGroupByStorageID(context.Context, int64) (*ContributorGroup, error) {
	return s.group, nil
}
func (s *contributorGroupServiceStub) ListGroupsForUser(context.Context, int64) ([]ContributorGroup, error) {
	return nil, nil
}
func (s *contributorGroupServiceStub) ListGroups(context.Context, string) ([]ContributorGroup, error) {
	return nil, nil
}
func (s *contributorGroupServiceStub) UpdateGroupReview(context.Context, int64, string, string, *int64, string) error {
	return nil
}
func (s *contributorGroupServiceStub) UpdateGroupReviewStatus(_ context.Context, _ int64, status string) error {
	s.submittedStatus = status
	return nil
}
func (s *contributorGroupServiceStub) UpdateGroupShare(context.Context, int64, float64, float64) error {
	return nil
}
func (s *contributorGroupServiceStub) GetMember(_ context.Context, groupID, _ int64) (*ContributorGroupMember, error) {
	s.memberGroupID = groupID
	return s.member, nil
}
func (s *contributorGroupServiceStub) UpsertMemberInvite(context.Context, *ContributorGroupMember) error {
	return nil
}
func (s *contributorGroupServiceStub) SetMemberStatus(context.Context, int64, int64, string) error {
	return nil
}
func (s *contributorGroupServiceStub) ListMembers(context.Context, int64) ([]ContributorGroupMember, error) {
	return nil, nil
}

func (s *contributorGroupServiceStub) CreateResource(_ context.Context, groupID, ownerID int64, req SubmitContributorResourceRequest, status string) (*ContributorResource, error) {
	s.submittedRequest = req
	s.resource = &ContributorResource{GroupID: groupID, OwnerUserID: ownerID, ReviewStatus: status}
	return s.resource, nil
}
func (s *contributorGroupServiceStub) GetResource(context.Context, int64) (*ContributorResource, error) {
	return s.resource, nil
}
func (s *contributorGroupServiceStub) UpdateResource(context.Context, int64, int64, SubmitContributorResourceRequest, string) (*ContributorResource, error) {
	return nil, nil
}
func (s *contributorGroupServiceStub) SetResourceReview(context.Context, int64, string, string, int64) error {
	return nil
}
func (s *contributorGroupServiceStub) DisableResource(context.Context, int64, string) error {
	return nil
}
func (s *contributorGroupServiceStub) TransferResource(context.Context, int64, int64) error {
	return nil
}
func (s *contributorGroupServiceStub) ListResources(context.Context, int64, *int64) ([]ContributorResource, error) {
	return nil, nil
}
func (s *contributorGroupServiceStub) ListRevenue(context.Context, int64, ContributorRevenueFilter) (ContributorRevenuePage, error) {
	return ContributorRevenuePage{}, nil
}
func (s *contributorGroupServiceStub) ListDebts(context.Context, int64) ([]ContributorRevenueDebt, error) {
	return nil, nil
}
func (s *contributorGroupServiceStub) ReverseRevenue(context.Context, int64) error { return nil }
