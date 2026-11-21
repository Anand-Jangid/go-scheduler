package handler

import (
	"encoding/json"
	"net/http"
	"time"
	"uuid"

	"github.com/Anand-Jangid/go-scheduler/internal/model"
	"github.com/Anand-Jangid/go-scheduler/internal/util"
)

func CreateJobHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		util.RespondWithError(w, http.StatusBadRequest,"Method not allowed")
		return
	}

	var req model.Job

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		util.RespondWithError(w, http.StatusBadRequest,"Invalid JSON payload")
		return
	}

	if req.Name == "" {
		util.RespondWithError(w, http.StatusBadRequest,"Job name is required")
		return
	}

	if req.ScheduledAt.IsZero() {
		util.RespondWithError(w, http.StatusBadRequest,"Scheduled time is required")
		return
	}

	if req.ScheduledAt.Before(time.Now()) {
		util.RespondWithError(w, http.StatusBadRequest, "Schedule time cannot be in past")
		return
	}

	id := uuid.NewV7()
	
	job := model.Job {
		Id: id,
		Name: req.Name,
		Payload: req.Payload,
		ScheduledAt: req.ScheduledAt,
		CreatedAt: time.Now(),
	}

	util.RespondWithJSON(w, http.StatusCreated, job)
}