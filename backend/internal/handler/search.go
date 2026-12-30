package handler

import (
	"net/http"

	"github.com/reddeaux/reddeaux/internal/service"
)

type SearchHandler struct {
	search *service.SearchService
}

func NewSearch(search *service.SearchService) *SearchHandler {
	return &SearchHandler{search: search}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	results, err := h.search.Search(r.Context(), r.URL.Query().Get("q"), viewerID(r))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}
