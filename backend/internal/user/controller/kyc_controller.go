package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/dto"
	"backend/internal/user/service"
)

type KYCController struct {
	kycReviewService *service.KYCReviewService
}

func NewKYCController(kycReviewService *service.KYCReviewService) *KYCController {
	return &KYCController{kycReviewService: kycReviewService}
}

// ReviewDocument lets an on-call user verify, reject or send back one
// verification document. Its case follows, and the KYC becomes VERIFIED once
// every case is. Route: PATCH /oncall/verification-documents/:id
func (controller *KYCController) ReviewDocument(c *gin.Context) {
	var req dto.ReviewDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	review, err := controller.kycReviewService.ReviewDocument(c.Request.Context(), c.Param("id"), req.ToDecision())
	if err != nil {
		writeKYCError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToDocumentReviewResponse(review))
}

func writeKYCError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidInput):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, apperrors.ErrVerificationDocumentNotFound),
		errors.Is(err, apperrors.ErrVerificationCaseNotFound),
		errors.Is(err, apperrors.ErrKYCNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to review document"})
	}
}
