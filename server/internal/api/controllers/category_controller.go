package controllers

import (
	"net/http"
	"strings"

	_ "example.com/open-monastery/internal/api/apimodels"
	"example.com/open-monastery/internal/api/dtos"
	"example.com/open-monastery/internal/api/helpers"
	"example.com/open-monastery/internal/api/middlewares"
	"example.com/open-monastery/internal/app/apperr"
	_ "example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/app/services"
	_ "example.com/open-monastery/internal/domain/models"
	"github.com/gin-gonic/gin"
)

type CategoryController struct {
	categoryService *services.CategoryService
}

func NewCategoryController(service *services.CategoryService) *CategoryController {
	return &CategoryController{categoryService: service}
}

// DeleteCategory deletes a category and its book assignments, retaining the books.
//
//	@Summary		Delete a category
//	@Description	Requires the Manager role for this monastery. Removes category assignments without deleting books.
//	@Tags			categories
//	@Security		BearerAuth
//	@Produce		application/problem+json
//	@Param			id			path	int	true	"Monastery ID"
//	@Param			categoryId	path	int	true	"Category ID"
//	@Success		204	"Category deleted"
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		422	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/monasteries/{id}/categories/{categoryId} [delete]
func (h *CategoryController) DeleteCategory(c *gin.Context) error {
	var uri dtos.CategoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	if err := h.categoryService.DeleteCategory(
		c.Request.Context(), uri.MonasteryId, uri.CategoryId, *actor,
	); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

// GetCategories lists the categories in the specified monastery.
//
//	@Summary	Get categories
//	@Tags		categories
//	@Produce	json,application/problem+json
//	@Param		id	path		int	true	"Monastery ID"
//	@Success	200	{array}		models.Category
//	@Failure	400	{object}	apimodels.ProblemDetails
//	@Failure	500	{object}	apimodels.ProblemDetails
//	@Router		/monasteries/{id}/categories [get]
func (h *CategoryController) GetCategories(c *gin.Context) error {
	var uri dtos.CategoriesURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	result, err := h.categoryService.GetCategories(c.Request.Context(), uri.MonasteryId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, result)
	return nil
}

// AddCategory creates a category in the specified monastery.
//
//	@Summary		Create a category
//	@Description	Requires the Manager role for this monastery.
//	@Tags			categories
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json,application/problem+json
//	@Param			category	body		dtos.CreateCategoryRequest	true	"Category to create"
//	@Param			id			path		int							true	"Monastery ID"
//	@Success		201			{object}	models.Category
//	@Failure		400			{object}	apimodels.ProblemDetails
//	@Failure		401			{object}	apimodels.ProblemDetails
//	@Failure		403			{object}	apimodels.ProblemDetails
//	@Failure		404			{object}	apimodels.ProblemDetails
//	@Failure		500			{object}	apimodels.ProblemDetails
//	@Router			/monasteries/{id}/categories [post]
func (h *CategoryController) AddCategory(c *gin.Context) error {
	var uri dtos.CategoriesURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	if actor.MonasteryId == nil || *actor.MonasteryId != uri.MonasteryId {
		return apperr.NewForbidden("monastery.forbidden")
	}
	var req dtos.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return apperr.NewBadRequest("invalid.body", err)
	}
	name := strings.TrimSpace(req.Name)
	result, err := h.categoryService.CreateCategory(c.Request.Context(), name, *actor)
	if err != nil {
		return err
	}
	c.JSON(http.StatusCreated, result)
	return nil
}

// AddBook adds an existing book to a category.
//
//	@Summary		Add a book to a category
//	@Description	Requires the Manager role for this monastery.
//	@Tags			categories
//	@Security		BearerAuth
//	@Accept			json
//	@Param			categoryId	path	int								true	"Category ID"
//	@Param			book		body	dtos.AddBookToCategoryRequest	true	"Book to add"
//	@Produce		application/problem+json
//	@Param			id	path	int	true	"Monastery ID"
//	@Success		204	"Book added"
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/monasteries/{id}/categories/{categoryId}/books [post]
func (h *CategoryController) AddBook(c *gin.Context) error {
	var uri dtos.CategoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	if actor.MonasteryId == nil || *actor.MonasteryId != uri.MonasteryId {
		return apperr.NewForbidden("monastery.forbidden")
	}
	var req dtos.AddBookToCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return apperr.NewBadRequest("invalid.body", err)
	}
	if err := h.categoryService.AddBook(
		c.Request.Context(),
		uri.CategoryId,
		req.BookId,
		*actor,
	); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

// RemoveBook removes a book's membership in a category.
//
//	@Summary Remove a book from a category
//	@Description Requires the Manager role for this monastery. The book itself is retained.
//	@Tags categories
//	@Security BearerAuth
//	@Produce application/problem+json
//	@Param id path int true "Monastery ID"
//	@Param categoryId path int true "Category ID"
//	@Param bookId path int true "Book ID"
//	@Success 204 "Book removed from category"
//	@Failure 400 {object} apimodels.ProblemDetails
//	@Failure 401 {object} apimodels.ProblemDetails
//	@Failure 403 {object} apimodels.ProblemDetails
//	@Failure 500 {object} apimodels.ProblemDetails
//	@Router /monasteries/{id}/categories/{categoryId}/books/{bookId} [delete]
func (h *CategoryController) RemoveBook(c *gin.Context) error {
	var uri struct {
		dtos.CategoryURI
		BookId int64 `uri:"bookId" binding:"required,min=1"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	if actor.MonasteryId == nil || *actor.MonasteryId != uri.MonasteryId {
		return apperr.NewForbidden("monastery.forbidden")
	}
	if err := h.categoryService.RemoveBook(c.Request.Context(), uri.CategoryId, uri.BookId, *actor); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

// GetBooksByCategoryId returns a page of books in the specified category.
//
//	@Summary	Get books belonging to a category
//	@Tags		categories
//	@Produce	json,application/problem+json
//	@Param		categoryId	path		int		true	"Category ID"
//	@Param		limit		query		int		false	"Page size (default 20, capped at 100)"
//	@Param		cursor		query		string	false	"Last book ID from the previous page"
//	@Param		q			query		string	false	"Search name or description"
//	@Param		id			path		int		true	"Monastery ID"
//	@Success	200			{object}	appmodels.Paginated[dtos.BookResponse]
//	@Failure	400			{object}	apimodels.ProblemDetails
//	@Failure	500			{object}	apimodels.ProblemDetails
//	@Router		/monasteries/{id}/categories/{categoryId}/books [get]
func (h *CategoryController) GetBooksByCategoryId(c *gin.Context) error {
	var uri dtos.CategoryURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	options, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}
	result, err := h.categoryService.GetBooksByCategoryId(c.Request.Context(), uri.MonasteryId, uri.CategoryId, options)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, dtos.NewBookPageResponse(result))
	return nil
}
