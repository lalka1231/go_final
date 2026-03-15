package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go_final/pkg/db"
)

type ErrorResp struct {
	Error string `json:"error"`
}

type IdResp struct {
	ID string `json:"id"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		editTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResp{Error: "method not allowed"})
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	if err := checkTask(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResp{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, IdResp{
		ID: strconv.FormatInt(id, 10),
	})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: "id is empty"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, ErrorResp{Error: "task not found"})
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	if task.ID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: "id is empty"})
		return
	}

	if err := checkTask(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResp{Error: "task not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResp{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: "id is empty"})
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResp{Error: "task not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResp{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}

func checkTask(task *db.Task) error {
	if task.Title == "" {
		return errors.New("title is empty")
	}

	now := normalizeDate(time.Now())

	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return err
	}
	t = normalizeDate(t)

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if afterNow(now, t) {
			task.Date = next
		}
	} else {
		if afterNow(now, t) {
			task.Date = now.Format(dateFormat)
		}
	}

	return nil
}
