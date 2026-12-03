package controllers

import (
	"net/http"

	_ "example.com/open-monastery/internal/api/apimodels"
	"example.com/open-monastery/internal/api/dtos"
	"example.com/open-monastery/internal/api/middlewares"
	"example.com/open-monastery/internal/app/apperr"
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
