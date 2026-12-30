package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/imports"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/storage"
)

const maxCoursePreviewJSONBody = 2 << 10

func (s *Server) importsStore() storage.ImportStore {
	if provider, ok := s.repo.(interface {
		Imports() storage.ImportStore
	}); ok {
		return provider.Imports()
	}
	return nil
}

func courseRecordToImport(d storage.CourseDocument) imports.CourseDocument {
	return imports.CourseDocument{
		ID:            d.ID,
		StudentID:     d.StudentID,
		Filename:      d.Filename,
		ContentType:   d.ContentType,
		SizeBytes:     d.SizeBytes,
		SHA256:        d.SHA256,
		PageCount:     d.PageCount,
		Status:        d.Status,
		Error:         d.Error,
		ExtractedJSON: d.ExtractedJSON,
		CreatedAt:     d.CreatedAt,
		UpdatedAt:     d.UpdatedAt,
	}
}

func courseMapRecordToImport(m storage.CourseMapRecord) imports.CourseMap {
	return imports.CourseMap{
		ID:           m.ID,
		StudentID:    m.StudentID,
		DocumentID:   m.DocumentID,
		MetaJSON:     m.MetaJSON,
		DailyMinutes: m.DailyMinutes,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		ConfirmedAt:  m.ConfirmedAt,
	}
}

func courseTopicRecordToImport(t storage.CourseTopicRecord) imports.CourseTopic {
	return imports.CourseTopic{
		ID:                t.ID,
		MapID:             t.MapID,
		Ordinal:           t.Ordinal,
		OriginalName:      t.OriginalName,
		Name:              t.Name,
		SourceLocation:    t.SourceLocation,
		Parent:            t.Parent,
		Level:             t.Level,
		ConceptID:         t.ConceptID,
		ConceptLabel:      t.ConceptLabel,
		KPOrdinals:        t.KPOrdinals,
		Confidence:        t.Confidence,
		Rationale:         t.Rationale,
		Status:            t.Status,
		StudentConfirmed:  t.StudentConfirmed,
		DirectPrereqs:     t.DirectPrereqs,
		TransitivePrereqs: t.TransitivePrereqs,
		Supporting:        t.Supporting,
		Mentions:          t.Mentions,
		Evidence:          t.Evidence,
		SuggestedJSON:     t.SuggestedJSON,
		CreatedAt:         t.CreatedAt,
		UpdatedAt:         t.UpdatedAt,
	}
}

func importCourseToRecords(d imports.CourseDocument, m imports.CourseMap, topics []imports.CourseTopic) (storage.CourseDocument, storage.CourseMapRecord, []storage.CourseTopicRecord) {
	doc := storage.CourseDocument{
		ID:            d.ID,
		StudentID:     d.StudentID,
		Filename:      d.Filename,
		ContentType:   d.ContentType,
		SizeBytes:     d.SizeBytes,
		SHA256:        d.SHA256,
		PageCount:     d.PageCount,
		Status:        d.Status,
		Error:         d.Error,
		ExtractedJSON: d.ExtractedJSON,
		CreatedAt:     d.CreatedAt,
		UpdatedAt:     d.UpdatedAt,
	}
	mr := storage.CourseMapRecord{
		ID:           m.ID,
		StudentID:    m.StudentID,
		DocumentID:   m.DocumentID,
		MetaJSON:     m.MetaJSON,
		DailyMinutes: m.DailyMinutes,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		ConfirmedAt:  m.ConfirmedAt,
	}
	trs := make([]storage.CourseTopicRecord, 0, len(topics))
	for _, t := range topics {
		trs = append(trs, storage.CourseTopicRecord{
			ID:                t.ID,
			MapID:             t.MapID,
			Ordinal:           t.Ordinal,
			OriginalName:      t.OriginalName,
			Name:              t.Name,
			SourceLocation:    t.SourceLocation,
			Parent:            t.Parent,
			Level:             t.Level,
			ConceptID:         t.ConceptID,
			ConceptLabel:      t.ConceptLabel,
			KPOrdinals:        t.KPOrdinals,
			Confidence:        t.Confidence,
			Rationale:         t.Rationale,
			Status:            t.Status,
			StudentConfirmed:  t.StudentConfirmed,
			DirectPrereqs:     t.DirectPrereqs,
			TransitivePrereqs: t.TransitivePrereqs,
			Supporting:        t.Supporting,
			Mentions:          t.Mentions,
			Evidence:          t.Evidence,
			SuggestedJSON:     t.SuggestedJSON,
			CreatedAt:         t.CreatedAt,
			UpdatedAt:         t.UpdatedAt,
		})
	}
	return doc, mr, trs
}

// buildCoursePreview computes the extracted/mapped result once without
// creating visible course_documents or course_maps rows.
func (s *Server) buildCoursePreview(r *http.Request, studentID, kind, docID, mapID, filename, contentType, sha string, size int64, pageCount int, status string, doc *coursemapper.ExtractedDocument, now time.Time) (imports.CourseCommitPayload, []imports.Issue, error) {
	topics, mapDiagnostics := s.mapCourseDocument(r.Context(), studentID, doc)
	doc.Diagnostics = mapDiagnostics
	extractedJSON, err := json.Marshal(doc)
	if err != nil {
		return imports.CourseCommitPayload{}, nil, err
	}
	m := &coursemapper.CourseMap{
		ID:          mapID,
		DocumentID:  docID,
		StudentID:   studentID,
		Meta:        doc.Meta,
		Topics:      topics,
		Status:      "draft",
		Origin:      doc.Origin,
		EmptyReason: doc.EmptyReason,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if m.Meta.DailyMinutes <= 0 {
		m.Meta.DailyMinutes = 30
	}
	m.Warnings = doc.Warnings
	m.Diagnostics = mapDiagnostics
	m.NeedsOCR = doc.NeedsOCR
	scopeTopicIDs(m)
	mapRecord, topicRecords := mapToRecords(m)

	docRecord := storage.CourseDocument{
		ID:            docID,
		StudentID:     studentID,
		Filename:      filename,
		ContentType:   contentType,
		SizeBytes:     size,
		SHA256:        sha,
		PageCount:     pageCount,
		Status:        status,
		ExtractedJSON: string(extractedJSON),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	payload := imports.CourseCommitPayload{
		Mode:     kind,
		Document: courseRecordToImport(docRecord),
		Map:      courseMapRecordToImport(mapRecord),
		Topics:   make([]imports.CourseTopic, 0, len(topicRecords)),
	}
	for _, t := range topicRecords {
		payload.Topics = append(payload.Topics, courseTopicRecordToImport(t))
	}

	issues := make([]imports.Issue, 0, len(doc.Warnings)+2)
	for _, warning := range doc.Warnings {
		msg := strings.TrimSpace(warning)
		if len(msg) > 480 {
			msg = msg[:480]
		}
		if msg != "" {
			issues = append(issues, imports.Issue{Code: "warning", Message: msg})
		}
	}
	if doc.NeedsOCR {
		issues = append(issues, imports.Issue{
			Code:    "needs_ocr",
			Message: "No readable text was found. OCR could not recover text, so the draft map will start empty.",
		})
	}
	for _, d := range doc.Diagnostics {
		if strings.HasPrefix(strings.TrimSpace(d), "ocr_applied=true") || strings.Contains(d, "ocr_applied=true") {
			issues = append(issues, imports.Issue{
				Code:    "ocr_applied",
				Message: "Scanned pages were read with local OCR. Check the extracted topics before committing.",
			})
			break
		}
	}
	return payload, issues, nil
}

func (s *Server) createCoursePreviewResponse(w http.ResponseWriter, r *http.Request, studentID, kind, idempotencyKey, checksum string, source []byte, payload imports.CourseCommitPayload, issues []imports.Issue, status string, now time.Time) {
	store := s.importsStore()
	normalized, blocked, err := imports.NormalizeIssues(issues)
	if err != nil {
		writeError(w, "invalid import preview", http.StatusBadRequest)
		return
	}
	if blocked {
		status = imports.StatusInvalid
	}
	payloadJSON := "{}"
	if status == imports.StatusReady {
		raw, err := json.Marshal(payload)
		if err != nil {
			writeError(w, "could not build the import preview", http.StatusInternalServerError)
			return
		}
		payloadJSON = string(raw)
	}
	issuesJSON, _ := json.Marshal(normalized)
	preview, created, err := store.CreateImportPreview(imports.Preview{
		StudentID:      studentID,
		Kind:           kind,
		Scope:          "course_mapper",
		IdempotencyKey: idempotencyKey,
		Checksum:       checksum,
		Status:         status,
		PayloadJSON:    payloadJSON,
		IssuesJSON:     string(issuesJSON),
		Source:         source,
		ExpiresAt:      now.Add(imports.DefaultPreviewTTL),
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		if errors.Is(err, imports.ErrConflict) {
			writeError(w, "idempotency key was already used with a different upload", http.StatusConflict)
			return
		}
		if errors.Is(err, imports.ErrInvalid) {
			writeError(w, "invalid import preview", http.StatusBadRequest)
			return
		}
		log.Printf("course import preview: create: %v", err)
		writeError(w, "could not store the import preview", http.StatusInternalServerError)
		return
	}
	out, err := coursePreviewJSON(preview, now)
	if err != nil {
		log.Printf("course import preview: render: %v", err)
		writeError(w, "could not read the import preview", http.StatusInternalServerError)
		return
	}
	code := http.StatusOK
	if created {
		code = http.StatusCreated
	}
	writeJSONWithStatus(w, out, code)
}

func coursePreviewJSON(p *imports.Preview, now time.Time) (map[string]any, error) {
	view := map[string]any{
		"id":              p.ID,
		"kind":            p.Kind,
		"scope":           p.Scope,
		"status":          imports.EffectiveStatus(p, now),
		"checksum":        p.Checksum,
		"idempotency_key": p.IdempotencyKey,
		"expires_at":      p.ExpiresAt,
		"created_at":      p.CreatedAt,
	}
	issues := make([]imports.Issue, 0)
	if p.IssuesJSON != "" {
		_ = json.Unmarshal([]byte(p.IssuesJSON), &issues)
	}
	view["issues"] = issues
	if p.PayloadJSON != "" && p.PayloadJSON != "{}" {
		var payload imports.CourseCommitPayload
		if err := json.Unmarshal([]byte(p.PayloadJSON), &payload); err == nil && payload.Document.ID != "" && payload.Map.ID != "" {
			doc, mapRec, topicRecs := importCourseToRecords(payload.Document, payload.Map, payload.Topics)
			cm := mapFromRecords(&mapRec, topicRecs)
			applyExtraction(&cm, &doc)
			view["document"] = documentJSON(doc)
			view["map"] = mapJSON(&cm)
		}
	}
	return map[string]any{"preview": view}, nil
}

func (s *Server) handleCourseMapperImportPreview(w http.ResponseWriter, r *http.Request, studentID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.importsStore()
	if store == nil || s.courseMapperStore() == nil {
		writeError(w, "course import preview is not enabled", http.StatusServiceUnavailable)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey != "" {
		if _, err := imports.ValidateIdempotencyKey(idempotencyKey); err != nil {
			writeError(w, "idempotency key is invalid", http.StatusBadRequest)
			return
		}
	}
	contentType := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		s.previewCourseUpload(w, r, studentID, store, idempotencyKey)
		return
	}
	s.previewCourseLibraryImport(w, r, studentID, store, idempotencyKey)
}

func (s *Server) previewCourseUpload(w http.ResponseWriter, r *http.Request, studentID string, store storage.ImportStore, idempotencyKey string) {
	maxBytes := courseMapperMaxBytes()
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	const multipartMemoryBytes = 4 << 20
	if err := r.ParseMultipartForm(multipartMemoryBytes); err != nil {
		writeError(w, "the upload is too large or malformed", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, header, err := r.FormFile("document")
	if err != nil {
		writeError(w, "choose a PDF, DOCX, Markdown or plain text file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		writeError(w, "could not read the upload", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		writeError(w, "the upload is empty", http.StatusBadRequest)
		return
	}
	if int64(len(data)) > maxBytes {
		writeError(w, fmt.Sprintf("the upload is larger than %d bytes", maxBytes), http.StatusRequestEntityTooLarge)
		return
	}
	filename := cleanUploadName(header.Filename)
	if filename == "" {
		writeError(w, "the upload needs a filename", http.StatusBadRequest)
		return
	}
	if !acquireCourseMapperSlot() {
		w.Header().Set("Retry-After", "5")
		writeError(w, "course mapping is busy; try again in a moment", http.StatusServiceUnavailable)
		return
	}
	defer releaseCourseMapperSlot()
	now := time.Now().UTC()
	checksum := imports.Checksum(data)
	source := data
	if len(source) > courseMapperMaxStoredOriginalBytes {
		source = []byte{}
	}
	doc, contentType, err := coursemapper.Extract(data, courseMapperMaxPages())
	if err != nil {
		issue := imports.Issue{Code: "extract_failed", Message: courseMapperExtractError(err), Blocking: true}
		s.createCoursePreviewResponse(w, r, studentID, imports.KindCourseUpload, idempotencyKey, checksum, source, imports.CourseCommitPayload{}, []imports.Issue{issue}, imports.StatusInvalid, now)
		return
	}
	documentID := newUUID()
	mapID := newUUID()
	payload, issues, err := s.buildCoursePreview(r, studentID, imports.KindCourseUpload, documentID, mapID, filename, contentType, checksum, int64(len(data)), doc.PageCount, "extracted", doc, now)
	if err != nil {
		log.Printf("course import preview: build: %v", err)
		writeError(w, "could not build the import preview", http.StatusInternalServerError)
		return
	}
	_ = store
	s.createCoursePreviewResponse(w, r, studentID, imports.KindCourseUpload, idempotencyKey, checksum, source, payload, issues, imports.StatusReady, now)
}

func (s *Server) previewCourseLibraryImport(w http.ResponseWriter, r *http.Request, studentID string, store storage.ImportStore, idempotencyKey string) {
	if s.documents == nil || s.extractions == nil {
		writeError(w, "course import is not enabled", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		DocumentID string `json:"document_id"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCoursePreviewJSONBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.DocumentID == "" {
		writeError(w, "document_id is required", http.StatusBadRequest)
		return
	}
	document, err := s.documents.Get(r.Context(), studentID, req.DocumentID)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			writeError(w, "that document is not in your library", http.StatusNotFound)
			return
		}
		log.Printf("course import preview: read document: %v", err)
		writeError(w, "could not read the document", http.StatusInternalServerError)
		return
	}
	result, err := s.extractions.Latest(r.Context(), studentID, document.ID)
	if err != nil {
		if errors.Is(err, extractions.ErrNotFound) {
			writeError(w, "read the text of this file first", http.StatusConflict)
			return
		}
		log.Printf("course import preview: read extraction: %v", err)
		writeError(w, "could not read the extracted text", http.StatusInternalServerError)
		return
	}
	courseStore := s.courseMapperStore()
	if existing, _, err := courseStore.GetCourseMapByDocument(studentID, document.ID); err == nil && existing != nil {
		writeJSONWithStatus(w, map[string]any{
			"error":        "a course map already exists for this file",
			"map_id":       existing.ID,
			"status":       existing.Status,
			"no_overwrite": true,
		}, http.StatusConflict)
		return
	}
	src := coursemapper.Source{
		DocumentID:        document.ID,
		DocumentName:      document.Name,
		ContentType:       document.ContentType,
		ExtractionVersion: result.Extraction.Version,
		Algorithm:         result.Extraction.Algorithm,
	}
	extracted, err := coursemapper.FromExtraction(src, result.Pages)
	if err != nil {
		writeError(w, "the extracted text has no usable sections", http.StatusUnprocessableEntity)
		return
	}
	now := time.Now().UTC()
	checksum := document.SHA256
	if checksum == "" {
		checksum = imports.Checksum([]byte(document.ID))
	}
	mapID := newUUID()
	payload, issues, err := s.buildCoursePreview(r, studentID, imports.KindCourseLibrary, document.ID, mapID, document.Name, document.ContentType, document.SHA256, document.Size, result.Extraction.PageCount, storage.CourseDocumentImported, extracted, now)
	if err != nil {
		log.Printf("course import preview: build library: %v", err)
		writeError(w, "could not build the import preview", http.StatusInternalServerError)
		return
	}
	_ = store
	s.createCoursePreviewResponse(w, r, studentID, imports.KindCourseLibrary, idempotencyKey, checksum, nil, payload, issues, imports.StatusReady, now)
}

func (s *Server) handleCourseMapperImportCommit(w http.ResponseWriter, r *http.Request, studentID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.importsStore()
	if store == nil {
		writeError(w, "course import commit is not enabled", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		PreviewID      string `json:"preview_id"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCoursePreviewJSONBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	req.PreviewID = strings.TrimSpace(req.PreviewID)
	if req.PreviewID == "" {
		writeError(w, "preview_id is required", http.StatusBadRequest)
		return
	}
	key := strings.TrimSpace(req.IdempotencyKey)
	if key == "" {
		key = strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	}
	key, err := imports.ValidateIdempotencyKey(key)
	if err != nil {
		writeError(w, "idempotency key is required", http.StatusBadRequest)
		return
	}
	preview, err := store.GetImportPreview(studentID, req.PreviewID)
	if err != nil {
		log.Printf("course import commit: read preview: %v", err)
		writeError(w, "could not read the import preview", http.StatusInternalServerError)
		return
	}
	if preview == nil {
		writeError(w, "import preview not found", http.StatusNotFound)
		return
	}
	if preview.Kind != imports.KindCourseUpload && preview.Kind != imports.KindCourseLibrary {
		writeError(w, "unsupported import preview kind", http.StatusBadRequest)
		return
	}
	// A retry with the same key returns the stored receipt before quota or
	// expiry checks.
	if existing, err := store.GetImportCommitByKey(studentID, preview.Kind, key); err == nil && existing != nil {
		if existing.PreviewID != preview.ID {
			writeError(w, "idempotency key was already used for a different import", http.StatusConflict)
			return
		}
		s.writeCourseCommitResponse(w, existing, false)
		return
	} else if err != nil {
		log.Printf("course import commit: read existing receipt: %v", err)
		writeError(w, "could not read the import receipt", http.StatusInternalServerError)
		return
	}
	now := time.Now().UTC()
	if preview.Status == imports.StatusCommitted {
		writeError(w, "import preview was already committed", http.StatusConflict)
		return
	}
	if imports.IsExpired(preview, now) {
		writeError(w, "import preview has expired", http.StatusGone)
		return
	}
	if preview.Status != imports.StatusReady {
		writeError(w, "import preview has blocking errors", http.StatusUnprocessableEntity)
		return
	}
	if preview.Kind == imports.KindCourseUpload && !s.reserveQuota(w, r, metering.MetricCourseUploads) {
		return
	}
	commit, created, err := store.CommitCourseImport(studentID, preview.ID, key, now)
	if err != nil {
		s.writeCourseImportError(w, err)
		return
	}
	s.writeCourseCommitResponse(w, commit, created)
}

func (s *Server) writeCourseImportError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, imports.ErrNotFound):
		writeError(w, "import preview not found", http.StatusNotFound)
	case errors.Is(err, imports.ErrExpired):
		writeError(w, "import preview has expired", http.StatusGone)
	case errors.Is(err, imports.ErrNotReady):
		writeError(w, "import preview has blocking errors", http.StatusUnprocessableEntity)
	case errors.Is(err, imports.ErrAlreadyCommit):
		writeError(w, "import preview was already committed", http.StatusConflict)
	case errors.Is(err, imports.ErrConflict):
		writeError(w, "idempotency key conflicts with another import", http.StatusConflict)
	case errors.Is(err, imports.ErrInvalid):
		writeError(w, "invalid import request", http.StatusBadRequest)
	default:
		log.Printf("course import commit: %v", err)
		writeError(w, "could not commit the import", http.StatusInternalServerError)
	}
}

func (s *Server) writeCourseCommitResponse(w http.ResponseWriter, commit *imports.Commit, created bool) {
	var result imports.CourseCommitResult
	if err := json.Unmarshal([]byte(commit.ResultJSON), &result); err != nil {
		log.Printf("course import commit: decode receipt: %v", err)
		writeError(w, "could not read the import receipt", http.StatusInternalServerError)
		return
	}
	doc, mapRec, topicRecs := importCourseToRecords(result.Document, result.Map, result.Topics)
	cm := mapFromRecords(&mapRec, topicRecs)
	applyExtraction(&cm, &doc)
	code := http.StatusOK
	if created {
		code = http.StatusCreated
	}
	writeJSONWithStatus(w, map[string]any{
		"receipt_id":      commit.ID,
		"preview_id":      commit.PreviewID,
		"idempotency_key": commit.IdempotencyKey,
		"committed_at":    commit.CreatedAt,
		"document":        documentJSON(doc),
		"map":             mapJSON(&cm),
	}, code)
}
