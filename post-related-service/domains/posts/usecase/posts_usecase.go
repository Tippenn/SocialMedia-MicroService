package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Tippenn/Social-Media-Project/domains/posts"
	"github.com/Tippenn/Social-Media-Project/domains/posts/entities"
)

type postsUsecase struct {
	repo             posts.PostsRepository
	transactor       posts.Transactor
	messagePublisher posts.MessagePublisher
}

func NewPostsUsecase(repo posts.PostsRepository) posts.PostsUsecase {
	return postsUsecase{repo: repo}
}

// CreatePosts implements [posts.PostsUsecase].
func (p postsUsecase) CreatePosts(ctx context.Context, user_id string, bucket_id string) error {
	// create post
	uid := uuid.New().String()
	err := p.repo.CreatePost(
		ctx,
		uid,
		user_id,
		bucket_id,
	)
	if err != nil {
		return err
	}
	//notify rabbitmq? (next time ajalah)

	return nil
}

// PostComments implements [posts.PostsUsecase].
func (p postsUsecase) PostComments(ctx context.Context, post_id string, user_id string, message string) error {
	// create comment
	uid := uuid.New().String()
	err := p.repo.CreateComment(
		ctx,
		uid,
		post_id,
		user_id,
		message,
	)
	if err != nil {
		return err
	}
	return nil
}

// PostLikes implements [posts.PostsUsecase].
func (p postsUsecase) PostLikes(ctx context.Context, post_id string, user_id string) error {
	// create like
	uid := uuid.New().String()
	err := p.repo.CreateLike(
		ctx,
		uid,
		post_id,
		user_id,
	)
	if err != nil {
		return err
	}
	return nil
}

// DeletePosts implements [posts.PostsUsecase].
func (p postsUsecase) DeletePosts(ctx context.Context, posts_id string, user_id string) error {
	//check for post's owner
	posts, err := p.repo.FindPost(ctx, posts_id)
	if err != nil {
		return err
	}
	if posts.User_id != user_id {
		return errors.New("You are not the owner!")
	}

	//delete
	err = p.repo.DeletePost(ctx, posts_id)
	if err != nil {
		return err
	}

	return nil
}

// DeleteComments implements [posts.PostsUsecase].
func (p postsUsecase) DeleteComments(ctx context.Context, comments_id string, user_id string) error {
	//check for Comment's owner
	comments, err := p.repo.FindComment(ctx, comments_id)
	if err != nil {
		return err
	}
	if comments.User_id != user_id {
		return errors.New("You are not the owner!")
	}

	//delete
	err = p.repo.DeleteComment(ctx, comments_id)
	if err != nil {
		return err
	}

	return nil
}

// DeleteLikes implements [posts.PostsUsecase].
func (p postsUsecase) DeleteLikes(ctx context.Context, like_id string, user_id string) error {
	//check for like's owner
	likes, err := p.repo.FindLike(ctx, like_id)
	if err != nil {
		return err
	}
	if likes.User_id != user_id {
		return errors.New("You are not the owner!")
	}

	//delete
	err = p.repo.DeleteLike(ctx, like_id)
	if err != nil {
		return err
	}

	return nil
}

// ViewComments implements [posts.PostsUsecase].
func (p postsUsecase) ViewComments(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Comments, error) {
	//filter limit and offset
	if limit < 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 || offset > 50 {
		offset = 0
	}

	//fetching from repo
	var comments []*entities.Comments
	comments, err := p.repo.GetCommentsByPostId(ctx, post_id, limit, offset)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// ViewLikes implements [posts.PostsUsecase].
func (p postsUsecase) ViewLikes(ctx context.Context, post_id string, limit int, offset int) ([]*entities.Likes, error) {
	//filter limit and offset
	if limit < 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 || offset > 50 {
		offset = 0
	}

	//fetching from repo
	var likes []*entities.Likes
	likes, err := p.repo.GetLikesByPostId(ctx, post_id, limit, offset)
	if err != nil {
		return nil, err
	}
	return likes, nil
}

// ViewPosts implements [posts.PostsUsecase].
func (p postsUsecase) ViewPosts(ctx context.Context, user_id string, limit int, offset int) ([]*entities.Posts, error) {
	//filter limit and offset
	if limit < 0 || limit > 50 {
		limit = 20
	}
	if offset < 0 || offset > 50 {
		offset = 0
	}

	//fetching from repo
	var posts []*entities.Posts
	posts, err := p.repo.GetPostsByUserId(ctx, user_id, limit, offset)
	if err != nil {
		return nil, err
	}
	return posts, nil
}

// ViewPost implements [posts.PostsUsecase].
func (p postsUsecase) ViewPost(ctx context.Context, post_id string) (*entities.Posts, error) {
	//fetching from repo
	post, err := p.repo.FindPost(ctx, post_id)
	if err != nil {
		return nil, err
	}
	return post, nil
}
