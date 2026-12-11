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

// CreateCommentReport godoc
//
//	@Summary		Report a comment
//	@Description	Reports a comment for the authenticated user. The comment must belong to the given post. A user can only report a given comment once.
//	@Tags			reports
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			postId		path		string					true	"Post ID"		format(uuid)
//	@Param			commentId	path		string					true	"Comment ID"	format(uuid)
//	@Param			report		body		dto.CreateReportRequest	true	"Report details"
//	@Success		201			{object}	model.Report
//	@Failure		400			{object}	dto.ErrorResponse
//	@Failure		401			{string}	string	"Unauthorized"
//	@Failure		404			{object}	dto.ErrorResponse
//	@Failure		409			{object}	dto.ErrorResponse
//	@Failure		413			{object}	dto.ErrorResponse
//	@Failure		500			{object}	dto.ErrorResponse
//	@Router			/api/v1/posts/{postId}/comments/{commentId}/reports [post]
func CreateCommentReport(reports service.ReportService) http.HandlerFunc {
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

		report, err := reports.CreateCommentReport(r.Context(), r.PathValue("postId"), r.PathValue("commentId"), identity.ID, req)
		switch {
		case errors.Is(err, service.ErrInvalidPostID):
			writeReportError(w, http.StatusBadRequest, service.ErrInvalidPostID.Error())
		case errors.Is(err, service.ErrInvalidCommentID):
			writeReportError(w, http.StatusBadRequest, service.ErrInvalidCommentID.Error())
		case errors.Is(err, service.ErrInvalidReason):
			writeReportError(w, http.StatusBadRequest, service.ErrInvalidReason.Error())
		case errors.Is(err, service.ErrCommentNotFound):
			writeReportError(w, http.StatusNotFound, service.ErrCommentNotFound.Error())
		case errors.Is(err, service.ErrAlreadyReportedComment):
			writeReportError(w, http.StatusConflict, service.ErrAlreadyReportedComment.Error())
		case err != nil:
			slog.Error("create comment report failed", "error", err)
			writeReportError(w, http.StatusInternalServerError, "could not report comment")
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(report)
		}
	}
}
