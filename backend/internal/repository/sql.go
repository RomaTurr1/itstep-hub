package repository

import (
	"os"
	"path/filepath"

	"github.com/itstep-hub/backend/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type SQLRepository struct {
	DB *gorm.DB
}

func NewSQL(dbPath string) (*SQLRepository, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Comment{},
		&models.Reaction{},
		&models.Friendship{},
		&models.Club{},
		&models.ClubMember{},
		&models.News{},
		&models.NavigationItem{},
	); err != nil {
		return nil, err
	}
	return &SQLRepository{DB: db}, nil
}

func (r *SQLRepository) UserByEmail(email string) (*models.User, error) {
	var u models.User
	if err := r.DB.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) UserByID(id uint) (*models.User, error) {
	var u models.User
	if err := r.DB.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *SQLRepository) CreateUser(u *models.User) error {
	return r.DB.Create(u).Error
}

func (r *SQLRepository) UpdateUser(u *models.User) error {
	return r.DB.Save(u).Error
}

func (r *SQLRepository) ListUsers(limit int, excludeID uint) ([]models.User, error) {
	var users []models.User
	q := r.DB.Limit(limit).Order("created_at desc")
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	return users, q.Find(&users).Error
}

func (r *SQLRepository) SearchUsers(q string) ([]models.User, error) {
	var users []models.User
	like := "%" + q + "%"
	err := r.DB.Where(
		"first_name LIKE ? OR last_name LIKE ? OR email LIKE ? OR group_name LIKE ?",
		like, like, like, like,
	).Limit(20).Find(&users).Error
	return users, err
}

func (r *SQLRepository) CreatePost(p *models.Post) error {
	return r.DB.Create(p).Error
}

func (r *SQLRepository) PostByID(id uint) (*models.Post, error) {
	var p models.Post
	err := r.DB.Preload("User").Preload("Comments.User").Preload("Reactions").
		First(&p, id).Error
	return &p, err
}

func (r *SQLRepository) ListPosts(includeHidden bool) ([]models.Post, error) {
	var posts []models.Post
	q := r.DB.Preload("User").Preload("Comments").Preload("Reactions").Order("created_at desc")
	if !includeHidden {
		q = q.Where("is_hidden = ?", false)
	}
	return posts, q.Find(&posts).Error
}

func (r *SQLRepository) UserPosts(userID uint) ([]models.Post, error) {
	var posts []models.Post
	err := r.DB.Where("user_id = ? AND is_hidden = ?", userID, false).
		Preload("User").Preload("Comments").Preload("Reactions").
		Order("created_at desc").Find(&posts).Error
	return posts, err
}

func (r *SQLRepository) UpdatePost(p *models.Post) error {
	return r.DB.Save(p).Error
}

func (r *SQLRepository) DeletePost(id uint) error {
	return r.DB.Delete(&models.Post{}, id).Error
}

func (r *SQLRepository) SearchPosts(q string) ([]models.Post, error) {
	var posts []models.Post
	err := r.DB.Where("content LIKE ? AND is_hidden = ?", "%"+q+"%", false).
		Preload("User").Limit(20).Find(&posts).Error
	return posts, err
}

func (r *SQLRepository) CreateComment(c *models.Comment) error {
	return r.DB.Create(c).Error
}

func (r *SQLRepository) UpsertReaction(postID, userID uint, emoji string) error {
	var existing models.Reaction
	err := r.DB.Where("post_id = ? AND user_id = ?", postID, userID).First(&existing).Error
	if err == nil {
		if existing.Emoji == emoji {
			return r.DB.Delete(&existing).Error
		}
		existing.Emoji = emoji
		return r.DB.Save(&existing).Error
	}
	return r.DB.Create(&models.Reaction{PostID: postID, UserID: userID, Emoji: emoji}).Error
}

func (r *SQLRepository) FindFriendship(a, b uint) (*models.Friendship, error) {
	var f models.Friendship
	err := r.DB.Where(
		"(requester_id = ? AND addressee_id = ?) OR (requester_id = ? AND addressee_id = ?)",
		a, b, b, a,
	).First(&f).Error
	return &f, err
}

func (r *SQLRepository) CreateFriendship(f *models.Friendship) error {
	return r.DB.Create(f).Error
}

func (r *SQLRepository) UpdateFriendship(f *models.Friendship) error {
	return r.DB.Save(f).Error
}

func (r *SQLRepository) DeleteFriendship(id uint) error {
	return r.DB.Delete(&models.Friendship{}, id).Error
}

func (r *SQLRepository) PendingRequests(userID uint) ([]models.Friendship, error) {
	var list []models.Friendship
	err := r.DB.Where("addressee_id = ? AND status = ?", userID, models.FriendPending).
		Preload("Requester").Preload("Addressee").Find(&list).Error
	return list, err
}

func (r *SQLRepository) AcceptedFriends(userID uint) ([]models.User, error) {
	var friendships []models.Friendship
	err := r.DB.Where(
		"status = ? AND (requester_id = ? OR addressee_id = ?)",
		models.FriendAccepted, userID, userID,
	).Find(&friendships).Error
	if err != nil {
		return nil, err
	}
	var friends []models.User
	for _, f := range friendships {
		fid := f.AddresseeID
		if fid == userID {
			fid = f.RequesterID
		}
		u, err := r.UserByID(fid)
		if err == nil {
			friends = append(friends, *u)
		}
	}
	return friends, nil
}

func (r *SQLRepository) ListClubs() ([]models.Club, error) {
	var clubs []models.Club
	err := r.DB.Preload("Members.User").Find(&clubs).Error
	return clubs, err
}

func (r *SQLRepository) ClubByID(id uint) (*models.Club, error) {
	var c models.Club
	err := r.DB.Preload("Members.User").First(&c, id).Error
	return &c, err
}

func (r *SQLRepository) SearchClubs(q string) ([]models.Club, error) {
	var clubs []models.Club
	err := r.DB.Where("name LIKE ? OR description LIKE ?", "%"+q+"%", "%"+q+"%").
		Limit(20).Find(&clubs).Error
	return clubs, err
}

func (r *SQLRepository) JoinClub(clubID, userID uint) error {
	var count int64
	r.DB.Model(&models.ClubMember{}).Where("club_id = ? AND user_id = ?", clubID, userID).Count(&count)
	if count > 0 {
		return nil
	}
	return r.DB.Create(&models.ClubMember{ClubID: clubID, UserID: userID}).Error
}

func (r *SQLRepository) LeaveClub(clubID, userID uint) error {
	return r.DB.Where("club_id = ? AND user_id = ?", clubID, userID).Delete(&models.ClubMember{}).Error
}

func (r *SQLRepository) CreateClub(c *models.Club) error {
	return r.DB.Create(c).Error
}

func (r *SQLRepository) UpdateClub(c *models.Club) error {
	return r.DB.Save(c).Error
}

func (r *SQLRepository) DeleteClub(id uint) error {
	r.DB.Where("club_id = ?", id).Delete(&models.ClubMember{})
	return r.DB.Delete(&models.Club{}, id).Error
}

func (r *SQLRepository) ListNews() ([]models.News, error) {
	var items []models.News
	err := r.DB.Order("created_at desc").Find(&items).Error
	return items, err
}

func (r *SQLRepository) NewsByID(id uint) (*models.News, error) {
	var n models.News
	err := r.DB.First(&n, id).Error
	return &n, err
}

func (r *SQLRepository) SearchNews(q string) ([]models.News, error) {
	var items []models.News
	err := r.DB.Where("title LIKE ? OR content LIKE ?", "%"+q+"%", "%"+q+"%").
		Limit(20).Find(&items).Error
	return items, err
}

func (r *SQLRepository) CreateNews(n *models.News) error {
	return r.DB.Create(n).Error
}

func (r *SQLRepository) UpdateNews(n *models.News) error {
	return r.DB.Save(n).Error
}

func (r *SQLRepository) DeleteNews(id uint) error {
	return r.DB.Delete(&models.News{}, id).Error
}

func (r *SQLRepository) ListNavigation() ([]models.NavigationItem, error) {
	var items []models.NavigationItem
	err := r.DB.Order("category, sort_order").Find(&items).Error
	return items, err
}

func (r *SQLRepository) AllUsers() ([]models.User, error) {
	var users []models.User
	return users, r.DB.Find(&users).Error
}

func (r *SQLRepository) DeleteUser(id uint) error {
	return r.DB.Delete(&models.User{}, id).Error
}

func (r *SQLRepository) SetUserRole(id uint, role models.Role) error {
	return r.DB.Model(&models.User{}).Where("id = ?", id).Update("role", role).Error
}
