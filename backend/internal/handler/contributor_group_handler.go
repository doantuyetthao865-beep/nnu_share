package handler

import (
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// ContributorGroupHandler exposes the authenticated contributor workflow.
type ContributorGroupHandler struct {
	service *service.ContributorGroupService
}

func NewContributorGroupHandler(svc *service.ContributorGroupService) *ContributorGroupHandler {
	return &ContributorGroupHandler{service: svc}
}

type createContributorGroupRequest struct {
	Name                   string   `json:"name" binding:"required"`
	Description            string   `json:"description"`
	Platform               string   `json:"platform"`
	ProposedRateMultiplier *float64 `json:"proposed_rate_multiplier"`
	ReviewMode             string   `json:"review_mode"`
}

type inviteContributorMemberRequest struct {
	UserID int64 `json:"user_id" binding:"required"`
}

type submitContributorResourceRequest struct {
	Name        string         `json:"name" binding:"required"`
	Platform    string         `json:"platform" binding:"required"`
	Type        string         `json:"type" binding:"required"`
	Credentials map[string]any `json:"credentials"`
	Extra       map[string]any `json:"extra"`
}

func (h *ContributorGroupHandler) ListGroups(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.service.ListGroupsForUser(c.Request.Context(), subject.UserID)
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

func (h *ContributorGroupHandler) CreateGroup(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req createContributorGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	multiplier := 1.0
	if req.ProposedRateMultiplier != nil {
		multiplier = *req.ProposedRateMultiplier
	}
	group, err := h.service.CreateGroup(c.Request.Context(), subject.UserID, service.CreateContributorGroupRequest{
		Name: req.Name, Description: req.Description, Platform: req.Platform,
		ProposedRateMultiplier: multiplier, ReviewMode: req.ReviewMode,
	})
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, group)
}

func (h *ContributorGroupHandler) GetGroup(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	group, err := h.service.GetGroupDetail(c.Request.Context(), subject.UserID, groupID)
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, group)
}

func (h *ContributorGroupHandler) SubmitGroup(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	if err := h.service.SubmitGroup(c.Request.Context(), subject.UserID, groupID); err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": service.ContributorGroupStatusPending})
}

func (h *ContributorGroupHandler) InviteMember(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	var req inviteContributorMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.service.InviteMember(c.Request.Context(), subject.UserID, groupID, req.UserID); err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "invited"})
}

func (h *ContributorGroupHandler) AcceptInvite(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	if err := h.service.AcceptInvite(c.Request.Context(), subject.UserID, groupID); err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "active"})
}

func (h *ContributorGroupHandler) RemoveMember(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}
	if err := h.service.RemoveMember(c.Request.Context(), subject.UserID, groupID, userID); err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "removed"})
}

func (h *ContributorGroupHandler) SubmitResource(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	groupID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	var req submitContributorResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resource, err := h.service.SubmitResource(c.Request.Context(), subject.UserID, groupID, service.SubmitContributorResourceRequest{
		Name: req.Name, Platform: req.Platform, Type: req.Type, Credentials: req.Credentials, Extra: req.Extra,
	})
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, resource)
}

func (h *ContributorGroupHandler) UpdateResource(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	resourceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	var req submitContributorResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resource, err := h.service.UpdateResource(c.Request.Context(), subject.UserID, resourceID, service.SubmitContributorResourceRequest{
		Name: req.Name, Platform: req.Platform, Type: req.Type, Credentials: req.Credentials, Extra: req.Extra,
	})
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, resource)
}

func (h *ContributorGroupHandler) ShowSecret(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	resourceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	account, err := h.service.ShowResourceSecret(c.Request.Context(), subject.UserID, resourceID, false, c.ClientIP())
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"credentials": account.Credentials, "extra": account.Extra})
}

func (h *ContributorGroupHandler) DisableResource(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	resourceID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	if err := h.service.DisableResource(c.Request.Context(), subject.UserID, resourceID, c.Query("reason"), false); err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "disabled"})
}

func (h *ContributorGroupHandler) Revenue(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	page, pageSize := response.ParsePagination(c)
	result, err := h.service.GetRevenue(c.Request.Context(), subject.UserID, service.ContributorRevenueFilter{Page: page, PageSize: pageSize, EntryType: c.Query("entry_type")})
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ContributorGroupHandler) Debts(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.service.ListDebts(c.Request.Context(), subject.UserID)
	if err != nil {
		respondContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

func respondContributorError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrContributorNotAuthorized):
		response.Forbidden(c, err.Error())
	case errors.Is(err, service.ErrContributorGroupNotFound), errors.Is(err, service.ErrContributorResourceNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrContributorMemberExists), errors.Is(err, service.ErrContributorInvalidState), errors.Is(err, service.ErrContributorRevenueAlreadyReversed):
		response.Error(c, 409, err.Error())
	case errors.Is(err, service.ErrContributorInvalidRate):
		response.BadRequest(c, err.Error())
	default:
		response.ErrorFrom(c, err)
	}
}
