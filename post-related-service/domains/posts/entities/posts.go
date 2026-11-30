package entities

import "time"

type Posts struct {
	Id         string    `json:"post_id" gorm:"primaryKey"`
	User_id    string    `json:"user_id" gorm:"index:idx_post_created,priority:1"`
	Bucket_id  string    `json:"bucket_id"`
	Created_at time.Time `json:"created_at" gorm:"autoCreateTime:true;index:idx_post_created,priority:2"`
}
