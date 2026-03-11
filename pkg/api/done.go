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
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	if id == "" {
		writeJSON(w, ErrorResp{Error: "id is empty"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, ErrorResp{Error: "task not found"})
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSON(w, ErrorResp{Error: "task not found"})
				return
			}
			writeJSON(w, ErrorResp{Error: err.Error()})
			return
		}

		writeJSON(w, map[string]string{})
		return
	}

	next, err := NextDate(normalizeDate(time.Now()), task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	err = db.UpdateDate(next, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, ErrorResp{Error: "task not found"})
			return
		}
		writeJSON(w, ErrorResp{Error: err.Error()})
		return
	}

	writeJSON(w, map[string]string{})
}
