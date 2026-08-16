package httptransport

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry022/internal/application"
	"github.com/wyw14/cry022/internal/domain"
	appmw "github.com/wyw14/cry022/internal/middleware"
)

type Handler struct {
	Auth          *application.AuthService
	Clubs    *application.ClubService
	Events         *application.EventService
	Discovery     *application.DiscoveryService
	Collaboration *application.CollaborationService
	Admin         *application.AdminService
	Ready         func() error
}

func (h *Handler) Health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func (h *Handler) Readiness(c *gin.Context) {
	if h.Ready != nil {
		if err := h.Ready(); err != nil {
			c.JSON(http.StatusServiceUnavailable, appmw.ErrorBody(c, "not_ready", "database is unavailable", nil))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

func (h *Handler) Register(c *gin.Context) {
	var in struct {
		Email       string `json:"email" binding:"required,email"`
		Password    string `json:"password" binding:"required,min=10"`
		DisplayName string `json:"display_name" binding:"required,max=80"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	user, err := h.Auth.Register(c.Request.Context(), in.Email, in.Password, in.DisplayName)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *Handler) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	tokens, err := h.Auth.Login(c.Request.Context(), in.Email, in.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, tokens)
}

func (h *Handler) Refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	tokens, err := h.Auth.Refresh(c.Request.Context(), in.RefreshToken)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, tokens)
}

func (h *Handler) Logout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	if err := h.Auth.Logout(c.Request.Context(), in.RefreshToken); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CreateClub(c *gin.Context) {
	var in struct {
		Name string `json:"name" binding:"required,max=120"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	ws, err := h.Clubs.Create(c.Request.Context(), appmw.ActorID(c), in.Name, appmw.Meta(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ws)
}

func (h *Handler) Invite(c *gin.Context) {
	var in struct {
		Email string               `json:"email" binding:"required,email"`
		Role  domain.ClubRole `json:"role" binding:"required,oneof=admin member visitor"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	invite, err := h.Clubs.Invite(c.Request.Context(), appmw.ActorID(c), c.Param("clubID"), in.Email, in.Role, appmw.Meta(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, invite)
}

func (h *Handler) AcceptInvitation(c *gin.Context) {
	if err := h.Clubs.AcceptInvitation(c.Request.Context(), appmw.ActorID(c), c.Param("invitationID")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) TransferOwnership(c *gin.Context) {
	var in struct {
		TargetUserID string `json:"target_user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	if err := h.Clubs.TransferOwnership(c.Request.Context(), appmw.ActorID(c), c.Param("clubID"), in.TargetUserID, appmw.Meta(c)); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) CreateEvent(c *gin.Context) {
	var in struct {
		Title      string                `json:"title" binding:"required,max=200"`
		Body       string                `json:"body" binding:"max=20000"`
		Type       string                `json:"type" binding:"required"`
		Visibility domain.EventVisibility `json:"visibility" binding:"required,oneof=public club private"`
		Priority   int                   `json:"priority" binding:"min=0,max=5"`
		Tags       []string              `json:"tags"`
		AssigneeID string                `json:"assignee_id"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	event, err := h.Events.Create(c.Request.Context(), appmw.ActorID(c), c.GetHeader("Idempotency-Key"), application.CreateEventInput{ClubID: c.Param("clubID"), Title: in.Title, Body: in.Body, Type: in.Type, Visibility: in.Visibility, Priority: in.Priority, Tags: in.Tags, AssigneeID: in.AssigneeID}, appmw.Meta(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, event)
}

func (h *Handler) TransitionEvent(c *gin.Context) {
	var in struct {
		Status domain.EventStatus `json:"status" binding:"required,oneof=draft published archived"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	event, err := h.Events.Transition(c.Request.Context(), appmw.ActorID(c), c.Param("eventID"), in.Status, appmw.Meta(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, event)
}

func (h *Handler) SearchEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	items, err := h.Discovery.Search(c.Request.Context(), appmw.ActorID(c), c.Param("clubID"), application.SearchFilter{Query: c.Query("q"), AuthorID: c.Query("author_id"), Status: domain.EventStatus(c.Query("status")), Page: page, PageSize: size, Sort: c.Query("sort")})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "page": page, "page_size": size})
}

func (h *Handler) Activity(c *gin.Context) {
	items, err := h.Discovery.RecentActivity(c.Request.Context(), appmw.ActorID(c), c.Param("clubID"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) Comment(c *gin.Context) {
	var in struct {
		Body     string   `json:"body" binding:"required,max=5000"`
		Mentions []string `json:"mentions"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, err)
		return
	}
	comment, err := h.Collaboration.Comment(c.Request.Context(), appmw.ActorID(c), c.Param("eventID"), in.Body, in.Mentions, appmw.Meta(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *Handler) ClubStats(c *gin.Context) {
	stats, err := h.Discovery.ClubStats(c.Request.Context(), appmw.ActorID(c), c.Param("clubID"), time.Now().UTC())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *Handler) AdminStats(c *gin.Context) {
	stats, err := h.Admin.PlatformStats(c.Request.Context(), appmw.ActorID(c), time.Now().UTC())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func writeError(c *gin.Context, err error) {
	status, code, message := http.StatusBadRequest, "invalid_request", err.Error()
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", "resource not found"
	case errors.Is(err, domain.ErrForbidden):
		status, code, message = http.StatusForbidden, "forbidden", "operation is not allowed"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrTokenReplayed):
		status, code, message = http.StatusConflict, "conflict", "resource state conflicts with the request"
	}
	c.JSON(status, appmw.ErrorBody(c, code, message, nil))
}
