package entities

import "time"

type Likes struct {
	Id         string    `json:"like_id" gorm:"primaryKey"`
	User_id    string    `json:"user_id" gorm:"uniqueIndex:idx_likes_user_post,priority:2"`
	Post_id    string    `json:"post_id" gorm:"uniqueIndex:idx_likes_user_post,priority:1"`
	Post       Posts     `json:"-" gorm:"foreignKey:Post_id;constraint:OnDelete:CASCADE"`
	Created_at time.Time `json:"created_at" gorm:"autoCreateTime:true"`
}
