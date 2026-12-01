package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"volebna-kalkulacka/internal/election"
)

func (s server) handleResults(c *gin.Context) {
	submissions, err := s.store.ReadSubmissions(c.Request.Context(), s.questionnaire.Version)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "storage_unavailable"})
		return
	}
	results, err := election.BuildResults(s.election, s.questionnaire, submissions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid_stored_data"})
		return
	}
	names := map[string]string{}
	for _, list := range s.election.Lists {
		names[list.ID] = list.Name
	}
	c.JSON(http.StatusOK, gin.H{
		"results": results, "manifestos": s.questionnaire.Manifestos, "names": names,
		"voteSource": s.election.VoteSource, "seatSource": s.election.SeatSource, "lawSource": s.election.LawSource,
	})
}
