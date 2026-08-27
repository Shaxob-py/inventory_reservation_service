package handlers

import (
	"RestAPI/internal/model"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// GetAllTasks godoc
// @Summary Get all tasks
// @Description Get list of tasks
// @Tags tasks
// @Produce json
// @Success 200 {array} model.Task
// @Router /tasks [get]
func (h *Handler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.GetAll()
	if err != nil {
		ResponseWithError(w, http.StatusInternalServerError, err)
		return
	}
	ResponseWithJson(w, http.StatusOK, tasks)
}

// GetTask godoc
// @Summary Get task by ID
// @Tags tasks
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} model.Task
// @Router /tasks/{id} [get]
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		ResponseWithError(w, http.StatusBadRequest, err)
		return
	}

	task, err := h.store.GetByID(id)
	if err != nil {
		ResponseWithError(w, http.StatusInternalServerError, err)
		return
	}

	ResponseWithJson(w, http.StatusOK, task)
}

// CreateTask godoc
// @Summary Create task
// @Tags tasks
// @Accept json
// @Produce json
// @Param input body model.CreateTask true "Task data"
// @Success 201 {object} model.Task
// @Router /tasks [post]
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var inputTask model.CreateTask

	if err := json.NewDecoder(r.Body).Decode(&inputTask); err != nil {
		ResponseWithError(w, http.StatusBadRequest, err)
		return
	}

	if strings.TrimSpace(inputTask.Title) == "" {
		ResponseWithError(w, http.StatusBadRequest, errors.New("title is required"))
		return
	}
	task, err := h.store.Create(inputTask)
	if err != nil {
		ResponseWithError(w, http.StatusInternalServerError, err)
	}
	ResponseWithJson(w, http.StatusCreated, task)
}

// CreateTask godoc
// @Summary Delete task
// @Tags tasks
// @Accept json
// @Produce json
// @Param input body  true "Task data"
// @Success 204 {object} model.Task
// @Router /tasks [delete]
func (h *Handler) DeleteTasks(w http.ResponseWriter, r *http.Request) {
	ids := chi.URLParam(r, "id")

	id, err := strconv.Atoi(ids)
	if err != nil {
		ResponseWithError(w, http.StatusBadRequest, err)
	}
	err = h.store.Delete(id)
	if err != nil {
		ResponseWithError(w, http.StatusInternalServerError, err)
	}
	ResponseWithJson(w, http.StatusNoContent, map[string]string{"result": "success"})

}
