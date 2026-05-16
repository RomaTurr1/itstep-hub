package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleStudent Role = "student"
	RoleAdmin   Role = "admin"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Email       string         `gorm:"uniqueIndex;not null" json:"email"`
	Password    string         `gorm:"not null" json:"-"`
	FirstName   string           `json:"firstName"`
	LastName    string           `json:"lastName"`
	GroupName   string           `json:"groupName"`
	Course      int              `json:"course"`
	Direction   string           `json:"direction"`
	AvatarURL   string           `json:"avatarUrl"`
	Bio         string           `json:"bio"`
	Interests   string           `json:"interests"`
	Role        Role             `gorm:"default:student" json:"role"`
	CreatedAt   time.Time        `json:"createdAt"`
	UpdatedAt   time.Time        `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt   `gorm:"index" json:"-"`
	Posts       []Post           `json:"posts,omitempty"`
	ClubMembers []ClubMember     `json:"clubMembers,omitempty"`
}

type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"index;not null" json:"userId"`
	User      User           `json:"author,omitempty"`
	Content   string         `gorm:"not null" json:"content"`
	ImageURL  string           `json:"imageUrl,omitempty"`
	IsHidden  bool             `gorm:"default:false" json:"isHidden"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
	Comments  []Comment        `json:"comments,omitempty"`
	Reactions []Reaction       `json:"reactions,omitempty"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index;not null" json:"postId"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	User      User      `json:"author,omitempty"`
	Content   string    `gorm:"not null" json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

type Reaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index;not null" json:"postId"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	Emoji     string    `gorm:"not null" json:"emoji"`
	CreatedAt time.Time `json:"createdAt"`
}

type FriendStatus string

const (
	FriendPending  FriendStatus = "pending"
	FriendAccepted FriendStatus = "accepted"
	FriendRejected FriendStatus = "rejected"
)

type Friendship struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	RequesterID uint         `gorm:"index;not null" json:"requesterId"`
	Requester   User         `json:"requester,omitempty"`
	AddresseeID uint         `gorm:"index;not null" json:"addresseeId"`
	Addressee   User         `json:"addressee,omitempty"`
	Status      FriendStatus `gorm:"default:pending" json:"status"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

type Club struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `json:"description"`
	Schedule    string         `json:"schedule"`
	Contact     string         `json:"contact"`
	ImageURL    string           `json:"imageUrl"`
	CreatedAt   time.Time        `json:"createdAt"`
	Members     []ClubMember     `json:"members,omitempty"`
}

type ClubMember struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ClubID    uint      `gorm:"index;not null" json:"clubId"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	User      User      `json:"user,omitempty"`
	JoinedAt  time.Time `json:"joinedAt"`
}

type NewsCategory string

const (
	NewsCategoryNews      NewsCategory = "news"
	NewsCategoryAnnounce  NewsCategory = "announcement"
	NewsCategoryEvent     NewsCategory = "event"
	NewsCategoryDeadline  NewsCategory = "deadline"
)

type News struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"not null" json:"title"`
	Content   string         `gorm:"not null" json:"content"`
	Category  NewsCategory   `gorm:"default:news" json:"category"`
	AuthorID  uint           `json:"authorId"`
	EventDate *time.Time     `json:"eventDate,omitempty"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`
}

type NavCategory string

const (
	NavClubs      NavCategory = "clubs"
	NavContacts   NavCategory = "contacts"
	NavSchedule   NavCategory = "schedule"
	NavStaff      NavCategory = "staff"
	NavActivities NavCategory = "activities"
)

type NavigationItem struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	Category    NavCategory `gorm:"not null" json:"category"`
	Title       string      `gorm:"not null" json:"title"`
	Description string      `json:"description"`
	Link        string      `json:"link"`
	Contact     string      `json:"contact"`
	SortOrder   int         `json:"sortOrder"`
}
