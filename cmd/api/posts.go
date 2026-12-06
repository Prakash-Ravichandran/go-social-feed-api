package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Prakash-Ravichandran/go-social-feed-api/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type CreatePostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags"`
}

type UpdatePostPayload struct {
	Title   *string   `json:"title" validate:"omitempty,max=100"`
	Content *string   `json:"content" validate:"omitempty,max=1000"`
	Tags    *[]string `json:"tags" validate:"omitempty,max=5,dive,max=20"`
}

type postKey string

const postCtx postKey = "post"

// Posts GoDoC
// @Summary 	PostHealthCheck
// @Description PostHealthCheck Endpoint
// @Tags 		Posts
// @Produce		json
// @Success 	200 {object} string "ok"
// @router /posts [get]
func (app *application) postsHealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":  "Posts - All Good",
		"env":     app.config.env,
		"version": version,
	}

	if err := app.jsonResponse(w, http.StatusOK, data); err != nil {
		app.internalServerError(w, r, err)
	}
}

// Posts 			GoDOC
// @Summary 		CreatePost
// @Description 	CreatePost Endpoint
// @Tags 			Posts
// @Produce 		json
// @Param 			payload body CreatePostPayload true "Post to Create"
// @Success			200 {object} store.Post
// @security 		ApiKeyAuth
// @Router 			/posts [post]
func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var postPayload CreatePostPayload

	// capture user payload info into postpayload
	if err := ReadJSON(w, http.StatusOK, r, &postPayload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// validate the field - required and max characters for title & content
	if err := Validate.Struct(postPayload); err != nil {
		ValidationErrors := err.(validator.ValidationErrors)
		http.Error(w, fmt.Sprintf("validation error: %s", ValidationErrors), http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	posts := &store.Post{
		Title:   postPayload.Title,
		Content: postPayload.Content,
		Tags:    postPayload.Tags,
		// TODO: change after auth,
		UserID: 103, // for swagger have existing UserID in DB
	}

	if err := app.store.Posts.Create(ctx, posts); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, posts); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// Posts 			GoDoC
// @Summary 		Fetch 	Posts by ID
// @Description 	Fetch 	Posts by ID Endpoint
// @Tags 			Posts
// @Accept 			json
// @Produce 		json
// @Param 			postId 	path 	int 	true 	"Post ID"
// @Success			200 	{object} string "ok"
// @router 			/posts/{postId} [get]
func (app *application) getPostsById(w http.ResponseWriter, r *http.Request) {
	post := getPostFromCtx(r)

	comments, err := app.store.Comments.GetPostById(r.Context(), post.ID)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	post.Comments = comments

	app.jsonResponse(w, http.StatusOK, post)
}

// Posts GoDOC
// @Summary 		Update Posts
// @Description 	Update Posts Endpoint
// @Tags 			Posts
// @Accept			json
// @Produce			json
// @Param			postId path int true "Post ID"
// @Param 			payload body UpdatePostPayload true "Posts to Update"
// @Success			200 {object}  store.Post
//
//	@Failure		400	{object} map[string]string "post payload missing"
//
// @Router 		/posts/{postId} [patch]
func (app *application) updatePostsById(w http.ResponseWriter, r *http.Request) {
	post := getPostFromCtx(r)

	var tempUpdatePost UpdatePostPayload

	// capture JSON from user and store to appropriate typed data structure
	if err := ReadJSON(w, http.StatusOK, r, &tempUpdatePost); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	// validate the field - required and max characters for title & content
	if err := Validate.Struct(tempUpdatePost); err != nil {
		ValidationErrors := err.(validator.ValidationErrors)
		http.Error(w, fmt.Sprintf("validation error: %s", ValidationErrors), http.StatusBadRequest)
		return
	}

	// if the user includes Content in the update json, then update it
	if tempUpdatePost.Content != nil {
		post.Content = *tempUpdatePost.Content
	}

	// if the user includes Title in the update json, then update it
	if tempUpdatePost.Title != nil {
		post.Title = *tempUpdatePost.Title
	}

	// if the user includes Tags in the update json, then update it
	if tempUpdatePost.Tags != nil {
		post.Tags = *tempUpdatePost.Tags
	}

	ctx := r.Context()

	post, err := app.store.Posts.UpdateById(ctx, post)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	app.jsonResponse(w, http.StatusOK, post)
}

// DeletePost godoc
//
//	@Summary		Delete Post
//	@Description	Delete a post by ID
//	@Tags			Posts
//	@Accept			json
//	@Produce		json
//	@Param			postId	path		int					true	"Post ID"
//	@Success		204		{string}	string				"Post deleted"
//	@Failure		400		{object}	map[string]string	"Invalid post ID"
//	@Failure		404		{object}	map[string]string	"Post not found"
//	@Failure		500		{object}	map[string]string	"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/posts/{postId} [delete]
func (app *application) deletePostsById(w http.ResponseWriter, r *http.Request) {
	postId := chi.URLParam(r, "id")

	postInt64, err := strconv.ParseInt(postId, 10, 64)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	ctx := r.Context()
	if err := app.store.Posts.DeleteById(ctx, postInt64); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.notFoundResponse(w, r, err)
		default:
			app.internalServerError(w, r, err)
		}
		return
	}

	// https://stackoverflow.com/questions/2342579/http-status-code-for-update-and-delete
	// a 204 response - 204 (No Content) if the action has been enacted but the response does not include an entity.
	w.WriteHeader(http.StatusNoContent)
}

func (app *application) postsContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// an implementation of getPostById
		postId := chi.URLParam(r, "id")
		postInt64, err := strconv.ParseInt(postId, 10, 64)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}

		ctx := r.Context()
		// app.store.Posts.GetById -> PostStore implements the interface GetById
		post, err := app.store.Posts.GetById(ctx, postInt64)

		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				app.notFoundResponse(w, r, err)
				return
			default:
				app.internalServerError(w, r, err)
				return
			}
		}

		ctx = context.WithValue(ctx, postCtx, post)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPostFromCtx(r *http.Request) *store.Post {
	post, _ := r.Context().Value(postCtx).(*store.Post)
	return post
}
