package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Anand-Jangid/go-scheduler/internal/repository"
	"github.com/Anand-Jangid/go-scheduler/internal/service"
	"github.com/Anand-Jangid/go-scheduler/internal/util"
)

type JobHandler struct {
	jobService *service.JobService
}

func NewJobHandler(jobService *service.JobService) *JobHandler {
	return &JobHandler{
		jobService: jobService,
	}
}

type CreateJobRequest struct {
	Name        string    `json:"name"`
	Payload     string    `json:"payload"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

func (j *JobHandler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var req CreateJobRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	job, err := j.jobService.CreateJob(r.Context(), req.Name, req.Payload, req.ScheduledAt)

	if err != nil {
		util.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	util.RespondWithJSON(w, http.StatusCreated, job)
}

func (j *JobHandler) GetAllJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := j.jobService.GetAllJobs(r.Context())

	if err != nil {
		util.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.RespondWithJSON(w, http.StatusOK, jobs)
}

func (j *JobHandler) GetJob(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))

	if err != nil {
		util.RespondWithError(w, http.StatusBadRequest, "Invalid job id")
		return
	}

	job, err := j.jobService.GetJob(r.Context(), id)

	if errors.Is(err, repository.ErrorNotFound) {
		util.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		util.RespondWithError(w, http.StatusInternalServerError, "Unable to fetch job")
		return
	}
	util.RespondWithJSON(w, http.StatusOK, job)
}

func (j *JobHandler) DeleteJob(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))

	if err != nil {
		log.Println(err.Error())
		util.RespondWithError(w, http.StatusBadRequest, "Invalid job id")
		return
	}

	err = j.jobService.DeleteJob(r.Context(), id)

	if errors.Is(err, repository.ErrorNotFound) {
		util.RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		util.RespondWithError(w, http.StatusInternalServerError, "Unable to delete job")
		return
	}
	util.RespondWithJSON(w, http.StatusNoContent, nil)
}
