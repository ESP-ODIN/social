package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/ESP-ODIN/authkit-go"
	"social/internal/dto"
	"social/internal/service"
)

// CreateReport godoc
//
//	@Summary		Report a post
//	@Description	Reports a post for the authenticated user. A user can only report a given post once.
//	@Tags			reports
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId	path		string					true	"Post ID"	format(uuid)
//	@Param			report	body		dto.CreateReportRequest	true	"Report details"
//	@Success		201		{object}	model.Report
//	@Failure		400		{object}	dto.ErrorResponse
//	@Failure		401		{string}	string	"Unauthorized"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		409		{object}	dto.ErrorResponse
//	@Failure		413		{object}	dto.ErrorResponse
//	@Failure		500		{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/reports [post]
func CreateReport(reports service.ReportService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity, ok := authkit.IdentityFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var req dto.CreateReportRequest
		if err := decoder.Decode(&req); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeReportError(w, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			writeReportError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeReportError(w, http.StatusRequestEntityTooLarge, "request body too large")
				return
			}
			writeReportError(w, http.StatusBadRequest, "request body must contain one JSON object")
			return
		}

		report, err := reports.Create(r.Context(), r.PathValue("postId"), identity.ID, req)
		switch {
		case errors.Is(err, service.ErrInvalidPostID):
			writeReportError(w, http.StatusBadRequest, service.ErrInvalidPostID.Error())
		case errors.Is(err, service.ErrInvalidReason):
			writeReportError(w, http.StatusBadRequest, service.ErrInvalidReason.Error())
		case errors.Is(err, service.ErrPostNotFound):
			writeReportError(w, http.StatusNotFound, service.ErrPostNotFound.Error())
		case errors.Is(err, service.ErrAlreadyReported):
			writeReportError(w, http.StatusConflict, service.ErrAlreadyReported.Error())
		case err != nil:
			slog.Error("create report failed", "error", err)
			writeReportError(w, http.StatusInternalServerError, "could not report post")
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(report)
		}
	}
}

func writeReportError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{Error: message})
}
