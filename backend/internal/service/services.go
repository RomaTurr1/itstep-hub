package service

import (
	"errors"

	"github.com/itstep-hub/backend/internal/config"
	"github.com/itstep-hub/backend/internal/models"
	"github.com/itstep-hub/backend/internal/repository"
	"github.com/itstep-hub/backend/internal/utils"
	"gorm.io/gorm"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
)

type Services struct {
	SQL   *repository.SQLRepository
	Mongo *repository.MongoRepository
	Cfg   config.Config
}

func New(sql *repository.SQLRepository, mongo *repository.MongoRepository, cfg config.Config) *Services {
	return &Services{SQL: sql, Mongo: mongo, Cfg: cfg}
}

func (s *Services) Register(email, password, firstName, lastName string) (*models.User, string, error) {
	if _, err := s.SQL.UserByEmail(email); err == nil {
		return nil, "", ErrConflict
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, "", err
	}
	u := &models.User{
		Email: email, Password: hash,
		FirstName: firstName, LastName: lastName,
		Role: models.RoleStudent,
	}
	if err := s.SQL.CreateUser(u); err != nil {
		return nil, "", err
	}
	token, err := utils.GenerateToken(u.ID, string(u.Role), s.Cfg.JWTSecret)
	return u, token, err
}

func (s *Services) Login(email, password string) (*models.User, string, error) {
	u, err := s.SQL.UserByEmail(email)
	if err != nil {
		return nil, "", ErrUnauthorized
	}
	if !utils.CheckPassword(u.Password, password) {
		return nil, "", ErrUnauthorized
	}
	token, err := utils.GenerateToken(u.ID, string(u.Role), s.Cfg.JWTSecret)
	return u, token, err
}

func (s *Services) GetProfile(id uint) (*models.User, error) {
	return s.SQL.UserByID(id)
}

func (s *Services) UpdateProfile(id uint, updates map[string]interface{}) (*models.User, error) {
	u, err := s.SQL.UserByID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	if v, ok := updates["firstName"].(string); ok {
		u.FirstName = v
	}
	if v, ok := updates["lastName"].(string); ok {
		u.LastName = v
	}
	if v, ok := updates["groupName"].(string); ok {
		u.GroupName = v
	}
	if v, ok := updates["course"].(float64); ok {
		u.Course = int(v)
	}
	if v, ok := updates["direction"].(string); ok {
		u.Direction = v
	}
	if v, ok := updates["avatarUrl"].(string); ok {
		u.AvatarURL = v
	}
	if v, ok := updates["bio"].(string); ok {
		u.Bio = v
	}
	if v, ok := updates["interests"].(string); ok {
		u.Interests = v
	}
	if err := s.SQL.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Services) CreatePost(userID uint, content, imageURL string) (*models.Post, error) {
	p := &models.Post{UserID: userID, Content: content, ImageURL: imageURL}
	if err := s.SQL.CreatePost(p); err != nil {
		return nil, err
	}
	return s.SQL.PostByID(p.ID)
}

func (s *Services) UpdatePost(userID, postID uint, content string) (*models.Post, error) {
	p, err := s.SQL.PostByID(postID)
	if err != nil {
		return nil, ErrNotFound
	}
	if p.UserID != userID {
		return nil, ErrForbidden
	}
	p.Content = content
	if err := s.SQL.UpdatePost(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Services) DeletePost(userID, postID uint, isAdmin bool) error {
	p, err := s.SQL.PostByID(postID)
	if err != nil {
		return ErrNotFound
	}
	if !isAdmin && p.UserID != userID {
		return ErrForbidden
	}
	return s.SQL.DeletePost(postID)
}

func (s *Services) HidePost(postID uint) error {
	p, err := s.SQL.PostByID(postID)
	if err != nil {
		return ErrNotFound
	}
	p.IsHidden = true
	return s.SQL.UpdatePost(p)
}

func (s *Services) AddComment(userID, postID uint, content string) (*models.Comment, error) {
	if _, err := s.SQL.PostByID(postID); err != nil {
		return nil, ErrNotFound
	}
	c := &models.Comment{PostID: postID, UserID: userID, Content: content}
	if err := s.SQL.CreateComment(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Services) ToggleReaction(userID, postID uint, emoji string) error {
	if _, err := s.SQL.PostByID(postID); err != nil {
		return ErrNotFound
	}
	return s.SQL.UpsertReaction(postID, userID, emoji)
}

func (s *Services) SendFriendRequest(requesterID, addresseeID uint) error {
	if requesterID == addresseeID {
		return ErrConflict
	}
	if _, err := s.SQL.UserByID(addresseeID); err != nil {
		return ErrNotFound
	}
	existing, err := s.SQL.FindFriendship(requesterID, addresseeID)
	if err == nil {
		if existing.Status == models.FriendAccepted {
			return ErrConflict
		}
		if existing.Status == models.FriendPending {
			return ErrConflict
		}
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return s.SQL.CreateFriendship(&models.Friendship{
		RequesterID: requesterID, AddresseeID: addresseeID, Status: models.FriendPending,
	})
}

func (s *Services) RespondFriendRequest(userID, requestID uint, accept bool) error {
	var f models.Friendship
	if err := s.SQL.DB.First(&f, requestID).Error; err != nil {
		return ErrNotFound
	}
	if f.AddresseeID != userID {
		return ErrForbidden
	}
	if accept {
		f.Status = models.FriendAccepted
	} else {
		f.Status = models.FriendRejected
	}
	return s.SQL.UpdateFriendship(&f)
}

func (s *Services) RemoveFriend(userID, friendID uint) error {
	f, err := s.SQL.FindFriendship(userID, friendID)
	if err != nil {
		return ErrNotFound
	}
	return s.SQL.DeleteFriendship(f.ID)
}

func (s *Services) SendMessage(senderID, receiverID uint, content string) (*repository.ChatMessage, error) {
	if _, err := s.SQL.UserByID(receiverID); err != nil {
		return nil, ErrNotFound
	}
	msg := &repository.ChatMessage{SenderID: senderID, ReceiverID: receiverID, Content: content}
	if err := s.Mongo.SaveMessage(msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func (s *Services) Search(query, kind string) (interface{}, error) {
	switch kind {
	case "users":
		return s.SQL.SearchUsers(query)
	case "posts":
		return s.SQL.SearchPosts(query)
	case "clubs":
		return s.SQL.SearchClubs(query)
	case "news":
		return s.SQL.SearchNews(query)
	default:
		users, _ := s.SQL.SearchUsers(query)
		posts, _ := s.SQL.SearchPosts(query)
		clubs, _ := s.SQL.SearchClubs(query)
		news, _ := s.SQL.SearchNews(query)
		return map[string]interface{}{
			"users": users, "posts": posts, "clubs": clubs, "news": news,
		}, nil
	}
}
