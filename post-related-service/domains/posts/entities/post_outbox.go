package entities

import (
	"time"

	"gorm.io/datatypes"
)

type OutboxStatus string

const (
	OutboxPending   OutboxStatus = "pending"
	OutboxPublished OutboxStatus = "published"
	OutboxFailed    OutboxStatus = "failed"
)

type PostsOutboxEvent struct {
	Id          string         `json:"event_id" gorm:"primaryKey"`
	Payload     datatypes.JSON `json:"payload" gorm:"type:jsonb;not null"`
	Status      OutboxStatus   `json:"status" gorm:"type:varchar(20);default:'pending';index"`
	CreatedAt   time.Time      `json:"created_at" gorm:"autoCreateTime:true"`
	PublishedAt *time.Time
}
