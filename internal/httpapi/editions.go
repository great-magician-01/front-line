package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/validation"
)

type editionListResponse struct {
	Items []model.EditionSummary `json:"items"`
	Total int                    `json:"total"`
}

type editionDetailResponse struct {
	Edition model.EditionDetail `json:"edition"`
}

type searchResponse struct {
	Items []model.SearchResult `json:"items"`
}

func queryInt(r *http.Request, key string, fallback, min, max int) (int, *apiProblem) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < min || v > max {
		return fallback, &apiProblem{Status: http.StatusBadRequest, Code: "invalid_request", Message: fmt.Sprintf("%s 必须是 %d 到 %d 之间的整数", key, min, max)}
	}
	return v, nil
}

func (s *Server) handleListEditions(w http.ResponseWriter, r *http.Request) {
	limit, p := queryInt(r, "limit", 50, 1, 200)
	if p != nil {
		writeProblem(w, r, p)
		return
	}
	offset, p := queryInt(r, "offset", 0, 0, 100000)
	if p != nil {
		writeProblem(w, r, p)
		return
	}
	if s.Store == nil {
		writeError(w, r, http.StatusServiceUnavailable, "not_ready", "服务尚未就绪")
		return
	}
	items, total, err := s.Store.ListPublishedEditions(r.Context(), limit, offset)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if items == nil {
		items = []model.EditionSummary{}
	}
	writeJSON(w, http.StatusOK, editionListResponse{Items: items, Total: total})
}

func (s *Server) handleGetEdition(w http.ResponseWriter, r *http.Request) {
	date := chi.URLParam(r, "date")
	if p := validation.ValidateEditionDate("date", date); p != nil {
		writeError(w, r, p.Status, p.Code, p.Message)
		return
	}
	edition, err := s.Store.GetPublishedEdition(r.Context(), date)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "edition_not_found", "未找到该日期的已发布新闻包")
		return
	}
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, editionDetailResponse{Edition: edition})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if validation.RuneLen(q) > 80 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "搜索词过长")
		return
	}
	if q == "" {
		writeJSON(w, http.StatusOK, searchResponse{Items: []model.SearchResult{}})
		return
	}
	items, err := s.Store.SearchPublishedItems(r.Context(), q, 20)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if items == nil {
		items = []model.SearchResult{}
	}
	writeJSON(w, http.StatusOK, searchResponse{Items: items})
}

type internalUploadResponse struct {
	OK            bool   `json:"ok"`
	EditionDate   string `json:"edition_date"`
	GenerationID  string `json:"generation_id"`
	Status        string `json:"status"`
	ContentStatus string `json:"content_status"`
	Created       bool   `json:"created"`
}

func (s *Server) handleInternalUpload(w http.ResponseWriter, r *http.Request) {
	var raw model.UploadPayload
	if p := decodeJSON(w, r, &raw, maxUploadBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	norm, vp := validation.NormalizeUpload(raw)
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	result, err := s.Store.UploadEdition(r.Context(), norm)
	if errors.Is(err, store.ErrIdempotencyConflict) {
		writeError(w, r, http.StatusConflict, "idempotency_conflict", "generation_id 已存在且内容不同，禁止覆盖")
		return
	}
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("edition uploaded",
			"edition_date", result.EditionDate, "generation_id", result.GenerationID,
			"status", result.Status, "content_status", result.ContentStatus,
			"created", result.Created, "request_id", requestIDFromContext(r.Context()),
		)
	}
	writeJSON(w, http.StatusOK, internalUploadResponse{
		OK: true, EditionDate: result.EditionDate, GenerationID: result.GenerationID,
		Status: result.Status, ContentStatus: result.ContentStatus, Created: result.Created,
	})
}

type internalPublishRequest struct {
	EditionDate  string `json:"edition_date"`
	GenerationID string `json:"generation_id"`
}

type internalPublishResponse struct {
	OK             bool   `json:"ok"`
	EditionDate    string `json:"edition_date"`
	GenerationID   string `json:"generation_id"`
	Status         string `json:"status"`
	ContentStatus  string `json:"content_status"`
	AlreadyCurrent bool   `json:"already_current"`
}

func (s *Server) handleInternalPublish(w http.ResponseWriter, r *http.Request) {
	var req internalPublishRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	if vp := validation.ValidateEditionDate("edition_date", req.EditionDate); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	if vp := validation.ValidateID("generation_id", req.GenerationID, 100); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	result, err := s.Store.PublishEdition(r.Context(), req.EditionDate, req.GenerationID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "edition_version_not_found", "未找到对应日期和 generation_id 的新闻版本")
		return
	}
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("edition published",
			"edition_date", result.EditionDate, "generation_id", result.GenerationID,
			"content_status", result.ContentStatus, "already_current", result.AlreadyCurrent,
			"request_id", requestIDFromContext(r.Context()),
		)
	}
	writeJSON(w, http.StatusOK, internalPublishResponse{
		OK: true, EditionDate: result.EditionDate, GenerationID: result.GenerationID,
		Status: result.Status, ContentStatus: result.ContentStatus, AlreadyCurrent: result.AlreadyCurrent,
	})
}
