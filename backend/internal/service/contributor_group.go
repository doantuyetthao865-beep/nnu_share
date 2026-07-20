package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	ContributorReviewModeAlwaysReview         = "always_review"
	ContributorReviewModeTrustedAfterApproval = "trusted_after_approval"
	ContributorGroupStatusDraft               = "draft"
	ContributorGroupStatusPending             = "pending"
	ContributorGroupStatusApproved            = "approved"
	ContributorGroupStatusRejected            = "rejected"
	ContributorGroupStatusSuspended           = "suspended"
	ContributorMemberRoleOwner                = "owner"
	ContributorMemberRoleMember               = "member"
	ContributorMemberStatusInvited            = "invited"
	ContributorMemberStatusActive             = "active"
	ContributorMemberStatusRemoved            = "removed"
	ContributorResourceStatusPending          = "pending"
	ContributorResourceStatusApproved         = "approved"
	ContributorResourceStatusRejected         = "rejected"
	ContributorResourceStatusDisabled         = "disabled"
	ContributorLedgerEntryRebate              = "rebate"
	ContributorLedgerEntryReversal            = "reversal"
	ContributorLedgerEntryDebtRecovery        = "debt_recovery"
	DefaultContributorRebateRatePercent       = 90.0
)

var (
	ErrContributorGroupNotFound          = errors.New("contributor group not found")
	ErrContributorNotAuthorized          = errors.New("not authorized for contributor group")
	ErrContributorMemberExists           = errors.New("contributor group member already exists")
	ErrContributorInvalidState           = errors.New("invalid contributor state transition")
	ErrContributorInvalidRate            = errors.New("contributor rebate rate must be between 0 and 100")
	ErrContributorResourceNotFound       = errors.New("contributor resource not found")
	ErrContributorRevenueAlreadyReversed = errors.New("contributor revenue already reversed")
)

// ContributorGroup is the contributor-owned layer over an existing group.
type ContributorGroup struct {
	ID                     int64      `json:"id"`
	GroupID                int64      `json:"group_id"`
	CreatorUserID          int64      `json:"creator_user_id"`
	ReviewMode             string     `json:"review_mode"`
	ReviewStatus           string     `json:"review_status"`
	ProposedRateMultiplier float64    `json:"proposed_rate_multiplier"`
	ApprovedRateMultiplier float64    `json:"approved_rate_multiplier"`
	RebateRatePercent      float64    `json:"rebate_rate_percent"`
	ApprovedAt             *time.Time `json:"approved_at,omitempty"`
	ApprovedBy             *int64     `json:"approved_by,omitempty"`
	RejectionReason        string     `json:"rejection_reason"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type ContributorGroupMember struct {
	ID        int64      `json:"id"`
	GroupID   int64      `json:"group_id"`
	UserID    int64      `json:"user_id"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
	InvitedBy *int64     `json:"invited_by,omitempty"`
	JoinedAt  *time.Time `json:"joined_at,omitempty"`
	RemovedAt *time.Time `json:"removed_at,omitempty"`
}

type ContributorResource struct {
	ID              int64      `json:"id"`
	GroupID         int64      `json:"group_id"`
	AccountID       int64      `json:"account_id"`
	OwnerUserID     int64      `json:"owner_user_id"`
	ReviewStatus    string     `json:"review_status"`
	ResourceVersion int        `json:"resource_version"`
	SubmittedAt     time.Time  `json:"submitted_at"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	ReviewedBy      *int64     `json:"reviewed_by,omitempty"`
	DisabledReason  string     `json:"disabled_reason"`
	Account         *Account   `json:"account,omitempty"`
}

type ContributorRevenueLedgerEntry struct {
	ID                int64     `json:"id"`
	UsageLogID        *int64    `json:"usage_log_id,omitempty"`
	RequestID         string    `json:"request_id"`
	APIKeyID          int64     `json:"api_key_id"`
	GroupID           *int64    `json:"group_id,omitempty"`
	AccountID         *int64    `json:"account_id,omitempty"`
	OwnerUserID       int64     `json:"owner_user_id"`
	EntryType         string    `json:"entry_type"`
	GrossAmount       float64   `json:"gross_amount"`
	RebateRatePercent float64   `json:"rebate_rate_percent"`
	RebateAmount      float64   `json:"rebate_amount"`
	BalanceBefore     *float64  `json:"balance_before,omitempty"`
	BalanceAfter      *float64  `json:"balance_after,omitempty"`
	ReversalOf        *int64    `json:"reversal_of,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type ContributorRevenueDebt struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	SourceLedgerID  int64      `json:"source_ledger_id"`
	Amount          float64    `json:"amount"`
	RemainingAmount float64    `json:"remaining_amount"`
	Status          string     `json:"status"`
	SettledAt       *time.Time `json:"settled_at,omitempty"`
}

type CreateContributorGroupRequest struct {
	Name                   string  `json:"name"`
	Description            string  `json:"description"`
	Platform               string  `json:"platform"`
	ProposedRateMultiplier float64 `json:"proposed_rate_multiplier"`
	ReviewMode             string  `json:"review_mode"`
}

type SubmitContributorResourceRequest struct {
	Name        string         `json:"name"`
	Platform    string         `json:"platform"`
	Type        string         `json:"type"`
	Credentials map[string]any `json:"credentials"`
	Extra       map[string]any `json:"extra"`
}

type ReviewDecision struct {
	Approved bool   `json:"approved"`
	Reason   string `json:"reason"`
}

type ContributorRevenueFilter struct {
	Page      int
	PageSize  int
	GroupID   *int64
	EntryType string
	Start     *time.Time
	End       *time.Time
}

type ContributorRevenuePage struct {
	Items       []ContributorRevenueLedgerEntry `json:"items"`
	Total       int64                           `json:"total"`
	TotalGross  float64                         `json:"total_gross"`
	TotalRebate float64                         `json:"total_rebate"`
	OpenDebt    float64                         `json:"open_debt"`
}

type ContributorGroupDetail struct {
	Group     ContributorGroup         `json:"group"`
	Members   []ContributorGroupMember `json:"members"`
	Resources []ContributorResource    `json:"resources"`
}

// ContributorGroupRepository is deliberately narrower than the account/group repositories.
// It keeps contributor authorization and financial snapshots behind one boundary.
type ContributorGroupRepository interface {
	CreateGroup(ctx context.Context, group *ContributorGroup, groupName, description, platform string) error
	GetGroup(ctx context.Context, id int64) (*ContributorGroup, error)
	GetGroupByStorageID(ctx context.Context, groupID int64) (*ContributorGroup, error)
	ListGroupsForUser(ctx context.Context, userID int64) ([]ContributorGroup, error)
	ListGroups(ctx context.Context, status string) ([]ContributorGroup, error)
	UpdateGroupReview(ctx context.Context, id int64, status, mode string, approvedBy *int64, reason string) error
	UpdateGroupReviewStatus(ctx context.Context, id int64, status string) error
	UpdateGroupShare(ctx context.Context, id int64, multiplier, rebateRate float64) error
	GetMember(ctx context.Context, groupID, userID int64) (*ContributorGroupMember, error)
	UpsertMemberInvite(ctx context.Context, member *ContributorGroupMember) error
	SetMemberStatus(ctx context.Context, groupID, userID int64, status string) error
	ListMembers(ctx context.Context, groupID int64) ([]ContributorGroupMember, error)
	CreateResource(ctx context.Context, groupID, ownerUserID int64, req SubmitContributorResourceRequest, status string) (*ContributorResource, error)
	GetResource(ctx context.Context, resourceID int64) (*ContributorResource, error)
	UpdateResource(ctx context.Context, resourceID, ownerUserID int64, req SubmitContributorResourceRequest, status string) (*ContributorResource, error)
	SetResourceReview(ctx context.Context, resourceID int64, status, reason string, reviewedBy int64) error
	DisableResource(ctx context.Context, resourceID int64, reason string) error
	TransferResource(ctx context.Context, resourceID, newOwnerUserID int64) error
	ListResources(ctx context.Context, groupID int64, ownerUserID *int64) ([]ContributorResource, error)
	ListRevenue(ctx context.Context, userID int64, filter ContributorRevenueFilter) (ContributorRevenuePage, error)
	ListDebts(ctx context.Context, userID int64) ([]ContributorRevenueDebt, error)
	ReverseRevenue(ctx context.Context, ledgerID int64) error
}

// ContributorGroupService owns contributor permissions and lifecycle transitions.
type ContributorGroupService struct {
	repo      ContributorGroupRepository
	auditLogs *AuditLogService
}

func NewContributorGroupService(repo ContributorGroupRepository, auditLogs *AuditLogService) *ContributorGroupService {
	return &ContributorGroupService{repo: repo, auditLogs: auditLogs}
}

func (s *ContributorGroupService) CreateGroup(ctx context.Context, ownerID int64, req CreateContributorGroupRequest) (*ContributorGroup, error) {
	if s == nil || s.repo == nil || ownerID <= 0 || strings.TrimSpace(req.Name) == "" {
		return nil, ErrContributorInvalidState
	}
	if req.ProposedRateMultiplier < 0 || math.IsNaN(req.ProposedRateMultiplier) || math.IsInf(req.ProposedRateMultiplier, 0) {
		return nil, fmt.Errorf("invalid proposed rate multiplier: %w", ErrContributorInvalidState)
	}
	if req.ProposedRateMultiplier == 0 {
		req.ProposedRateMultiplier = 1
	}
	if req.ReviewMode == "" {
		req.ReviewMode = ContributorReviewModeTrustedAfterApproval
	}
	if req.ReviewMode != ContributorReviewModeAlwaysReview && req.ReviewMode != ContributorReviewModeTrustedAfterApproval {
		return nil, fmt.Errorf("invalid review mode: %w", ErrContributorInvalidState)
	}
	group := &ContributorGroup{
		CreatorUserID:          ownerID,
		ReviewMode:             req.ReviewMode,
		ReviewStatus:           ContributorGroupStatusDraft,
		ProposedRateMultiplier: req.ProposedRateMultiplier,
		ApprovedRateMultiplier: req.ProposedRateMultiplier,
		RebateRatePercent:      DefaultContributorRebateRatePercent,
	}
	if err := s.repo.CreateGroup(ctx, group, strings.TrimSpace(req.Name), strings.TrimSpace(req.Description), strings.TrimSpace(req.Platform)); err != nil {
		return nil, err
	}
	return group, nil
}

func (s *ContributorGroupService) InviteMember(ctx context.Context, actorID, groupID, inviteeID int64) error {
	if actorID <= 0 || inviteeID <= 0 || actorID == inviteeID {
		return ErrContributorNotAuthorized
	}
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return ErrContributorGroupNotFound
	}
	member, err := s.repo.GetMember(ctx, group.GroupID, actorID)
	if err != nil || member.Status != ContributorMemberStatusActive || member.Role != ContributorMemberRoleOwner {
		return ErrContributorNotAuthorized
	}
	return s.repo.UpsertMemberInvite(ctx, &ContributorGroupMember{
		GroupID: group.GroupID, UserID: inviteeID, Role: ContributorMemberRoleMember,
		Status: ContributorMemberStatusInvited, InvitedBy: &actorID,
	})
}

func (s *ContributorGroupService) AcceptInvite(ctx context.Context, userID, groupID int64) error {
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return ErrContributorGroupNotFound
	}
	member, err := s.repo.GetMember(ctx, group.GroupID, userID)
	if err != nil || member.Status != ContributorMemberStatusInvited {
		return ErrContributorInvalidState
	}
	return s.repo.SetMemberStatus(ctx, group.GroupID, userID, ContributorMemberStatusActive)
}

func (s *ContributorGroupService) SubmitGroup(ctx context.Context, ownerID, groupID int64) error {
	if ownerID <= 0 {
		return ErrContributorNotAuthorized
	}
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return ErrContributorGroupNotFound
	}
	if group.CreatorUserID != ownerID {
		return ErrContributorNotAuthorized
	}
	member, err := s.repo.GetMember(ctx, group.GroupID, ownerID)
	if err != nil || member.Status != ContributorMemberStatusActive || member.Role != ContributorMemberRoleOwner {
		return ErrContributorNotAuthorized
	}
	if group.ReviewStatus != ContributorGroupStatusDraft && group.ReviewStatus != ContributorGroupStatusRejected {
		return ErrContributorInvalidState
	}
	return s.repo.UpdateGroupReviewStatus(ctx, groupID, ContributorGroupStatusPending)
}

func (s *ContributorGroupService) RemoveMember(ctx context.Context, actorID, groupID, userID int64) error {
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return ErrContributorGroupNotFound
	}
	actor, err := s.repo.GetMember(ctx, group.GroupID, actorID)
	if err != nil || actor.Status != ContributorMemberStatusActive || actor.Role != ContributorMemberRoleOwner || actorID == userID {
		return ErrContributorNotAuthorized
	}
	return s.repo.SetMemberStatus(ctx, group.GroupID, userID, ContributorMemberStatusRemoved)
}

func (s *ContributorGroupService) SubmitResource(ctx context.Context, ownerID, groupID int64, req SubmitContributorResourceRequest) (*ContributorResource, error) {
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return nil, ErrContributorGroupNotFound
	}
	if err := s.requireActiveMember(ctx, group.GroupID, ownerID); err != nil {
		return nil, err
	}
	normalized, err := normalizeContributorResourceRequest(req)
	if err != nil {
		return nil, err
	}
	status := ContributorResourceStatusPending
	if group.ReviewStatus == ContributorGroupStatusApproved && group.ReviewMode == ContributorReviewModeTrustedAfterApproval {
		status = ContributorResourceStatusApproved
	}
	return s.repo.CreateResource(ctx, group.GroupID, ownerID, normalized, status)
}

func (s *ContributorGroupService) ReviewResource(ctx context.Context, adminID, resourceID int64, decision ReviewDecision) error {
	if adminID <= 0 {
		return ErrContributorNotAuthorized
	}
	status := ContributorResourceStatusRejected
	if decision.Approved {
		status = ContributorResourceStatusApproved
	}
	return s.repo.SetResourceReview(ctx, resourceID, status, strings.TrimSpace(decision.Reason), adminID)
}

func (s *ContributorGroupService) SetGroupReviewAndShare(ctx context.Context, adminID, groupID int64, mode string, rate, multiplier float64, decision ReviewDecision) error {
	if adminID <= 0 || (mode != ContributorReviewModeAlwaysReview && mode != ContributorReviewModeTrustedAfterApproval) {
		return ErrContributorNotAuthorized
	}
	if err := ValidateContributorRebateRate(rate); err != nil {
		return err
	}
	if multiplier < 0 || math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
		return ErrContributorInvalidState
	}
	status := ContributorGroupStatusRejected
	if decision.Approved {
		status = ContributorGroupStatusApproved
	}
	if err := s.repo.UpdateGroupShare(ctx, groupID, multiplier, rate); err != nil {
		return err
	}
	return s.repo.UpdateGroupReview(ctx, groupID, status, mode, &adminID, strings.TrimSpace(decision.Reason))
}

func (s *ContributorGroupService) DisableResource(ctx context.Context, actorID, resourceID int64, reason string, isAdmin bool) error {
	resource, err := s.repo.GetResource(ctx, resourceID)
	if err != nil {
		return ErrContributorResourceNotFound
	}
	if !isAdmin && resource.OwnerUserID != actorID {
		return ErrContributorNotAuthorized
	}
	if !isAdmin {
		if err := s.requireActiveMember(ctx, resource.GroupID, actorID); err != nil {
			return err
		}
	}
	return s.repo.DisableResource(ctx, resourceID, strings.TrimSpace(reason))
}

func (s *ContributorGroupService) UpdateResource(ctx context.Context, ownerID, resourceID int64, req SubmitContributorResourceRequest) (*ContributorResource, error) {
	resource, err := s.repo.GetResource(ctx, resourceID)
	if err != nil || resource == nil {
		return nil, ErrContributorResourceNotFound
	}
	if resource.OwnerUserID != ownerID {
		return nil, ErrContributorNotAuthorized
	}
	if err := s.requireActiveMember(ctx, resource.GroupID, ownerID); err != nil {
		return nil, err
	}
	normalized, err := normalizeContributorResourceRequest(req)
	if err != nil {
		return nil, err
	}
	group, err := s.repo.GetGroupByStorageID(ctx, resource.GroupID)
	if err != nil || group == nil {
		return nil, ErrContributorGroupNotFound
	}
	status := ContributorResourceStatusPending
	if group.ReviewStatus == ContributorGroupStatusApproved && group.ReviewMode == ContributorReviewModeTrustedAfterApproval {
		status = ContributorResourceStatusApproved
	}
	return s.repo.UpdateResource(ctx, resourceID, ownerID, normalized, status)
}

func normalizeContributorResourceRequest(req SubmitContributorResourceRequest) (SubmitContributorResourceRequest, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Platform = strings.ToLower(strings.TrimSpace(req.Platform))
	req.Type = strings.ToLower(strings.TrimSpace(req.Type))
	if req.Name == "" || req.Platform == "" {
		return SubmitContributorResourceRequest{}, ErrContributorInvalidState
	}
	switch req.Type {
	case "api_key", "api-key", AccountTypeUpstream:
		req.Type = AccountTypeAPIKey
	case AccountTypeAPIKey, AccountTypeOAuth, AccountTypeSetupToken, AccountTypeBedrock, AccountTypeServiceAccount:
	default:
		return SubmitContributorResourceRequest{}, fmt.Errorf("unsupported contributor resource type %q: %w", req.Type, ErrContributorInvalidState)
	}
	if req.Credentials == nil {
		req.Credentials = map[string]any{}
	}
	if req.Extra == nil {
		req.Extra = map[string]any{}
	}
	return req, nil
}

func (s *ContributorGroupService) ShowResourceSecret(ctx context.Context, actorID, resourceID int64, isAdmin bool, clientIP string) (*Account, error) {
	resource, err := s.repo.GetResource(ctx, resourceID)
	if err != nil || (!isAdmin && resource.OwnerUserID != actorID) {
		return nil, ErrContributorNotAuthorized
	}
	if resource.Account == nil {
		return nil, ErrContributorResourceNotFound
	}
	if s.auditLogs != nil {
		s.auditLogs.Record(&AuditLog{ActorUserID: &actorID, Action: "contributor.resource.show_secret", Method: "POST", ClientIP: clientIP, Extra: map[string]any{"resource_id": resourceID, "group_id": resource.GroupID}})
	}
	return resource.Account, nil
}

func (s *ContributorGroupService) GetRevenue(ctx context.Context, userID int64, filter ContributorRevenueFilter) (ContributorRevenuePage, error) {
	if userID <= 0 {
		return ContributorRevenuePage{}, ErrContributorNotAuthorized
	}
	return s.repo.ListRevenue(ctx, userID, filter)
}

func (s *ContributorGroupService) ListGroupsForUser(ctx context.Context, userID int64) ([]ContributorGroup, error) {
	if userID <= 0 || s == nil || s.repo == nil {
		return nil, ErrContributorNotAuthorized
	}
	return s.repo.ListGroupsForUser(ctx, userID)
}

func (s *ContributorGroupService) GetGroup(ctx context.Context, groupID int64) (*ContributorGroup, error) {
	if groupID <= 0 || s == nil || s.repo == nil {
		return nil, ErrContributorGroupNotFound
	}
	return s.repo.GetGroup(ctx, groupID)
}

func (s *ContributorGroupService) GetGroupDetail(ctx context.Context, userID, groupID int64) (*ContributorGroupDetail, error) {
	group, err := s.GetGroup(ctx, groupID)
	if err != nil {
		return nil, err
	}
	member, err := s.repo.GetMember(ctx, group.GroupID, userID)
	if err != nil || (member.Status != ContributorMemberStatusInvited && member.Status != ContributorMemberStatusActive) {
		return nil, ErrContributorNotAuthorized
	}
	members, err := s.repo.ListMembers(ctx, group.GroupID)
	if err != nil {
		return nil, err
	}
	resources, err := s.repo.ListResources(ctx, group.GroupID, nil)
	if err != nil {
		return nil, err
	}
	return &ContributorGroupDetail{Group: *group, Members: members, Resources: resources}, nil
}

func (s *ContributorGroupService) GetGroupDetailForAdmin(ctx context.Context, groupID int64) (*ContributorGroupDetail, error) {
	group, err := s.GetGroup(ctx, groupID)
	if err != nil {
		return nil, err
	}
	members, err := s.repo.ListMembers(ctx, group.GroupID)
	if err != nil {
		return nil, err
	}
	resources, err := s.repo.ListResources(ctx, group.GroupID, nil)
	if err != nil {
		return nil, err
	}
	return &ContributorGroupDetail{Group: *group, Members: members, Resources: resources}, nil
}

func (s *ContributorGroupService) ListGroups(ctx context.Context, status string) ([]ContributorGroup, error) {
	if s == nil || s.repo == nil {
		return nil, ErrContributorNotAuthorized
	}
	return s.repo.ListGroups(ctx, strings.TrimSpace(status))
}

func (s *ContributorGroupService) ListDebts(ctx context.Context, userID int64) ([]ContributorRevenueDebt, error) {
	if userID <= 0 {
		return nil, ErrContributorNotAuthorized
	}
	return s.repo.ListDebts(ctx, userID)
}

func (s *ContributorGroupService) TransferResource(ctx context.Context, resourceID, newOwnerUserID int64) error {
	if resourceID <= 0 || newOwnerUserID <= 0 {
		return ErrContributorNotAuthorized
	}
	return s.repo.TransferResource(ctx, resourceID, newOwnerUserID)
}

func (s *ContributorGroupService) SuspendGroup(ctx context.Context, adminID, groupID int64, reason string) error {
	if adminID <= 0 || groupID <= 0 {
		return ErrContributorNotAuthorized
	}
	group, err := s.repo.GetGroup(ctx, groupID)
	if err != nil || group == nil {
		return ErrContributorGroupNotFound
	}
	if group.ReviewStatus != ContributorGroupStatusApproved {
		return ErrContributorInvalidState
	}
	if err := s.repo.UpdateGroupReview(ctx, groupID, ContributorGroupStatusSuspended, group.ReviewMode, &adminID, strings.TrimSpace(reason)); err != nil {
		return err
	}
	return nil
}

func (s *ContributorGroupService) ReverseRevenue(ctx context.Context, adminID, ledgerID int64, reason string) error {
	if adminID <= 0 || ledgerID <= 0 || s == nil || s.repo == nil {
		return ErrContributorNotAuthorized
	}
	if err := s.repo.ReverseRevenue(ctx, ledgerID); err != nil {
		return err
	}
	if s.auditLogs != nil {
		s.auditLogs.Record(&AuditLog{
			ActorUserID: &adminID,
			Action:      "contributor.revenue.reverse",
			Method:      "POST",
			Extra:       map[string]any{"ledger_id": ledgerID, "reason": strings.TrimSpace(reason)},
		})
	}
	return nil
}

func (s *ContributorGroupService) requireActiveMember(ctx context.Context, groupID, userID int64) error {
	member, err := s.repo.GetMember(ctx, groupID, userID)
	if err != nil || member.Status != ContributorMemberStatusActive {
		return ErrContributorNotAuthorized
	}
	return nil
}

func ValidateContributorRebateRate(rate float64) error {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > 100 {
		return ErrContributorInvalidRate
	}
	return nil
}

func CalculateContributorRebate(actualCost, rate float64) (float64, error) {
	if actualCost < 0 || math.IsNaN(actualCost) || math.IsInf(actualCost, 0) {
		return 0, errors.New("actual cost must be a finite non-negative amount")
	}
	if err := ValidateContributorRebateRate(rate); err != nil {
		return 0, err
	}
	return math.Round(actualCost*rate*1e8/100) / 1e8, nil
}

// MaskContributorAccount returns a copy safe for list/detail responses. The
// explicit show-secret endpoint intentionally bypasses this helper.
func MaskContributorAccount(account *Account) *Account {
	if account == nil {
		return nil
	}
	copyAccount := *account
	if account.Credentials != nil {
		copyAccount.Credentials = make(map[string]any, len(account.Credentials))
		for key, value := range account.Credentials {
			if IsSensitiveCredentialKey(key) {
				copyAccount.Credentials[key] = "********"
				continue
			}
			copyAccount.Credentials[key] = value
		}
	}
	return &copyAccount
}
