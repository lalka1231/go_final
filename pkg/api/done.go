package api

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"go_final/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResp{Error: "method not allowed"})
		return
	}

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

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSON(w, http.StatusNotFound, ErrorResp{Error: "task not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, ErrorResp{Error: err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{})
		return
	}

	next, err := NextDate(normalizeDate(time.Now()), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	err = db.UpdateDate(next, id)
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
