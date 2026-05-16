package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/itstep-hub/backend/internal/middleware"
	"github.com/itstep-hub/backend/internal/models"
	"github.com/itstep-hub/backend/internal/service"
)

type Handler struct {
	Svc *service.Services
}

func New(svc *service.Services) *Handler {
	return &Handler{Svc: svc}
}

func (h *Handler) userResponse(u *models.User) gin.H {
	return gin.H{
		"id": u.ID, "email": u.Email, "firstName": u.FirstName, "lastName": u.LastName,
		"groupName": u.GroupName, "course": u.Course, "direction": u.Direction,
		"avatarUrl": u.AvatarURL, "bio": u.Bio, "interests": u.Interests, "role": u.Role,
		"createdAt": u.CreatedAt,
	}
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=6"`
		FirstName string `json:"firstName" binding:"required"`
		LastName  string `json:"lastName" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, token, err := h.Svc.Register(req.Email, req.Password, req.FirstName, req.LastName)
	if err == service.ErrConflict {
		c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": h.userResponse(u), "token": token})
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, token, err := h.Svc.Login(req.Email, req.Password)
	if err == service.ErrUnauthorized {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": h.userResponse(u), "token": token})
}

func (h *Handler) Me(c *gin.Context) {
	u, err := h.Svc.GetProfile(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, h.userResponse(u))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.Svc.UpdateProfile(middleware.GetUserID(c), body)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, h.userResponse(u))
}

func (h *Handler) GetUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	u, err := h.Svc.GetProfile(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	friends, _ := h.Svc.SQL.AcceptedFriends(uint(id))
	clubs, _ := h.Svc.SQL.ListClubs()
	var userClubs []models.Club
	for _, cl := range clubs {
		for _, m := range cl.Members {
			if m.UserID == uint(id) {
				userClubs = append(userClubs, cl)
			}
		}
	}
	posts, _ := h.Svc.SQL.UserPosts(uint(id))
	c.JSON(http.StatusOK, gin.H{
		"user": h.userResponse(u), "friends": friends, "clubs": userClubs, "posts": posts,
	})
}

func (h *Handler) ListPosts(c *gin.Context) {
	isAdmin := false
	if role, ok := c.Get(middleware.ContextRole); ok && role == string(models.RoleAdmin) {
		isAdmin = true
	}
	posts, err := h.Svc.SQL.ListPosts(isAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, posts)
}

func (h *Handler) CreatePost(c *gin.Context) {
	var req struct {
		Content  string `json:"content" binding:"required"`
		ImageURL string `json:"imageUrl"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Svc.CreatePost(middleware.GetUserID(c), req.Content, req.ImageURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) UpdatePost(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p, err := h.Svc.UpdatePost(middleware.GetUserID(c), uint(id), req.Content)
	if err == service.ErrForbidden {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your post"})
		return
	}
	if err == service.ErrNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) DeletePost(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	isAdmin := c.GetString(middleware.ContextRole) == string(models.RoleAdmin)
	if err := h.Svc.DeletePost(middleware.GetUserID(c), uint(id), isAdmin); err != nil {
		status := http.StatusInternalServerError
		if err == service.ErrForbidden {
			status = http.StatusForbidden
		}
		if err == service.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) AddComment(c *gin.Context) {
	postID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	comment, err := h.Svc.AddComment(middleware.GetUserID(c), uint(postID), req.Content)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *Handler) AddReaction(c *gin.Context) {
	postID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Emoji string `json:"emoji" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.ToggleReaction(middleware.GetUserID(c), uint(postID), req.Emoji); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusOK)
}

func (h *Handler) ListFriends(c *gin.Context) {
	friends, err := h.Svc.SQL.AcceptedFriends(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, friends)
}

func (h *Handler) FriendRequests(c *gin.Context) {
	list, err := h.Svc.SQL.PendingRequests(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) SendFriendRequest(c *gin.Context) {
	targetID, _ := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err := h.Svc.SendFriendRequest(middleware.GetUserID(c), uint(targetID)); err != nil {
		status := http.StatusBadRequest
		if err == service.ErrNotFound {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (h *Handler) AcceptFriend(c *gin.Context) {
	reqID, _ := strconv.ParseUint(c.Param("requestId"), 10, 64)
	if err := h.Svc.RespondFriendRequest(middleware.GetUserID(c), uint(reqID), true); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) RejectFriend(c *gin.Context) {
	reqID, _ := strconv.ParseUint(c.Param("requestId"), 10, 64)
	if err := h.Svc.RespondFriendRequest(middleware.GetUserID(c), uint(reqID), false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) RemoveFriend(c *gin.Context) {
	friendID, _ := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err := h.Svc.RemoveFriend(middleware.GetUserID(c), uint(friendID)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListConversations(c *gin.Context) {
	peers, err := h.Svc.Mongo.ListConversations(middleware.GetUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var result []gin.H
	for _, pid := range peers {
		u, _ := h.Svc.GetProfile(pid)
		if u != nil {
			result = append(result, gin.H{"userId": u.ID, "user": h.userResponse(u)})
		}
	}
	c.JSON(http.StatusOK, gin.H{"conversations": result, "mongoEnabled": h.Svc.Mongo.Enabled()})
}

func (h *Handler) GetMessages(c *gin.Context) {
	peerID, _ := strconv.ParseUint(c.Param("userId"), 10, 64)
	msgs, err := h.Svc.Mongo.GetConversation(middleware.GetUserID(c), uint(peerID), 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, msgs)
}

func (h *Handler) SendMessage(c *gin.Context) {
	peerID, _ := strconv.ParseUint(c.Param("userId"), 10, 64)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	msg, err := h.Svc.SendMessage(middleware.GetUserID(c), uint(peerID), req.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) ListClubs(c *gin.Context) {
	clubs, _ := h.Svc.SQL.ListClubs()
	c.JSON(http.StatusOK, clubs)
}

func (h *Handler) GetClub(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	club, err := h.Svc.SQL.ClubByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, club)
}

func (h *Handler) JoinClub(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Svc.SQL.JoinClub(uint(id), middleware.GetUserID(c)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) LeaveClub(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	_ = h.Svc.SQL.LeaveClub(uint(id), middleware.GetUserID(c))
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListNews(c *gin.Context) {
	items, _ := h.Svc.SQL.ListNews()
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetNews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	n, err := h.Svc.SQL.NewsByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) ListNavigation(c *gin.Context) {
	items, _ := h.Svc.SQL.ListNavigation()
	c.JSON(http.StatusOK, items)
}

func (h *Handler) Search(c *gin.Context) {
	q := c.Query("q")
	kind := c.DefaultQuery("type", "all")
	result, err := h.Svc.Search(q, kind)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// Admin handlers
func (h *Handler) AdminCreateNews(c *gin.Context) {
	var n models.News
	if err := c.ShouldBindJSON(&n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	n.AuthorID = middleware.GetUserID(c)
	if err := h.Svc.SQL.CreateNews(&n); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (h *Handler) AdminUpdateNews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	n, err := h.Svc.SQL.NewsByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if err := c.ShouldBindJSON(n); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Svc.SQL.UpdateNews(n)
	c.JSON(http.StatusOK, n)
}

func (h *Handler) AdminDeleteNews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	_ = h.Svc.SQL.DeleteNews(uint(id))
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminHidePost(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Svc.HidePost(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminCreateClub(c *gin.Context) {
	var club models.Club
	if err := c.ShouldBindJSON(&club); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.SQL.CreateClub(&club); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, club)
}

func (h *Handler) AdminUpdateClub(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	club, err := h.Svc.SQL.ClubByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if err := c.ShouldBindJSON(club); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_ = h.Svc.SQL.UpdateClub(club)
	c.JSON(http.StatusOK, club)
}

func (h *Handler) AdminDeleteClub(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	_ = h.Svc.SQL.DeleteClub(uint(id))
	c.Status(http.StatusNoContent)
}

func (h *Handler) AdminListUsers(c *gin.Context) {
	users, _ := h.Svc.SQL.AllUsers()
	var safe []gin.H
	for _, u := range users {
		safe = append(safe, h.userResponse(&u))
	}
	c.JSON(http.StatusOK, safe)
}

func (h *Handler) AdminSetRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Role models.Role `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.SQL.SetUserRole(uint(id), req.Role); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) AdminDeleteUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	_ = h.Svc.SQL.DeleteUser(uint(id))
	c.Status(http.StatusNoContent)
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"mongo":  h.Svc.Mongo.Enabled(),
	})
}
