package httptransport

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry022/internal/application"
	appmw "github.com/wyw14/cry022/internal/middleware"
	"go.uber.org/zap"
)

func Router(h *Handler, tokens application.TokenManager, logger *zap.Logger, timeout time.Duration, origins []string) *gin.Engine {
	r := gin.New()
	r.Use(appmw.RequestID(), appmw.Recover(logger), appmw.Logger(logger), appmw.SecurityHeaders(), appmw.CORS(origins), appmw.Timeout(timeout))
	r.GET("/healthz", h.Health)
	r.GET("/readyz", h.Readiness)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", h.Register)
		v1.POST("/auth/login", h.Login)
		v1.POST("/auth/refresh", h.Refresh)
		v1.POST("/auth/logout", h.Logout)
	}
	secured := v1.Group("")
	secured.Use(appmw.Auth(tokens))
	{
		secured.POST("/clubs", h.CreateClub)
		secured.POST("/clubs/:clubID/invitations", h.Invite)
		secured.POST("/invitations/:invitationID/accept", h.AcceptInvitation)
		secured.POST("/clubs/:clubID/transfer", h.TransferOwnership)
		secured.POST("/clubs/:clubID/events", h.CreateEvent)
		secured.GET("/clubs/:clubID/events", h.SearchEvents)
		secured.GET("/clubs/:clubID/activity", h.Activity)
		secured.GET("/clubs/:clubID/stats", h.ClubStats)
		secured.PATCH("/events/:eventID/status", h.TransitionEvent)
		secured.POST("/events/:eventID/comments", h.Comment)
		secured.GET("/admin/stats", h.AdminStats)
	}
	return r
}
