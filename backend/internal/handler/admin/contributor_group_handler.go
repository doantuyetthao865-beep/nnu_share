package admin

import (
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ContributorGroupHandler struct {
	service *service.ContributorGroupService
}

func NewContributorGroupHandler(svc *service.ContributorGroupService) *ContributorGroupHandler {
	return &ContributorGroupHandler{service: svc}
}

type reviewContributorResourceRequest struct {
	Approved bool   `json:"approved"`
	Reason   string `json:"reason"`
}

type reviewContributorGroupRequest struct {
	Approved   bool     `json:"approved"`
	Reason     string   `json:"reason"`
	Mode       string   `json:"review_mode" binding:"required"`
	Rate       *float64 `json:"rebate_rate_percent"`
	Multiplier *float64 `json:"approved_rate_multiplier"`
}

type transferContributorResourceRequest struct {
	OwnerUserID int64 `json:"owner_user_id" binding:"required"`
}

type reverseContributorRevenueRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *ContributorGroupHandler) List(c *gin.Context) {
	items, err := h.service.ListGroups(c.Request.Context(), c.Query("status"))
	if err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

func (h *ContributorGroupHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	group, err := h.service.GetGroupDetailForAdmin(c.Request.Context(), id)
	if err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, group)
}

func (h *ContributorGroupHandler) Review(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	var req reviewContributorGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	rate, multiplier := service.DefaultContributorRebateRatePercent, 1.0
	if req.Rate != nil {
		rate = *req.Rate
	}
	if req.Multiplier != nil {
		multiplier = *req.Multiplier
	}
	if err := h.service.SetGroupReviewAndShare(c.Request.Context(), subject.UserID, id, req.Mode, rate, multiplier, service.ReviewDecision{Approved: req.Approved, Reason: req.Reason}); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "updated"})
}

func (h *ContributorGroupHandler) Suspend(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid contributor group ID")
		return
	}
	if err := h.service.SuspendGroup(c.Request.Context(), subject.UserID, id, c.Query("reason")); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": service.ContributorGroupStatusSuspended})
}

func (h *ContributorGroupHandler) ReviewResource(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	var req reviewContributorResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.service.ReviewResource(c.Request.Context(), subject.UserID, id, service.ReviewDecision{Approved: req.Approved, Reason: req.Reason}); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "updated"})
}

func (h *ContributorGroupHandler) DisableResource(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	if err := h.service.DisableResource(c.Request.Context(), subject.UserID, id, c.Query("reason"), true); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "disabled"})
}

func (h *ContributorGroupHandler) ShowSecret(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	account, err := h.service.ShowResourceSecret(c.Request.Context(), subject.UserID, id, true, c.ClientIP())
	if err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"credentials": account.Credentials, "extra": account.Extra})
}

func (h *ContributorGroupHandler) TransferResource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid resource ID")
		return
	}
	var req transferContributorResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.service.TransferResource(c.Request.Context(), id, req.OwnerUserID); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "transferred"})
}

func (h *ContributorGroupHandler) Revenue(c *gin.Context) {
	ownerID, err := strconv.ParseInt(c.Query("owner_user_id"), 10, 64)
	if err != nil || ownerID <= 0 {
		response.BadRequest(c, "owner_user_id is required")
		return
	}
	page, pageSize := response.ParsePagination(c)
	filter := service.ContributorRevenueFilter{Page: page, PageSize: pageSize, EntryType: c.Query("entry_type")}
	if rawGroupID := c.Query("group_id"); rawGroupID != "" {
		groupID, err := strconv.ParseInt(rawGroupID, 10, 64)
		if err != nil {
			response.BadRequest(c, "Invalid group_id")
			return
		}
		filter.GroupID = &groupID
	}
	result, err := h.service.GetRevenue(c.Request.Context(), ownerID, filter)
	if err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *ContributorGroupHandler) Debts(c *gin.Context) {
	ownerID, err := strconv.ParseInt(c.Query("owner_user_id"), 10, 64)
	if err != nil || ownerID <= 0 {
		response.BadRequest(c, "owner_user_id is required")
		return
	}
	items, err := h.service.ListDebts(c.Request.Context(), ownerID)
	if err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"items": items})
}

func (h *ContributorGroupHandler) ReverseRevenue(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Admin not authenticated")
		return
	}
	ledgerID, err := strconv.ParseInt(c.Param("ledger_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid ledger ID")
		return
	}
	var req reverseContributorRevenueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.service.ReverseRevenue(c.Request.Context(), subject.UserID, ledgerID, req.Reason); err != nil {
		respondAdminContributorError(c, err)
		return
	}
	response.Success(c, gin.H{"status": "reversed"})
}

func respondAdminContributorError(c *gin.Context, err error) {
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
