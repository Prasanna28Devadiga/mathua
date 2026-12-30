package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/exports"
	"github.com/chuma-beep/mathua/internal/memory"
	"github.com/chuma-beep/mathua/internal/pages"
)

type featureTestStore interface {
	CreateStudent(name string) (*Student, error)
	DeleteAccount(studentID string) error
	Memories() MemoryStore
	Pages() LearningPageStore
	DataExports() DataExportStore
}

func runMemoryStorageLifecycle(t *testing.T, store featureTestStore) {
	t.Helper()
	ctx := context.Background()
	owner, err := store.CreateStudent("Memory Owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateStudent("Memory Other")
	if err != nil {
		t.Fatal(err)
	}
	ms := store.Memories()
	now := time.Now().UTC().Add(time.Minute)
	prefs, err := ms.GetMemoryPreferences(ctx, owner.ID)
	if err != nil || prefs.Enabled {
		t.Fatalf("default prefs = %+v %v", prefs, err)
	}
	if prefs, err = ms.SetMemoryPreferences(ctx, owner.ID, true, now); err != nil || !prefs.Enabled {
		t.Fatalf("enable prefs = %+v %v", prefs, err)
	}
	created, isNew, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindGoal, Key: "target", Content: "Finish calculus", Sensitivity: memory.SensitivityNormal}, now)
	if err != nil || !isNew || created.ID == "" || created.Version != 1 {
		t.Fatalf("create memory = %+v new=%v err=%v", created, isNew, err)
	}
	replayed, isNew, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindGoal, Key: "target", Content: "Finish calculus", Sensitivity: memory.SensitivityNormal}, now)
	if err != nil || isNew || replayed.ID != created.ID || replayed.Version != 1 {
		t.Fatalf("idempotent put = %+v new=%v err=%v", replayed, isNew, err)
	}
	updated, isNew, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindGoal, Key: "target", Content: "Finish calculus and vectors", Sensitivity: memory.SensitivitySensitive}, now.Add(time.Minute))
	if err != nil || isNew || updated.ID != created.ID || updated.Version != 2 {
		t.Fatalf("update memory = %+v new=%v err=%v", updated, isNew, err)
	}
	if _, _, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindNote, Content: "api_key = sk-1234567890"}, now); !errors.Is(err, memory.ErrInvalid) {
		t.Fatalf("secret accepted: %v", err)
	}
	unkeyed, _, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindNote, Content: "first draft"}, now)
	if err != nil {
		t.Fatalf("unkeyed create: %v", err)
	}
	unkeyedUpdated, isNew, err := ms.PutMemory(ctx, memory.Memory{ID: unkeyed.ID, StudentID: owner.ID, Kind: memory.KindNote, Content: "second draft"}, now.Add(time.Second))
	if err != nil || isNew || unkeyedUpdated.ID != unkeyed.ID || unkeyedUpdated.Content != "second draft" {
		t.Fatalf("unkeyed update by id = %+v new=%v err=%v", unkeyedUpdated, isNew, err)
	}
	// Duplicate content of the same kind is forgotten by consolidation.
	if _, _, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindNote, Key: "dup", Content: "See limits chapter"}, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindNote, Key: "dup2", Content: "  see   limits CHAPTER "}, now); err != nil {
		t.Fatal(err)
	}
	forgotten, err := ms.ConsolidateMemories(ctx, owner.ID, now)
	if err != nil || len(forgotten) != 1 {
		t.Fatalf("consolidate = %v err=%v", forgotten, err)
	}
	if again, err := ms.ConsolidateMemories(ctx, owner.ID, now); err != nil || len(again) != 0 {
		t.Fatalf("idempotent consolidate = %v err=%v", again, err)
	}
	if list, err := ms.ListMemories(ctx, owner.ID, false); err != nil || len(list) != 3 {
		t.Fatalf("active list = %d err=%v", len(list), err)
	}
	revs, err := ms.ListMemoryRevisions(ctx, owner.ID, created.ID)
	if err != nil || len(revs) != 2 || revs[0].Version != 2 {
		t.Fatalf("revisions = %+v err=%v", revs, err)
	}
	if foreign, err := ms.GetMemory(ctx, other.ID, created.ID, false); err != nil || foreign != nil {
		t.Fatalf("foreign memory = %+v err=%v", foreign, err)
	}
	forgot, err := ms.ForgetMemory(ctx, owner.ID, created.ID, "learner request", now)
	if err != nil || forgot == nil || !forgot.Forgotten || forgot.Content != "" || forgot.Version != 3 {
		t.Fatalf("forget = %+v err=%v", forgot, err)
	}
	recreated, isNew, err := ms.PutMemory(ctx, memory.Memory{StudentID: owner.ID, Kind: memory.KindGoal, Key: "target", Content: "Start a new goal", Sensitivity: memory.SensitivityNormal}, now.Add(time.Second))
	if err != nil || !isNew || recreated.ID == "" {
		t.Fatalf("recreate forgotten key = %+v new=%v err=%v", recreated, isNew, err)
	}
	if ok, err := ms.DeleteMemory(ctx, owner.ID, recreated.ID); err != nil || !ok {
		t.Fatalf("delete recreated = %v err=%v", ok, err)
	}
	if ok, err := ms.DeleteMemory(ctx, owner.ID, created.ID); err != nil || !ok {
		t.Fatalf("delete = %v err=%v", ok, err)
	}
	if got, err := ms.GetMemory(ctx, owner.ID, created.ID, true); err != nil || got != nil {
		t.Fatalf("deleted memory = %+v err=%v", got, err)
	}
	if err := store.DeleteAccount(owner.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := ms.ListMemories(ctx, owner.ID, true); len(list) != 0 {
		t.Fatalf("cascade left %d memories", len(list))
	}
}

func runPagesStorageLifecycle(t *testing.T, store featureTestStore) {
	t.Helper()
	ctx := context.Background()
	owner, _ := store.CreateStudent("Page Owner")
	other, _ := store.CreateStudent("Page Other")
	ps := store.Pages()
	now := time.Now().UTC().Add(time.Minute)
	p := pages.Page{StudentID: owner.ID, WorkspaceID: "ws", Title: "Limits", Description: "Demo", HTML: "<p>Hello</p>", IdempotencyKey: "page-key-1"}
	created, isNew, err := ps.CreatePage(ctx, p, now)
	if err != nil || !isNew || created.ID == "" || created.Version != 1 {
		t.Fatalf("create page = %+v new=%v err=%v", created, isNew, err)
	}
	replay, isNew, err := ps.CreatePage(ctx, p, now)
	if err != nil || isNew || replay.ID != created.ID {
		t.Fatalf("replay page = %+v new=%v err=%v", replay, isNew, err)
	}
	conflict := p
	conflict.HTML = "<p>Different</p>"
	conflict.ID = ""
	if _, _, err := ps.CreatePage(ctx, conflict, now); !errors.Is(err, pages.ErrConflict) {
		t.Fatalf("conflict err=%v", err)
	}
	if _, _, err := ps.CreatePage(ctx, pages.Page{StudentID: owner.ID, Title: "Bad", HTML: `<script src="x.js"></script>`}, now); err == nil {
		t.Fatal("unsafe html accepted")
	}
	got, err := ps.GetPage(ctx, other.ID, created.ID)
	if err != nil || got != nil {
		t.Fatalf("foreign get = %+v err=%v", got, err)
	}
	if list, err := ps.ListPages(ctx, owner.ID, "ws"); err != nil || len(list) != 1 || list[0].HTML != "" {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	updated, err := ps.UpdatePage(ctx, owner.ID, created.ID, "Limits v2", "Updated", "<p>Hello again</p>", now.Add(time.Minute))
	if err != nil || updated.Version != 2 || updated.HTML != "<p>Hello again</p>" {
		t.Fatalf("update = %+v err=%v", updated, err)
	}
	if ok, err := ps.DeletePage(ctx, owner.ID, created.ID); err != nil || !ok {
		t.Fatalf("delete = %v err=%v", ok, err)
	}
	if ok, err := ps.DeletePage(ctx, other.ID, created.ID); err != nil || ok {
		t.Fatalf("foreign delete = %v err=%v", ok, err)
	}
	if err := store.DeleteAccount(owner.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := ps.ListPages(ctx, owner.ID, ""); len(list) != 0 {
		t.Fatalf("cascade left %d pages", len(list))
	}
}

func runExportsStorageLifecycle(t *testing.T, store featureTestStore) {
	t.Helper()
	ctx := context.Background()
	owner, _ := store.CreateStudent("Export Owner")
	other, _ := store.CreateStudent("Export Other")
	es := store.DataExports()
	now := time.Now().UTC().Add(time.Minute)
	e := exports.Export{StudentID: owner.ID, Kind: exports.KindStudyReport, Format: exports.FormatJSON, IdempotencyKey: "export-key-1"}
	created, isNew, err := es.CreateExport(ctx, e, now)
	if err != nil || !isNew || created.Status != exports.StatusQueued || created.ID == "" {
		t.Fatalf("create export = %+v new=%v err=%v", created, isNew, err)
	}
	replay, isNew, err := es.CreateExport(ctx, e, now)
	if err != nil || isNew || replay.ID != created.ID {
		t.Fatalf("replay export = %+v new=%v err=%v", replay, isNew, err)
	}
	conflict := e
	conflict.Kind = exports.KindTranscriptCSV
	conflict.Format = exports.FormatCSV
	if _, _, err := es.CreateExport(ctx, conflict, now); !errors.Is(err, exports.ErrConflict) {
		t.Fatalf("conflict err=%v", err)
	}
	if err := es.AttachExportJob(ctx, owner.ID, created.ID, "job-1"); err != nil {
		t.Fatal(err)
	}
	ready, err := es.MarkExportReady(ctx, owner.ID, created.ID, []byte(`{"ok":true}`), "study.json", "application/json", now.Add(time.Hour), now)
	if err != nil || ready.Status != exports.StatusReady || ready.ByteSize != 11 {
		t.Fatalf("ready = %+v err=%v", ready, err)
	}
	if foreign, err := es.GetExport(ctx, other.ID, created.ID, true); err != nil || foreign != nil {
		t.Fatalf("foreign export = %+v err=%v", foreign, err)
	}
	if expired, err := es.ExpireExports(ctx, now.Add(2*time.Hour)); err != nil || expired != 1 {
		t.Fatalf("expire = %d err=%v", expired, err)
	}
	got, err := es.GetExport(ctx, owner.ID, created.ID, true)
	if err != nil || got.Status != exports.StatusExpired || len(got.Payload) != 0 || got.ByteSize != 0 || got.SHA256 != "" {
		t.Fatalf("expired export = %+v err=%v", got, err)
	}
	if list, err := es.ListExports(ctx, owner.ID); err != nil || len(list) != 1 || len(list[0].Payload) != 0 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	if ok, err := es.DeleteExport(ctx, owner.ID, created.ID); err != nil || !ok {
		t.Fatalf("delete = %v err=%v", ok, err)
	}
	e2 := exports.Export{StudentID: owner.ID, Kind: exports.KindStudyReport, Format: exports.FormatJSON, IdempotencyKey: "export-key-2"}
	created2, _, err := es.CreateExport(ctx, e2, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteAccount(owner.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := es.GetExport(ctx, owner.ID, created2.ID, false); got != nil {
		t.Fatalf("cascade left export: %+v", got)
	}
}

func TestFeatureStoresSQLite(t *testing.T) {
	store := newSQLiteStore(t)
	t.Run("memory", func(t *testing.T) { runMemoryStorageLifecycle(t, store) })
	t.Run("pages", func(t *testing.T) { runPagesStorageLifecycle(t, store) })
	t.Run("exports", func(t *testing.T) { runExportsStorageLifecycle(t, store) })
}

func TestFeatureStoresPostgres(t *testing.T) {
	store := newPostgresStore(t)
	runMemoryStorageLifecycle(t, store)
	runPagesStorageLifecycle(t, store)
	runExportsStorageLifecycle(t, store)
}

func TestFeatureStoreInterfaces(t *testing.T) {
	var store interface {
		Memories() MemoryStore
		Pages() LearningPageStore
		DataExports() DataExportStore
	} = &SQLiteStore{}
	_ = store
}
