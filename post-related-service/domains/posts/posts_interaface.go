package posts

import (
	"context"

	"github.com/Tippenn/Social-Media-Project/domains/posts/entities"
)

type PostsUsecase interface {
	CreatePosts(ctx context.Context, user_id string, bucket_id string) error
	DeletePosts(ctx context.Context, post_id string, user_id string) error
	ViewPosts(ctx context.Context, user_id string, limit int, offset int) ([]*entities.Posts, error)
	ViewPost(ctx context.Context, post_id string) (*entities.Posts, error)
	PostLikes(ctx context.Context, post_id string, user_id string) error
	DeleteLikes(ctx context.Context, like_id string, user_id string) error
	ViewLikes(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Likes, error)
	PostComments(ctx context.Context, post_id string, user_id string, message string) error
	DeleteComments(ctx context.Context, comments_id string, user_id string) error
	ViewComments(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Comments, error)
}

type PostsRepository interface {
	CreatePost(ctx context.Context, post_id string, user_id string, bucket_id string) error
	CreateComment(ctx context.Context, comment_id string, post_id string, user_id string, message string) error
	CreateLike(ctx context.Context, like_id string, post_id string, user_id string) error
	DeletePost(ctx context.Context, post_id string) error
	DeleteComment(ctx context.Context, comment_id string) error
	DeleteLike(ctx context.Context, like_id string) error
	FindComment(ctx context.Context, comment_id string) (*entities.Comments, error)
	FindLike(ctx context.Context, like_id string) (*entities.Likes, error)
	FindPost(ctx context.Context, post_id string) (*entities.Posts, error)
	GetPostsByUserId(ctx context.Context, user_id string, limit int, offset int) ([]*entities.Posts, error)
	GetLikesByPostId(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Likes, error)
	GetCommentsByPostId(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Comments, error)
}
