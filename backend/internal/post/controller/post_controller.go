package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/post/dto"
	"backend/internal/post/models"
	"backend/internal/post/service"
	"backend/internal/user/appctx"
)

type PostController struct {
	posts *service.PostService
}

func NewPostController(posts *service.PostService) *PostController {
	return &PostController{posts: posts}
}

// CreatePost: POST /posts. Multipart: the video in the "video" field, plus
// "caption" and repeated "crafts" form values.
func (ctrl *PostController) CreatePost(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, config.MaxVideoBytes+config.MultipartFormMemory)
	fileHeader, err := c.FormFile(config.VideoFormField)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writePostError(c, apperrors.ErrVideoTooLarge, "failed to read video")
		return
	case err != nil:
		c.JSON(http.StatusBadRequest, gin.H{"error": `send the video as multipart form field "` + config.VideoFormField + `"`})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not read the video"})
		return
	}
	defer file.Close()

	input := models.CreatePostInput{
		MediaType: config.MediaTypeVideo,
		Caption:   c.PostForm("caption"),
		Crafts:    c.PostFormArray("crafts"),
	}
	view, err := ctrl.posts.CreatePost(c.Request.Context(), sess.UserID, input, file)
	if err != nil {
		writePostError(c, err, "failed to create post")
		return
	}
	c.JSON(http.StatusCreated, dto.ToPostResponse(view))
}

// GetPost: GET /posts/:id.
func (ctrl *PostController) GetPost(c *gin.Context) {
	view, err := ctrl.posts.GetPost(c.Request.Context(), c.Param("id"))
	if err != nil {
		writePostError(c, err, "failed to load post")
		return
	}
	c.JSON(http.StatusOK, dto.ToPostResponse(view))
}

// DeletePost: DELETE /posts/:id. Only the author may delete.
func (ctrl *PostController) DeletePost(c *gin.Context) {
	sess, err := appctx.GetSession(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := ctrl.posts.DeletePost(c.Request.Context(), sess.UserID, c.Param("id")); err != nil {
		writePostError(c, err, "failed to delete post")
		return
	}
	c.Status(http.StatusNoContent)
}
