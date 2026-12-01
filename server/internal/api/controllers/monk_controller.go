package controllers

import (
	"net/http"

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

type MonkController struct {
	service *services.MonkService
}

func NewMonkController(service *services.MonkService) *MonkController {
	return &MonkController{service: service}
}

// GetReadings returns a page of readings visible to the authenticated monk.
//
//	@Summary		Get a page of readings
//	@Description	Requires the Monk role. Returns pending, unassigned readings and readings assigned to the authenticated monk within their JWT monastery.
//	@Security		BearerAuth
//	@Tags			monk
//	@Produce		json,application/problem+json
//	@Param			limit	query		int		false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query		string	false	"Next cursor from the previous page"
//	@Success		200		{object}	appmodels.Paginated[models.Reading]
//	@Failure		400		{object}	apimodels.ProblemDetails
//	@Failure		401		{object}	apimodels.ProblemDetails
//	@Failure		403		{object}	apimodels.ProblemDetails
//	@Failure		500		{object}	apimodels.ProblemDetails
//	@Router			/monk/readings [get]
func (h *MonkController) GetReadings(c *gin.Context) error {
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

// GetReading returns a reading visible to the authenticated monk.
//
//	@Summary		Get a reading
//	@Description	Requires the Monk role. Returns a pending, unassigned reading or one assigned to the authenticated monk within their JWT monastery. Inaccessible readings return 404.
//	@Security		BearerAuth
//	@Tags			monk
//	@Produce		json,application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Success		200	{object}	models.Reading
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/monk/readings/{readingId} [get]
func (h *MonkController) GetReading(c *gin.Context) error {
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
//	@Tags			monk
//	@Produce		application/problem+json
//	@Param			readingId	path	int	true	"Reading ID"
//	@Success		204	"Reading claimed"
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		404	{object}	apimodels.ProblemDetails
//	@Failure		409	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/monk/readings/{readingId}/claim [post]
func (h *MonkController) ClaimReading(c *gin.Context) error {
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
