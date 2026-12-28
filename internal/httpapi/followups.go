package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/great-magician-01/front-line/internal/model"
	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/validation"
)

type createFollowUpRequest struct {
	DocumentVersionID string `json:"document_version_id"`
	ItemID            string `json:"item_id"`
	SelectedText      string `json:"selected_text"`
	Prefix            string `json:"prefix"`
	Suffix            string `json:"suffix"`
	StartOffset       int    `json:"start_offset"`
	EndOffset         int    `json:"end_offset"`
	Note              string `json:"note"`
	Mode              string `json:"mode"`
	ClientRequestID   string `json:"client_request_id"`
}

type createFollowUpResponse struct {
	FollowUp model.FollowUpSummary `json:"follow_up"`
	Created  bool                  `json:"created"`
}

type updateFollowUpRequest struct {
	FollowUpID string  `json:"follow_up_id"`
	Action     string  `json:"action"`
	Note       *string `json:"note"`
}

type retryFollowUpRequest struct {
	FollowUpID string `json:"follow_up_id"`
}

type followUpResponse struct {
	FollowUp model.FollowUpSummary `json:"follow_up"`
}

func rejectNUL(field, value string) *apiProblem {
	if strings.ContainsRune(value, 0) {
		return &apiProblem{Status: 400, Code: "invalid_request", Message: field + " 包含非法字符"}
	}
	return nil
}

func validateFollowUpNote(note string) (string, *apiProblem) {
	trimmed := strings.TrimSpace(note)
	if p := rejectNUL("note", trimmed); p != nil {
		return "", p
	}
	if validation.RuneLen(trimmed) > 1000 {
		return "", &apiProblem{Status: 400, Code: "invalid_request", Message: "note 不能超过 1000 个字符"}
	}
	return trimmed, nil
}

func (s *Server) handleCreateFollowUp(w http.ResponseWriter, r *http.Request) {
	var req createFollowUpRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	if vp := validation.ValidateID("document_version_id", req.DocumentVersionID, 100); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	itemID, vp := validation.ValidateUUID("item_id", req.ItemID)
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	selected := strings.TrimSpace(req.SelectedText)
	if selected == "" {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "selected_text 不能为空")
		return
	}
	if validation.RuneLen(selected) > 2000 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "selected_text 不能超过 2000 个字符")
		return
	}
	if p := rejectNUL("selected_text", selected); p != nil {
		writeProblem(w, r, p)
		return
	}
	if validation.RuneLen(req.Prefix) > 500 || validation.RuneLen(req.Suffix) > 500 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "prefix 和 suffix 不能超过 500 个字符")
		return
	}
	if p := rejectNUL("prefix", req.Prefix); p != nil {
		writeProblem(w, r, p)
		return
	}
	if p := rejectNUL("suffix", req.Suffix); p != nil {
		writeProblem(w, r, p)
		return
	}
	if req.StartOffset < 0 || req.EndOffset <= req.StartOffset || req.EndOffset > 10000000 || req.EndOffset-req.StartOffset > 10000 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "start_offset 与 end_offset 无效")
		return
	}
	note, p := validateFollowUpNote(req.Note)
	if p != nil {
		writeProblem(w, r, p)
		return
	}
	if req.Mode != model.FollowOnce && req.Mode != model.FollowContinuous {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "mode 必须是 once 或 continuous")
		return
	}
	if vp := validation.ValidateID("client_request_id", req.ClientRequestID, 100); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	session := sessionFromContext(r.Context())
	id, created, err := s.Store.CreateFollowUp(r.Context(), store.CreateFollowUpInput{
		UserID:            session.UserID,
		DocumentVersionID: req.DocumentVersionID,
		ItemID:            itemID,
		SelectedText:      selected,
		Prefix:            req.Prefix,
		Suffix:            req.Suffix,
		StartOffset:       req.StartOffset,
		EndOffset:         req.EndOffset,
		Note:              note,
		Mode:              req.Mode,
		ClientRequestID:   req.ClientRequestID,
	})
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	summary, err := s.Store.GetFollowUpSummary(r.Context(), session.UserID, id)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("follow-up created", "follow_up_id", summary.ID, "mode", summary.Mode, "created", created, "request_id", requestIDFromContext(r.Context()))
	}
	writeJSON(w, http.StatusOK, createFollowUpResponse{FollowUp: summary, Created: created})
}

func (s *Server) handleListFollowUps(w http.ResponseWriter, r *http.Request) {
	limit, p := queryInt(r, "limit", 100, 1, 200)
	if p != nil {
		writeProblem(w, r, p)
		return
	}
	offset, p := queryInt(r, "offset", 0, 0, 100000)
	if p != nil {
		writeProblem(w, r, p)
		return
	}
	session := sessionFromContext(r.Context())
	list, err := s.Store.ListFollowUps(r.Context(), session.UserID, limit, offset, s.now(), s.Location)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if list.Items == nil {
		list.Items = []model.FollowUpSummary{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetFollowUp(w http.ResponseWriter, r *http.Request) {
	id, vp := validation.ValidateUUID("id", chi.URLParam(r, "id"))
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	session := sessionFromContext(r.Context())
	detail, err := s.Store.GetFollowUpDetail(r.Context(), session.UserID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "follow_up_not_found", "未找到该关注")
		return
	}
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if detail.Runs == nil {
		detail.Runs = []model.FollowRun{}
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleUpdateFollowUp(w http.ResponseWriter, r *http.Request) {
	var req updateFollowUpRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	id, vp := validation.ValidateUUID("follow_up_id", req.FollowUpID)
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	var note string
	switch req.Action {
	case model.ActionUpdateNote:
		if req.Note == nil {
			writeError(w, r, http.StatusBadRequest, "invalid_request", "update_note 需要提供 note 字段")
			return
		}
		trimmed, p := validateFollowUpNote(*req.Note)
		if p != nil {
			writeProblem(w, r, p)
			return
		}
		note = trimmed
	case model.ActionPause, model.ActionResume, model.ActionCancel:
	default:
		writeError(w, r, http.StatusBadRequest, "invalid_request", "action 必须是 update_note、pause、resume 或 cancel")
		return
	}
	session := sessionFromContext(r.Context())
	if err := s.Store.UpdateFollowUp(r.Context(), session.UserID, id, req.Action, note); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "follow_up_not_found", "未找到该关注")
			return
		}
		s.writeStoreError(w, r, err)
		return
	}
	summary, err := s.Store.GetFollowUpSummary(r.Context(), session.UserID, id)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("follow-up updated", "follow_up_id", summary.ID, "action", req.Action, "status", summary.Status, "request_id", requestIDFromContext(r.Context()))
	}
	writeJSON(w, http.StatusOK, followUpResponse{FollowUp: summary})
}

func (s *Server) handleRetryFollowUp(w http.ResponseWriter, r *http.Request) {
	var req retryFollowUpRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	id, vp := validation.ValidateUUID("follow_up_id", req.FollowUpID)
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	session := sessionFromContext(r.Context())
	if err := s.Store.RetryFollowUp(r.Context(), session.UserID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, r, http.StatusNotFound, "follow_up_not_found", "未找到该关注")
			return
		}
		s.writeStoreError(w, r, err)
		return
	}
	summary, err := s.Store.GetFollowUpSummary(r.Context(), session.UserID, id)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("follow-up retry requested", "follow_up_id", summary.ID, "request_id", requestIDFromContext(r.Context()))
	}
	writeJSON(w, http.StatusOK, followUpResponse{FollowUp: summary})
}

type internalPullRequest struct {
	EditionDate string `json:"edition_date"`
	Limit       int    `json:"limit"`
}

type internalPullResponse struct {
	Runs []model.FollowTask `json:"runs"`
}

func (s *Server) handleInternalPull(w http.ResponseWriter, r *http.Request) {
	var req internalPullRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	if vp := validation.ValidateEditionDate("edition_date", req.EditionDate); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	if req.Limit == 0 {
		req.Limit = 50
	}
	if req.Limit < 1 || req.Limit > 200 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "limit 必须是 1 到 200 之间的整数")
		return
	}
	runs, err := s.Store.PullFollowRuns(r.Context(), req.EditionDate, req.Limit)
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if runs == nil {
		runs = []model.FollowTask{}
	}
	if s.Logger != nil {
		s.Logger.Info("follow runs pulled", "edition_date", req.EditionDate, "count", len(runs), "request_id", requestIDFromContext(r.Context()))
	}
	writeJSON(w, http.StatusOK, internalPullResponse{Runs: runs})
}

type internalAckRequest struct {
	FollowRunID   string `json:"follow_run_id"`
	GenerationID  string `json:"generation_id"`
	EditionDate   string `json:"edition_date"`
	Status        string `json:"status"`
	ResultItemKey string `json:"result_item_key"`
	ErrorSummary  string `json:"error_summary"`
}

type internalAckResponse struct {
	OK        bool   `json:"ok"`
	Status    string `json:"status"`
	Duplicate bool   `json:"duplicate"`
}

func (s *Server) handleInternalAck(w http.ResponseWriter, r *http.Request) {
	var req internalAckRequest
	if p := decodeJSON(w, r, &req, maxBrowserBytes); p != nil {
		writeProblem(w, r, p)
		return
	}
	runID, vp := validation.ValidateUUID("follow_run_id", req.FollowRunID)
	if vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	if vp := validation.ValidateID("generation_id", req.GenerationID, 100); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	if vp := validation.ValidateEditionDate("edition_date", req.EditionDate); vp != nil {
		writeError(w, r, vp.Status, vp.Code, vp.Message)
		return
	}
	if req.Status != model.RunCompleted && req.Status != model.RunNoUpdate && req.Status != model.RunFailed {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "status 必须是 completed、no_update 或 failed")
		return
	}
	if req.Status == model.RunCompleted {
		if vp := validation.ValidateID("result_item_key", req.ResultItemKey, 120); vp != nil {
			writeError(w, r, vp.Status, vp.Code, vp.Message)
			return
		}
	}
	if validation.RuneLen(req.ErrorSummary) > 2000 {
		writeError(w, r, http.StatusBadRequest, "invalid_request", "error_summary 不能超过 2000 个字符")
		return
	}
	result, err := s.Store.AckFollowRun(r.Context(), store.AckInput{
		FollowRunID:   runID,
		GenerationID:  req.GenerationID,
		EditionDate:   req.EditionDate,
		Status:        req.Status,
		ResultItemKey: req.ResultItemKey,
		ErrorSummary:  req.ErrorSummary,
	})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "follow_run_not_found", "未找到该关注执行记录")
		return
	}
	if err != nil {
		s.writeStoreError(w, r, err)
		return
	}
	if s.Logger != nil {
		s.Logger.Info("follow run acknowledged",
			"follow_run_id", runID, "status", result.Status, "duplicate", result.Duplicate,
			"generation_id", req.GenerationID, "request_id", requestIDFromContext(r.Context()),
		)
	}
	writeJSON(w, http.StatusOK, internalAckResponse{OK: true, Status: result.Status, Duplicate: result.Duplicate})
}
