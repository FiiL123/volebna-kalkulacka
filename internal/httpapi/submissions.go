package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"volebna-kalkulacka/internal/election"
	"volebna-kalkulacka/internal/store"
)

type submissionRequest struct {
	Receipt string   `json:"receipt"`
	Version string   `json:"version"`
	Answers []string `json:"answers"`
	Consent bool     `json:"consent"`
}

func readJSON(c *gin.Context, body any) bool {
	mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mediaType != "application/json" {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "expected_json"})
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(body) != nil || decoder.Decode(new(any)) != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return false
	}
	return true
}

func readReceipt(c *gin.Context, token string) []byte {
	receipt, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(receipt) != 32 || base64.RawURLEncoding.EncodeToString(receipt) != token {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_receipt"})
		return nil
	}
	return receipt
}

func (s server) handleSubmission(c *gin.Context) {
	var request submissionRequest
	if !readJSON(c, &request) {
		return
	}
	receipt := readReceipt(c, request.Receipt)
	if receipt == nil {
		return
	}
	if !request.Consent || request.Version != s.questionnaire.Version ||
		election.ValidateAnswers(s.questionnaire, request.Answers) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_submission"})
		return
	}
	err := s.store.SaveSubmission(c.Request.Context(), receipt, request.Version, request.Answers)
	switch {
	case errors.Is(err, store.ErrWithdrawn):
		c.JSON(http.StatusConflict, gin.H{"error": "withdrawn"})
	case errors.Is(err, store.ErrDuplicate):
		c.JSON(http.StatusConflict, gin.H{"error": "duplicate"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage_unavailable"})
	default:
		c.Status(http.StatusNoContent)
	}
}

func (s server) handleWithdrawal(c *gin.Context) {
	var request struct {
		Receipt string `json:"receipt"`
	}
	if !readJSON(c, &request) {
		return
	}
	receipt := readReceipt(c, request.Receipt)
	if receipt == nil {
		return
	}
	if s.store.WithdrawSubmission(c.Request.Context(), receipt) != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage_unavailable"})
		return
	}
	c.Status(http.StatusNoContent)
}
