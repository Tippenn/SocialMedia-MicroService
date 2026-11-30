package http

import (
	"net/http"
	"strconv"

	"github.com/Tippenn/Social-Media-Project/domains/posts"
	"github.com/Tippenn/Social-Media-Project/domains/posts/models/request"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type PostHttp struct {
	uc posts.PostsUsecase
}

func NewPostHttp(uc posts.PostsUsecase) *PostHttp {
	return &PostHttp{uc: uc}
}

func (handler *PostHttp) CreatePost(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.CreatePostRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.CreatePosts(ctx, userID, requestBody.Bucket_id)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Post Created!",
	})
}

func (handler *PostHttp) GetPostsByUserId(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.Query("account_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "20"))
	if err != nil || offset < 1 {
		offset = 20
	}
	posts, err := handler.uc.ViewPosts(ctx, userID, limit, offset)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"posts": posts,
		"pagination": gin.H{
			"offset": offset,
		}})
}
func (handler *PostHttp) GetPostsByPostId(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.Param("post_id")

	post, err := handler.uc.ViewPost(ctx, userID)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"post": post,
	})
}
func (handler *PostHttp) DeletePost(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.DeletePostRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.CreatePosts(ctx, userID, requestBody.Bucket_id)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Post Deleted!",
	})
}

func (handler *PostHttp) PostComment(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.CreateCommentRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.PostComments(ctx, requestBody.Post_id, userID, requestBody.Message)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Comments Posted!",
	})
}

func (handler *PostHttp) GetCommentsByPostId(c *gin.Context) {
	ctx := c.Request.Context()

	postID := c.Param("post_id")
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "20"))
	if err != nil || offset < 1 {
		offset = 20
	}
	comments, err := handler.uc.ViewComments(ctx, postID, limit, offset)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"comments": comments,
		"pagination": gin.H{
			"offset": offset,
		}})
}

func (handler *PostHttp) DeleteComment(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.DeleteCommentRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.DeleteComments(ctx, requestBody.Comment_id, userID)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Comments Deleted!",
	})
}

func (handler *PostHttp) PostLike(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.CreateLikeRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.PostLikes(ctx, requestBody.Post_id, userID)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Post Liked!",
	})
}
func (handler *PostHttp) GetLikesByPostId(c *gin.Context) {
	ctx := c.Request.Context()

	postID := c.Param("post_id")
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "20"))
	if err != nil || offset < 1 {
		offset = 20
	}
	likes, err := handler.uc.ViewLikes(ctx, postID, limit, offset)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"likes": likes,
		"pagination": gin.H{
			"offset": offset,
		}})
}
func (handler *PostHttp) DeleteLike(c *gin.Context) {
	ctx := c.Request.Context()
	requestBody := &request.DeleteLikeRequest{}
	userID := c.GetHeader("X-User-ID")
	err := c.ShouldBindJSON(&requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": "Invalid request",
		})
		return
	}

	validate := validator.New()
	err = validate.StructCtx(ctx, requestBody)

	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = handler.uc.DeleteLikes(ctx, requestBody.Post_id, userID)

	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "Post Disliked!",
	})
}
