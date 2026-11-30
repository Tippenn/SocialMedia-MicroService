package entities

import "time"

type Comments struct {
	Id         string    `json:"comment_id" gorm:"primaryKey"`
	Post_id    string    `json:"post_id" gorm:"index:idx_comments_created,priority:1"`
	Post       Posts     `json:"-" gorm:"foreignKey:Post_id;constraint:OnDelete:CASCADE"`
	User_id    string    `json:"user_id"`
	Content    string    `json:"content"`
	Created_at time.Time `json:"created_at" gorm:"autoCreateTime:true;index:idx_comments_created,priority:2"`
}
