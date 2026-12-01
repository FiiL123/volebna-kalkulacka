package httpapi

import (
	"io"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"volebna-kalkulacka/internal/election"
	"volebna-kalkulacka/internal/store"
)

type server struct {
	election      election.Election
	questionnaire election.Questionnaire
	store         *store.Store
}

func NewRouter(e election.Election, q election.Questionnaire, db *store.Store, dist string) *gin.Engine {
	s := server{election: e, questionnaire: q, store: db}
	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) {
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	api := router.Group("/api", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})
	api.GET("/questions", s.handleQuestions)
	api.GET("/reveal", s.handleReveal)
	api.GET("/results", s.handleResults)
	api.POST("/submissions", s.handleSubmission)
	api.POST("/withdrawals", s.handleWithdrawal)
	router.Static("/assets", filepath.Join(dist, "assets"))
	for _, path := range []string{"/", "/vysledky"} {
		router.GET(path, func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			c.File(filepath.Join(dist, "index.html"))
		})
	}
	return router
}

func (s server) handleQuestions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"version": s.questionnaire.Version, "questions": election.PublicQuestions(s.questionnaire)})
}

func (s server) handleReveal(c *gin.Context) {
	names := map[string]string{}
	for _, list := range s.election.Lists {
		names[list.ID] = list.Name
	}
	c.JSON(http.StatusOK, gin.H{"version": s.questionnaire.Version, "questions": s.questionnaire.Questions, "names": names})
}
