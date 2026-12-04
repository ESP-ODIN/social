package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"social/internal/model"
	"social/internal/service"
)

// parsePostPagination reads the optional limit and offset query parameters
// (defaults 20 and 0). Range checks are left to the service.
func parsePostPagination(r *http.Request) (limit, offset int, ok bool) {
	limit, offset = 20, 0
	query := r.URL.Query()
	for _, param := range []struct {
		name  string
		value *int
	}{{"limit", &limit}, {"offset", &offset}} {
		if query.Has(param.name) {
			value, err := strconv.Atoi(query.Get(param.name))
			if err != nil {
				return 0, 0, false
			}
			*param.value = value
		}
	}
	return limit, offset, true
}

// writePostList answers a posts listing call: 400 on bad input, 500 on storage
// failure, otherwise a JSON array (never null).
func writePostList(w http.ResponseWriter, result []model.Post, err error, failure string) {
	switch {
	case errors.Is(err, service.ErrInvalidUserID), errors.Is(err, service.ErrInvalidPostPagination):
		writePostError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Error(failure+" failed", "error", err)
		writePostError(w, http.StatusInternalServerError, "could not "+failure)
	default:
		if result == nil {
			result = []model.Post{}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			slog.Error("write "+failure+" response failed", "error", err)
		}
	}
}
