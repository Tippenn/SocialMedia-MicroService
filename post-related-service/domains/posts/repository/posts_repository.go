package repository

import (
	"context"
	"time"

	"github.com/Tippenn/Social-Media-Project/domains/posts"
	"github.com/Tippenn/Social-Media-Project/domains/posts/entities"
	"github.com/Tippenn/Social-Media-Project/infrastructure/database"
	"gorm.io/datatypes"
)

type postsRepository struct {
	db database.Database
}

func NewPostsRepository(db database.Database) posts.PostsRepository {
	return postsRepository{db: db}
}

// CreateComment implements [posts.PostsRepository].
func (repo postsRepository) CreateComment(ctx context.Context, comment_id string, post_id string, user_id string, content string) error {
	comment := &entities.Comments{
		Id:      comment_id,
		Post_id: post_id,
		User_id: user_id,
		Content: content,
	}

	result := repo.db.GetInstance(ctx).Create(comment)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// CreateLike implements [posts.PostsRepository].
func (repo postsRepository) CreateLike(ctx context.Context, like_id string, post_id string, user_id string) error {
	like := &entities.Likes{
		Id:      like_id,
		Post_id: post_id,
		User_id: user_id,
	}

	result := repo.db.GetInstance(ctx).Create(like)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// CreatePost implements [posts.PostsRepository].
func (repo postsRepository) CreatePost(ctx context.Context, post_id string, user_id string, bucket_id string) error {
	post := &entities.Posts{
		Id:        post_id,
		User_id:   user_id,
		Bucket_id: bucket_id,
	}

	result := repo.db.GetInstance(ctx).Create(post)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// CreateOutboxEvent implements [posts.PostsRepository].
func (repo postsRepository) CreateOutboxEvent(ctx context.Context, event_id string, payload datatypes.JSON) error {
	outboxEvent := &entities.PostsOutboxEvent{
		Id:      event_id,
		Payload: payload,
	}

	result := repo.db.GetInstance(ctx).Create(outboxEvent)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// DeleteComment implements [posts.PostsRepository].
func (repo postsRepository) DeleteComment(ctx context.Context, comment_id string) error {
	result := repo.db.GetInstance(ctx).Delete(&entities.Comments{}, "id = ?", comment_id)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// DeleteLike implements [posts.PostsRepository].
func (repo postsRepository) DeleteLike(ctx context.Context, like_id string) error {
	result := repo.db.GetInstance(ctx).Delete(&entities.Likes{}, "id = ?", like_id)
	if result.Error != nil {
		return result.Error
	}

	return nil

}

// DeletePost implements [posts.PostsRepository].
func (repo postsRepository) DeletePost(ctx context.Context, post_id string) error {
	result := repo.db.GetInstance(ctx).Delete(&entities.Posts{}, "id = ?", post_id)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// UpdateStatus implements [posts.PostsRepository].
func (repo postsRepository) UpdateStatus(ctx context.Context, eventID string, status entities.OutboxStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if status == entities.OutboxPublished {
		updates["published_at"] = time.Now()
	}

	return repo.db.GetInstance(ctx).
		Model(&entities.PostsOutboxEvent{}).
		Where("event_id = ?", eventID).
		Updates(updates).Error
}

// FindComment implements [posts.PostsRepository].
func (repo postsRepository) FindComment(ctx context.Context, comment_id string) (*entities.Comments, error) {
	var comments *entities.Comments
	result := repo.db.GetInstance(ctx).First(&comments, "id=?", comment_id)

	if result.Error != nil {
		return nil, result.Error
	}

	return comments, nil
}

// FindLike implements [posts.PostsRepository].
func (repo postsRepository) FindLike(ctx context.Context, like_id string) (*entities.Likes, error) {
	var likes *entities.Likes
	result := repo.db.GetInstance(ctx).First(&likes, "id=?", like_id)

	if result.Error != nil {
		return nil, result.Error
	}

	return likes, nil
}

// FindPosts implements [posts.PostsRepository].
func (repo postsRepository) FindPost(ctx context.Context, post_id string) (*entities.Posts, error) {
	var post *entities.Posts
	result := repo.db.GetInstance(ctx).First(&post, "id=?", post_id)

	if result.Error != nil {
		return nil, result.Error
	}

	return post, nil
}

// FindPending implements [posts.PostsRepository].
func (repo postsRepository) FindPendingEvent(ctx context.Context, limit int) ([]*entities.PostsOutboxEvent, error) {
	var events []*entities.PostsOutboxEvent

	err := repo.db.GetInstance(ctx).
		Where("status = ?", entities.OutboxPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

// GetCommentsByPostId implements [posts.PostsRepository].
func (repo postsRepository) GetCommentsByPostId(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Comments, error) {
	var comments []*entities.Comments
	err := repo.db.GetInstance(ctx).
		Where(`"post_id" = ?`, post_id).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&comments).Error
	if err != nil {
		return nil, err
	}

	return comments, nil
}

// GetLikesByPostId implements [posts.PostsRepository].
func (repo postsRepository) GetLikesByPostId(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Likes, error) {
	var likes []*entities.Likes
	err := repo.db.GetInstance(ctx).
		Where(`"post_id" = ?`, post_id).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&likes).Error
	if err != nil {
		return nil, err
	}

	return likes, nil
}

// GetPostsByUserId implements [posts.PostsRepository].
func (repo postsRepository) GetPostsByUserId(ctx context.Context, user_id string, limit int, offset int) ([]*entities.Posts, error) {
	var posts []*entities.Posts
	err := repo.db.GetInstance(ctx).
		Where(`"user_id" = ?`, user_id).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error
	if err != nil {
		return nil, err
	}

	return posts, nil
}
