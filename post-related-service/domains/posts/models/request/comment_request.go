package request

type CreateCommentRequest struct {
	Post_id string
	Message string
}

type DeleteCommentRequest struct {
	Comment_id string
}
