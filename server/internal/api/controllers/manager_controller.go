package controllers

import (
	"net/http"

	_ "example.com/open-monastery/internal/api/apimodels"
	"example.com/open-monastery/internal/api/dtos"
	"example.com/open-monastery/internal/api/helpers"
	"example.com/open-monastery/internal/api/middlewares"
	"example.com/open-monastery/internal/app/apperr"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/app/services"
	_ "example.com/open-monastery/internal/domain/models"
	"github.com/gin-gonic/gin"
)

type ManagerController struct {
	service *services.ManagerService
}

func NewManagerController(service *services.ManagerService) *ManagerController {
	return &ManagerController{service: service}
}

// GetBooks returns a page of books with categories belonging to the manager's monastery.
//
//	@Summary		Get a page of books with categories
//	@Description	Requires the Manager role. Returns books with their categories belonging to the JWT monastery.
//	@Security		BearerAuth
//	@Tags			manager
//	@Produce		json,application/problem+json
//	@Param			limit	query		int		false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query		string	false	"Next cursor from the previous page"
//	@Param			q		query		string	false	"Search book name or description"
//	@Param			category_id	query	[]int	false	"Match any selected category (repeat parameter for multiple IDs)" collectionFormat(multi)
//	@Success		200		{object}	appmodels.Paginated[dtos.ManagerBookResponse]
//	@Failure		400		{object}	apimodels.ProblemDetails
//	@Failure		401		{object}	apimodels.ProblemDetails
//	@Failure		403		{object}	apimodels.ProblemDetails
//	@Failure		500		{object}	apimodels.ProblemDetails
//	@Router			/manager/books [get]
func (h *ManagerController) GetBooks(c *gin.Context) error {
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	opts, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}
	var query struct {
		CategoryIds []int64 `form:"category_id" binding:"max=100,dive,min=1"`
	}
	if err := c.ShouldBindQuery(&query); err != nil {
		return apperr.NewBadRequest("invalid.query", err)
	}
	page, err := h.service.GetBooks(c.Request.Context(), *actor, opts, query.CategoryIds)
	if err != nil {
		return err
	}
	books := make([]dtos.ManagerBookResponse, len(page.Data))
	for i, book := range page.Data {
		books[i] = dtos.NewManagerBookResponse(book)
	}
	c.JSON(http.StatusOK, appmodels.Paginated[dtos.ManagerBookResponse]{
		Data:       books,
		Pagination: page.Pagination,
	})
	return nil
}

// GetReadings returns a page of readings belonging to the manager's monastery.
//
//	@Summary		Get a page of readings
//	@Description	Requires the Manager role. Returns all readings belonging to the JWT monastery.
//	@Security		BearerAuth
//	@Tags			manager
//	@Produce		json,application/problem+json
//	@Param			limit	query		int		false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query		string	false	"Next cursor from the previous page"
//	@Success		200		{object}	appmodels.Paginated[models.Reading]
//	@Failure		400		{object}	apimodels.ProblemDetails
//	@Failure		401		{object}	apimodels.ProblemDetails
//	@Failure		403		{object}	apimodels.ProblemDetails
//	@Failure		500		{object}	apimodels.ProblemDetails
//	@Router			/manager/readings [get]
func (h *ManagerController) GetReadings(c *gin.Context) error {
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	options, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}

	result, err := h.service.GetReadings(c.Request.Context(), *actor, options)
	if err != nil {
		return err
	}

	c.JSON(http.StatusOK, result)
	return nil
}

// GetReading returns a reading belonging to the manager's monastery.
//
//	@Summary		Get a reading
//	@Description	Requires the Manager role. Returns a reading belonging to the JWT monastery. Inaccessible readings return 404.
//	@Security		BearerAuth
//	@Tags			manager
//	@Produce		json,application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Success		200	{object}	models.Reading
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/manager/readings/{readingId} [get]
func (h *ManagerController) GetReading(c *gin.Context) error {
	var uri dtos.ReadingURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	reading, err := h.service.GetReading(c.Request.Context(), *actor, uri.ReadingId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, reading)
	return nil
}

// AssignReading assigns a pending reading to a monastery monk.
//
//	@Summary		Assign a reading
//	@Description	Requires the Manager role. The reading must be pending and unassigned, and the target monk must belong to the JWT monastery.
//	@Security		BearerAuth
//	@Tags			manager
//	@Accept			json
//	@Produce		application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Param			assignment	body	dtos.AssignReadingRequest	true	"Monk to assign"
//	@Success		204	"Reading assigned"
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		409	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/manager/readings/{readingId}/assign [post]
func (h *ManagerController) AssignReading(c *gin.Context) error {
	var uri dtos.ReadingURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	var req dtos.AssignReadingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return apperr.NewBadRequest("invalid.body", err)
	}
	if err := h.service.AssignReading(c.Request.Context(), *actor, uri.ReadingId, req.MonkId); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

// GetMonks returns a page of monks belonging to the manager's monastery.
//
//	@Summary		Get a page of monastery monks
//	@Description	Requires the Manager role and returns monks belonging to the monastery identified by the JWT.
//	@Security		BearerAuth
//	@Tags			manager
//	@Produce		json,application/problem+json
//	@Param			limit	query	int	false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query	string	false	"Next cursor from the previous page"
//	@Param			q	query	string	false	"Search by monk name"
//	@Success		200	{object}	appmodels.Paginated[dtos.MonkResponse]
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/manager/monks [get]
func (h *ManagerController) GetMonks(c *gin.Context) error {
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	opts, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}
	page, err := h.service.GetMonks(c.Request.Context(), *actor, opts)
	if err != nil {
		return err
	}
	monks := make([]dtos.MonkResponse, len(page.Data))
	for i, monk := range page.Data {
		monks[i] = dtos.NewMonkResponse(monk)
	}
	c.JSON(http.StatusOK, appmodels.Paginated[dtos.MonkResponse]{
		Data:       monks,
		Pagination: page.Pagination,
	})
	return nil
}
