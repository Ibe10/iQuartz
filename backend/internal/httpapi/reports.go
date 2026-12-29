package httpapi

import (
	"net/http"

	"stockflow/internal/domain"
)

func (s *server) dailySales(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if err := domain.ValidateReportDate(date); err != nil {
		writeError(w, r, err)
		return
	}
	report, err := s.store.DailySales(r.Context(), date)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
