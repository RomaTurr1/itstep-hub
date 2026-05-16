package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/itstep-hub/backend/internal/config"
	"github.com/itstep-hub/backend/internal/handler"
	"github.com/itstep-hub/backend/internal/middleware"
)

func Setup(cfg config.Config, h *handler.Handler) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.GET("/api/health", h.Health)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}

		api.GET("/posts", middleware.OptionalAuth(cfg), h.ListPosts)
		api.GET("/clubs", h.ListClubs)
		api.GET("/clubs/:id", h.GetClub)
		api.GET("/news", h.ListNews)
		api.GET("/news/:id", h.GetNews)
		api.GET("/navigation", h.ListNavigation)
		api.GET("/search", h.Search)
		api.GET("/users/:id", h.GetUser)

		protected := api.Group("")
		protected.Use(middleware.Auth(cfg))
		{
			protected.GET("/auth/me", h.Me)
			protected.PUT("/users/me", h.UpdateMe)

			protected.POST("/posts", h.CreatePost)
			protected.PUT("/posts/:id", h.UpdatePost)
			protected.DELETE("/posts/:id", h.DeletePost)
			protected.POST("/posts/:id/comments", h.AddComment)
			protected.POST("/posts/:id/reactions", h.AddReaction)

			protected.GET("/friends", h.ListFriends)
			protected.GET("/friends/requests", h.FriendRequests)
			protected.POST("/friends/request/:userId", h.SendFriendRequest)
			protected.POST("/friends/accept/:requestId", h.AcceptFriend)
			protected.POST("/friends/reject/:requestId", h.RejectFriend)
			protected.DELETE("/friends/:userId", h.RemoveFriend)

			protected.GET("/chat/conversations", h.ListConversations)
			protected.GET("/chat/:userId/messages", h.GetMessages)
			protected.POST("/chat/:userId/messages", h.SendMessage)

			protected.POST("/clubs/:id/join", h.JoinClub)
			protected.DELETE("/clubs/:id/leave", h.LeaveClub)

			admin := protected.Group("/admin")
			admin.Use(middleware.AdminOnly())
			{
				admin.POST("/news", h.AdminCreateNews)
				admin.PUT("/news/:id", h.AdminUpdateNews)
				admin.DELETE("/news/:id", h.AdminDeleteNews)
				admin.POST("/posts/:id/hide", h.AdminHidePost)
				admin.POST("/clubs", h.AdminCreateClub)
				admin.PUT("/clubs/:id", h.AdminUpdateClub)
				admin.DELETE("/clubs/:id", h.AdminDeleteClub)
				admin.GET("/users", h.AdminListUsers)
				admin.PUT("/users/:id/role", h.AdminSetRole)
				admin.DELETE("/users/:id", h.AdminDeleteUser)
			}
		}
	}
	return r
}
