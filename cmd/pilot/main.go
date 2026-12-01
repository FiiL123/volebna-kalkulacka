package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"volebna-kalkulacka/internal/election"
	"volebna-kalkulacka/internal/httpapi"
	"volebna-kalkulacka/internal/store"
)

func readJSON(path string, target any) {
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, target)
	}
	if err != nil {
		log.Fatalf("Read %s: %v", path, err)
	}
}

func main() {
	address := flag.String("addr", "127.0.0.1:3000", "listen address")
	dbPath := flag.String("db", "pilot.sqlite", "database path")
	dist := flag.String("dist", "web/dist", "built frontend directory")
	data := flag.String("data", "data", "election data directory")
	flag.Parse()
	var official election.Election
	var questionnaire election.Questionnaire
	readJSON(filepath.Join(*data, "election-2023.json"), &official)
	readJSON(filepath.Join(*data, "questionnaire-2023.json"), &questionnaire)
	if err := election.ValidateQuestionnaire(official, questionnaire); err != nil {
		log.Fatal(err)
	}
	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	gin.SetMode(gin.ReleaseMode)
	server := http.Server{
		Addr: *address, Handler: httpapi.NewRouter(official, questionnaire, db, *dist),
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Printf("Pilot listening on http://%s", *address)
	log.Fatal(server.ListenAndServe())
}
