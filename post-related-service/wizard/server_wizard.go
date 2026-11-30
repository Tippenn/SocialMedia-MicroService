package wizard

import "github.com/gin-gonic/gin"

func Register_Server(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		//Posts
		api.POST("/posts", PostHttp.CreatePost)
		api.GET("/posts", PostHttp.GetPostsByUserId)
		api.GET("/posts/:post_id", PostHttp.GetPostsByPostId)
		api.DELETE("/posts/:post_id", PostHttp.DeletePost)
		//Likes
		api.POST("/posts/:post_id/likes", PostHttp.PostComment)
		api.GET("/posts/:post_id/likes", PostHttp.GetLikesByPostId)
		api.DELETE("/posts/:post_id/likes", PostHttp.DeleteComment)
		//Comments
		api.POST("/posts/:post_id/comments", PostHttp.PostLike)
		api.GET("/posts/:post_id/comments", PostHttp.GetCommentsByPostId)
		api.DELETE("/posts/:post_id/comments/:comments_id", PostHttp.DeleteLike)
	}
}
