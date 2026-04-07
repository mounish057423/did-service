package handlers

import (
	"context"
	"net/http"

	"did-service/internal/models"

	"github.com/gin-gonic/gin"
)

type didService interface {
	CreateDID(ctx context.Context, req models.CreateDIDRequest) (*models.CreateDIDResponse, error)
	ResolveDID(ctx context.Context, didID string) (*models.DIDDocument, error)
	VerifyDID(ctx context.Context, req models.VerifyRequest) (bool, error)
	RevokeDID(ctx context.Context, didID string) error
	DIDStatus(ctx context.Context, didID string) (*models.StatusResponse, error)
}

type DIDHandler struct {
	service didService
}

func NewDIDHandler(service didService) *DIDHandler {
	return &DIDHandler{service: service}
}

func (h *DIDHandler) CreateDID(c *gin.Context) {
	var req models.CreateDIDRequest
	if err := c.ShouldBindJSON(&req); err != nil && c.Request.ContentLength > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	resp, err := h.service.CreateDID(c, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *DIDHandler) ResolveDID(c *gin.Context) {
	didID := c.Param("did_id")
	doc, err := h.service.ResolveDID(c, didID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, doc)
}

func (h *DIDHandler) VerifyDID(c *gin.Context) {
	var req models.VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	valid, err := h.service.VerifyDID(c, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.VerifyResponse{Valid: valid})
}

func (h *DIDHandler) RevokeDID(c *gin.Context) {
	didID := c.Param("did_id")
	if err := h.service.RevokeDID(c, didID); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "did revoked"})
}

func (h *DIDHandler) Status(c *gin.Context) {
	didID := c.Param("did_id")
	status, err := h.service.DIDStatus(c, didID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, status)
}
