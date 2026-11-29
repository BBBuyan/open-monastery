package controllers

import (
	"net/http"

	_ "example.com/open-monastery/internal/api/apimodels"
	"example.com/open-monastery/internal/api/dtos"
	"example.com/open-monastery/internal/api/helpers"
	"example.com/open-monastery/internal/api/middlewares"
	"example.com/open-monastery/internal/app/appmodels"
	"example.com/open-monastery/internal/app/services"
	_ "example.com/open-monastery/internal/domain/models"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{service: service}
}

// GetMyReadings returns a page of the authenticated customer's requested readings.
//
//	@Summary		Get my requested readings
//	@Description	Returns readings requested by the authenticated user across monasteries.
//	@Security		BearerAuth
//	@Tags			readings
//	@Produce		json,application/problem+json
//	@Param			limit	query	int	false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query	string	false	"Next cursor from the previous page"
//	@Success		200	{object}	appmodels.Paginated[models.Reading]
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/users/me/readings [get]
func (h *UserController) GetMyReadings(c *gin.Context) error {
	actor, err := middlewares.AuthenticatedActor(c)
	if err != nil {
		return err
	}
	options, err := helpers.ToListOpts(c)
	if err != nil {
		return err
	}
	result, err := h.service.GetMyReadings(c.Request.Context(), *actor, options)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, result)
	return nil
}

// GetMonks returns a page of monks belonging to the manager's monastery.
//
//	@Summary		Get a page of monastery monks
//	@Description	Requires the Manager role and returns monks belonging to the monastery identified by the JWT.
//	@Security		BearerAuth
//	@Tags			monks
//	@Produce		json,application/problem+json
//	@Param			limit	query	int	false	"Page size (default 20, capped at 100)"
//	@Param			cursor	query	string	false	"Next cursor from the previous page"
//	@Param			q	query	string	false	"Search by monk name"
//	@Success		200	{object}	appmodels.Paginated[dtos.MonkResponse]
//	@Failure		400	{object}	apimodels.ProblemDetails
//	@Failure		401	{object}	apimodels.ProblemDetails
//	@Failure		403	{object}	apimodels.ProblemDetails
//	@Failure		500	{object}	apimodels.ProblemDetails
//	@Router			/monks [get]
func (h *UserController) GetMonks(c *gin.Context) error {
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
