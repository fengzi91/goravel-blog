package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type Post struct {
	orm.Model
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Excerpt     string     `json:"excerpt"`
	Slug        string     `json:"slug"`
	Status      string     `json:"status"` // draft, published
	PublishedAt *time.Time `json:"published_at"`
	UserID      uint       `json:"user_id"`
	User        User       `json:"user"`
	Tags        []Tag      `json:"tags" gorm:"many2many:post_tags;"`
}

// TableName 指定表名
func (Post) TableName() string {
	return "posts"
}
