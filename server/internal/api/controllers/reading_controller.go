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

type ReadingController struct {
	service *services.ReadingService
}

func NewReadingController(service *services.ReadingService) *ReadingController {
	return &ReadingController{service: service}
}

// GetReadings returns a page of readings visible to monastery staff.
//
//	@Summary		Get a page of readings
//	@Description	Managers see all readings in their JWT monastery; monks see only pending, unassigned readings there.
//	@Security		BearerAuth
//	@Tags			readings
//	@Produce		json,application/problem+json
//	@Param			limit	query		int		false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query		string	false	"Next cursor from the previous page"
//	@Param			status	query		string	false	"Filter by status" Enums(pending,scheduled,cancelled,refunded)
//	@Param			monk_id	query		int		false	"Filter by assigned monk ID"
//	@Success		200		{object}	appmodels.Paginated[models.Reading]
//	@Failure		400		{object}	apimodels.ProblemDetails
//	@Failure		401		{object}	apimodels.ProblemDetails
//	@Failure		403		{object}	apimodels.ProblemDetails
//	@Failure		500		{object}	apimodels.ProblemDetails
//	@Router			/readings [get]
func (h *ReadingController) GetReadings(c *gin.Context) error {
	var query dtos.ReadingFilterQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		return apperr.NewBadRequest("invalid.query", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	options, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}

	result, err := h.service.GetReadings(c.Request.Context(), *actor, appmodels.ReadingFilter{
		Status: query.Status,
		MonkId: query.MonkId,
	}, options)
	if err != nil {
		return err
	}

	c.JSON(http.StatusOK, result)
	return nil
}

// GetReading returns a reading visible to monastery staff.
//
//	@Summary		Get a reading
//	@Description	Managers see any reading in their JWT monastery; monks see only pending, unassigned readings there. Inaccessible readings return 404.
//	@Security		BearerAuth
//	@Tags			readings
//	@Produce		json,application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Success		200	{object}	models.Reading
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/readings/{readingId} [get]
func (h *ReadingController) GetReading(c *gin.Context) error {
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

// ClaimReading assigns a pending reading to the authenticated monk.
//
//	@Summary		Claim a reading
//	@Description	Requires the Monk role and a pending, unassigned reading in the JWT monastery. No request body is needed.
//	@Security		BearerAuth
//	@Tags			readings
//	@Produce		application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Success		204	"Reading claimed"
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		409	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/readings/{readingId}/claim [post]
func (h *ReadingController) ClaimReading(c *gin.Context) error {
	var uri dtos.ReadingURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	if err := h.service.ClaimReading(c.Request.Context(), *actor, uri.ReadingId); err != nil {
		return err
	}
	c.Status(http.StatusNoContent)
	return nil
}

// AssignReading assigns a pending reading to a monastery monk.
//
//	@Summary		Assign a reading
//	@Description	Requires the Manager role. The reading must be pending and unassigned, and the target monk must belong to the JWT monastery.
//	@Security		BearerAuth
//	@Tags			readings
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
//	@Router			/readings/{readingId}/assign [post]
func (h *ReadingController) AssignReading(c *gin.Context) error {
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

// AddReading creates a pending reading for the authenticated requester at the specified monastery.
//
//	@Summary		Create a reading
//	@Description	Creates a pending reading for the authenticated requester using a book from the monastery.
//	@Security		BearerAuth
//	@Tags			readings
//	@Accept			json
//	@Produce		json,application/problem+json
//	@Param			reading	body		dtos.CreateReadingRequest	true	"Reading to create"
//	@Param			id		path		int							true	"Monastery ID"
//	@Success		201		{object}	models.Reading
//	@Failure		400		{object}	apimodels.ProblemDetails
//	@Failure		401		{object}	apimodels.ProblemDetails
//	@Failure		404		{object}	apimodels.ProblemDetails
//	@Failure		500		{object}	apimodels.ProblemDetails
//	@Router			/monasteries/{id}/readings [post]
func (h *ReadingController) AddReading(c *gin.Context) error {
	var uri dtos.ReadingsURI
	if err := c.ShouldBindUri(&uri); err != nil {
		return apperr.NewBadRequest("invalid.uri", err)
	}
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	var req dtos.CreateReadingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return apperr.NewBadRequest("invalid.body", err)
	}

	result, err := h.service.CreateReading(
		c.Request.Context(),
		req.BookId,
		actor.Id,
		uri.MonasteryId,
	)
	if err != nil {
		return err
	}
	c.JSON(http.StatusCreated, result)
	return nil
}
