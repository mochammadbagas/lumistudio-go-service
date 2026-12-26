package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
	"github.com/mochammadbagas/lumistudio-go-service/internal/handlers"
	"github.com/mochammadbagas/lumistudio-go-service/internal/middleware"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/routes"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type stubLandingRepo struct {
	data map[string]models.LandingSectionRecord
}

func (s *stubLandingRepo) GetByKey(_ context.Context, key string) (*models.LandingSectionRecord, error) {
	rec, ok := s.data[key]
	if !ok {
		return nil, repository.ErrLandingSectionNotFound
	}
	cp := rec
	cp.SectionValue = append(json.RawMessage(nil), rec.SectionValue...)
	return &cp, nil
}

func (s *stubLandingRepo) List(_ context.Context) ([]models.LandingSectionRecord, error) {
	out := make([]models.LandingSectionRecord, 0, len(s.data))
	for _, r := range s.data {
		out = append(out, r)
	}
	return out, nil
}

func (s *stubLandingRepo) Upsert(_ context.Context, rec *models.LandingSectionRecord) error {
	cp := *rec
	cp.SectionValue = append(json.RawMessage(nil), rec.SectionValue...)
	s.data[rec.SectionKey] = cp
	return nil
}

type stubStorage struct {
	uploadCount int
	uploaded    []string
	deleted     []string
}

func (s *stubStorage) Upload(_ context.Context, _ io.Reader, filename string, _ string) (string, error) {
	// Mirror real localStorage / s3Storage filepath.Base flattening behavior
	cleanName := filepath.Base(filename)
	s.uploadCount++
	s.uploaded = append(s.uploaded, cleanName)
	return "https://media.lumistd.com/" + cleanName, nil
}

func (s *stubStorage) Delete(_ context.Context, fileURL string) error {
	s.deleted = append(s.deleted, fileURL)
	return nil
}

func withChiParam(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func withAdminUser(r *http.Request, userID string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), middleware.UserIDContextKey, userID))
}

func newMultipartRequest(t *testing.T, url, fieldName, fileName string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, fileName)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("Write: %v", err)
	}
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return withAdminUser(req, "01ADMIN0000000000000000001")
}

var validPNGBytes = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
var validGIFBytes = []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\xff\xff\xff\x00\x00\x00!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")

func TestAdminLandingHandler_SectionsAndUploads(t *testing.T) {
	repo := &stubLandingRepo{data: make(map[string]models.LandingSectionRecord)}
	svc := service.NewLandingSectionService(repo)
	store := &stubStorage{}
	h := handlers.NewAdminLandingHandler(svc, store)

	// 1. ListSections
	rec := httptest.NewRecorder()
	h.ListSections(rec, httptest.NewRequest(http.MethodGet, "/api/v1/admin/landing/sections", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ListSections expected 200, got %d", rec.Code)
	}

	// 2. GetSection unknown key -> 404
	rec = httptest.NewRecorder()
	h.GetSection(rec, withChiParam(httptest.NewRequest(http.MethodGet, "/api/v1/admin/landing/sections/unknown", nil), "key", "unknown"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GetSection unknown expected 404, got %d", rec.Code)
	}

	// 3. UpdateSection valid numbers_section -> 200
	body := strings.NewReader(`{"value":{"eyebrow":"Numbers","title":"Craft","items":[{"key":"projects","figure":"675","suffix":"+","label":"Projects","sublabel":"Shipped"}],"ambientImages":[{"slot":"1","alt":"One"},{"slot":"2","alt":"Two"}]}}`)
	req := withAdminUser(withChiParam(httptest.NewRequest(http.MethodPut, "/api/v1/admin/landing/sections/numbers_section", body), "key", "numbers_section"), "01ADMIN0000000000000000001")
	rec = httptest.NewRecorder()
	h.UpdateSection(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateSection expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. UploadHeroMascot valid PNG magic bytes -> 200 (must NOT delete shared default seed URL)
	rec = httptest.NewRecorder()
	h.UploadHeroMascot(rec, newMultipartRequest(t, "/api/v1/admin/landing/hero/mascot", "file", "mascot.png", validPNGBytes))
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadHeroMascot expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var uploadResp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &uploadResp); err != nil || uploadResp["mascotImageUrl"] == "" {
		t.Fatalf("expected mascotImageUrl in response, got %s", rec.Body.String())
	}
	firstHeroURL := uploadResp["mascotImageUrl"]
	if !strings.Contains(firstHeroURL, "/landing_hero_mascot_") {
		t.Fatalf("expected flat landing_hero_mascot_ prefix preserved after filepath.Base, got %q", firstHeroURL)
	}
	if len(store.deleted) != 0 {
		t.Fatalf("expected shared seed 01M9R91HDSK3B7AJPYEGXE2JA8.webp NOT deleted, got deleted=%v", store.deleted)
	}

	// 5. Second UploadHeroMascot replaces firstHeroURL and deletes ONLY landing_hero_mascot_<ULID1>.png
	rec = httptest.NewRecorder()
	h.UploadHeroMascot(rec, newMultipartRequest(t, "/api/v1/admin/landing/hero/mascot", "file", "mascot2.png", validPNGBytes))
	if rec.Code != http.StatusOK {
		t.Fatalf("2nd UploadHeroMascot expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.deleted) != 1 || store.deleted[0] != firstHeroURL {
		t.Fatalf("expected first owned hero asset %q deleted, got %v", firstHeroURL, store.deleted)
	}

	// 6. UploadHeroMascot spoofed file & cross-extension magic bytes (.png with GIF89a) -> 400 INVALID_MIME
	for _, tc := range []struct {
		name    string
		file    string
		content []byte
	}{
		{"plain text as png", "fake.png", []byte("not-a-png")},
		{"gif magic bytes with png extension", "mascot.png", validGIFBytes},
	} {
		rec = httptest.NewRecorder()
		h.UploadHeroMascot(rec, newMultipartRequest(t, "/api/v1/admin/landing/hero/mascot", "file", tc.file, tc.content))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_MIME") {
			t.Fatalf("%s: expected 400 INVALID_MIME, got %d: %s", tc.name, rec.Code, rec.Body.String())
		}
	}

	// Matching .gif extension with GIF89a header succeeds -> 200
	rec = httptest.NewRecorder()
	h.UploadAboutMascot(rec, newMultipartRequest(t, "/api/v1/admin/landing/about/mascot", "file", "anim.gif", validGIFBytes))
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadAboutMascot valid .gif expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 7. UploadDeckFile valid PDF -> 200
	rec = httptest.NewRecorder()
	h.UploadDeckFile(rec, newMultipartRequest(t, "/api/v1/admin/landing/deck/file", "file", "deck.pdf", []byte("%PDF-1.7\n...")))
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadDeckFile expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 8. UploadServiceCardImage & DeleteServiceCardImage -> 200
	reqSvcImg := withChiParam(newMultipartRequest(t, "/api/v1/admin/landing/services/cards/social-media-management/image", "file", "svc.png", validPNGBytes), "key", "social-media-management")
	rec = httptest.NewRecorder()
	h.UploadServiceCardImage(rec, reqSvcImg)
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadServiceCardImage expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	reqSvcDel := withAdminUser(withChiParam(httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/services/cards/social-media-management/image", nil), "key", "social-media-management"), "01ADMIN")
	rec = httptest.NewRecorder()
	h.DeleteServiceCardImage(rec, reqSvcDel)
	if rec.Code != http.StatusOK {
		t.Fatalf("DeleteServiceCardImage expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 9. UploadClientBrandLogo & DeleteClientBrandLogo -> 200
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("groupKey", "food-beverage")
	rctx.URLParams.Add("brandKey", "kopi-nala")
	reqClientLogo := newMultipartRequest(t, "/api/v1/admin/landing/clients/groups/food-beverage/brands/kopi-nala/logo", "file", "logo.png", validPNGBytes)
	reqClientLogo = reqClientLogo.WithContext(context.WithValue(reqClientLogo.Context(), chi.RouteCtxKey, rctx))
	rec = httptest.NewRecorder()
	h.UploadClientBrandLogo(rec, reqClientLogo)
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadClientBrandLogo expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	reqClientDel := withAdminUser(httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/clients/groups/food-beverage/brands/kopi-nala/logo", nil), "01ADMIN")
	reqClientDel = reqClientDel.WithContext(context.WithValue(reqClientDel.Context(), chi.RouteCtxKey, rctx))
	rec = httptest.NewRecorder()
	h.DeleteClientBrandLogo(rec, reqClientDel)
	if rec.Code != http.StatusOK {
		t.Fatalf("DeleteClientBrandLogo expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminLandingHandler_DeleteGuardProtectsNonOwnedAndOtherModuleAssets(t *testing.T) {
	repo := &stubLandingRepo{data: make(map[string]models.LandingSectionRecord)}
	// Simulate legacy/alien asset URL stored in DB (e.g., settings logo or shared seed)
	repo.data[models.LandingSectionHero] = models.LandingSectionRecord{
		ID:         utils.NewULID(),
		SectionKey: models.LandingSectionHero,
		SectionValue: json.RawMessage(`{
			"eyebrow":"E","headlinePrefix":"P","headlineHighlight":"H","headlineSuffix":"S",
			"subtitle":"Sub","primaryCtaLabel":"C1","secondaryCtaLabel":"C2",
			"mascotImageUrl":"/uploads/logo_01TEST.png","mascotAlt":"Alt"
		}`),
	}
	svc := service.NewLandingSectionService(repo)
	store := &stubStorage{}
	h := handlers.NewAdminLandingHandler(svc, store)

	// Deleting hero mascot must clear DB URL to null without deleting /uploads/logo_01TEST.png
	rec := httptest.NewRecorder()
	h.DeleteHeroMascot(rec, withAdminUser(httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/hero/mascot", nil), "01ADMIN"))
	if rec.Code != http.StatusOK {
		t.Fatalf("DeleteHeroMascot expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.deleted) != 0 {
		t.Fatalf("expected non-owned /uploads/logo_01TEST.png NOT deleted, got %v", store.deleted)
	}

	// Upload owned credential logo at index 0, then remove credential[0] via PUT founder_profile -> owned orphan deleted, seed logos untouched
	reqLogo := withChiParam(newMultipartRequest(t, "/api/v1/admin/landing/founder/credentials/0/logo", "file", "cred.png", validPNGBytes), "index", "0")
	rec = httptest.NewRecorder()
	h.UploadCredentialLogo(rec, reqLogo)
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadCredentialLogo(0) expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var credResp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &credResp)
	ownedCredURL, _ := credResp["logoUrl"].(string)
	if !strings.Contains(ownedCredURL, "/landing_credential_") {
		t.Fatalf("expected landing_credential_ prefix, got %q", ownedCredURL)
	}

	putFounder := strings.NewReader(`{
		"value": {
			"name": "Milzam Ghazian Alhazmi",
			"role": "Founder",
			"location": "Jakarta",
			"quotePrefix": "We turn",
			"quoteHighlight": "ideas",
			"quoteSuffix": "into stories",
			"bioPrimary": "Bio",
			"bioSecondary": "",
			"credentials": []
		}
	}`)
	rec = httptest.NewRecorder()
	h.UpdateSection(rec, withAdminUser(withChiParam(httptest.NewRequest(http.MethodPut, "/api/v1/admin/landing/sections/founder_profile", putFounder), "key", "founder_profile"), "01ADMIN"))
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateSection founder_profile expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.deleted) != 1 || store.deleted[0] != ownedCredURL {
		t.Fatalf("expected ONLY owned orphan credential logo %q deleted (and seed Unsplash URLs skipped), got %v", ownedCredURL, store.deleted)
	}
}

func TestAdminLandingHandler_Deck25MiBHeadroomAnd413AndPreCheck(t *testing.T) {
	repo := &stubLandingRepo{data: make(map[string]models.LandingSectionRecord)}
	svc := service.NewLandingSectionService(repo)
	store := &stubStorage{}
	h := handlers.NewAdminLandingHandler(svc, store)

	// 1. Exact 25 MiB PDF inside multipart framing succeeds -> 200 OK
	exact25MiB := make([]byte, 25<<20)
	copy(exact25MiB, []byte("%PDF-1.7\n"))
	rec := httptest.NewRecorder()
	h.UploadDeckFile(rec, newMultipartRequest(t, "/api/v1/admin/landing/deck/file", "file", "studio-deck.pdf", exact25MiB))
	if rec.Code != http.StatusOK {
		t.Fatalf("UploadDeckFile exact 25 MiB expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. (25 MiB + 1 byte) PDF returns 413 FILE_TOO_LARGE
	over25MiB := make([]byte, (25<<20)+1)
	copy(over25MiB, []byte("%PDF-1.7\n"))
	rec = httptest.NewRecorder()
	h.UploadDeckFile(rec, newMultipartRequest(t, "/api/v1/admin/landing/deck/file", "file", "too-big.pdf", over25MiB))
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "FILE_TOO_LARGE") {
		t.Fatalf("UploadDeckFile 25MiB+1 expected 413 FILE_TOO_LARGE, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Corrupt multipart body returns 400 INVALID_MULTIPART
	badReq := withAdminUser(httptest.NewRequest(http.MethodPost, "/api/v1/admin/landing/deck/file", strings.NewReader("not-multipart")), "01ADMIN")
	badReq.Header.Set("Content-Type", "multipart/form-data; boundary=missing")
	rec = httptest.NewRecorder()
	h.UploadDeckFile(rec, badReq)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_MULTIPART") {
		t.Fatalf("corrupt multipart expected 400 INVALID_MULTIPART, got %d: %s", rec.Code, rec.Body.String())
	}

	// 4. REM-OPT-002: Out-of-range credential index 99 fails pre-check BEFORE storage.Upload
	beforeUploads := store.uploadCount
	req99 := withChiParam(newMultipartRequest(t, "/api/v1/admin/landing/founder/credentials/99/logo", "file", "logo.png", validPNGBytes), "index", "99")
	rec = httptest.NewRecorder()
	h.UploadCredentialLogo(rec, req99)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_CREDENTIAL_INDEX") {
		t.Fatalf("UploadCredentialLogo(99) expected 400 INVALID_CREDENTIAL_INDEX, got %d: %s", rec.Code, rec.Body.String())
	}
	if store.uploadCount != beforeUploads {
		t.Fatalf("expected storage.Upload not called on invalid index 99, uploadCount changed from %d to %d", beforeUploads, store.uploadCount)
	}

	// 5. REM-OPT-001: UpdateSection > 1 MiB JSON -> 413 PAYLOAD_TOO_LARGE, and missing adminUserID -> 401 UNAUTHORIZED
	hugeJSON := `{"value":{"eyebrow":"` + strings.Repeat("A", (1<<20)+100) + `","title":"T"}}`
	rec = httptest.NewRecorder()
	h.UpdateSection(rec, withAdminUser(withChiParam(httptest.NewRequest(http.MethodPut, "/api/v1/admin/landing/sections/numbers_section", strings.NewReader(hugeJSON)), "key", "numbers_section"), "01ADMIN"))
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "PAYLOAD_TOO_LARGE") {
		t.Fatalf("UpdateSection >1MiB expected 413 PAYLOAD_TOO_LARGE, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.UpdateSection(rec, withChiParam(httptest.NewRequest(http.MethodPut, "/api/v1/admin/landing/sections/numbers_section", strings.NewReader(`{"value":{"eyebrow":"E","title":"T"}}`)), "key", "numbers_section"))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("UpdateSection without user context expected 401, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAdminLandingRoutes_All15EndpointsRBAC(t *testing.T) {
	landingRepo := &stubLandingRepo{data: make(map[string]models.LandingSectionRecord)}
	landingSvc := service.NewLandingSectionService(landingRepo)
	store := &stubStorage{}
	adminLandingHandler := handlers.NewAdminLandingHandler(landingSvc, store)

	userRepo := newTestUserRepo()
	readerID := utils.NewULID()
	_ = userRepo.Create(context.Background(), &models.User{
		ID:       readerID,
		Username: "landing_reader",
		Email:    "landing_reader@test.com",
		Role:     models.RoleAdmin,
		Status:   models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), readerID, models.RoleAdmin)
	userRepo.userPerms[readerID] = []string{"landing.read"}

	managerID := utils.NewULID()
	_ = userRepo.Create(context.Background(), &models.User{
		ID:       managerID,
		Username: "landing_manager",
		Email:    "landing_manager@test.com",
		Role:     models.RoleAdmin,
		Status:   models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), managerID, models.RoleAdmin)
	userRepo.userPerms[managerID] = []string{"landing.read", "landing.manage"}

	cfg := &config.Config{
		JWTSecret:      "test-secret-key-at-least-32-characters-long",
		JWTAccessTTL:   15 * time.Minute,
		UploadDir:      t.TempDir(),
		AllowedOrigins: []string{"http://localhost:3000"},
	}

	router := routes.Setup(
		cfg,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil,
		adminLandingHandler,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		userRepo,
	)

	readerToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, readerID, "landing_reader", "landing_reader@test.com", models.RoleAdmin, models.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccessToken reader: %v", err)
	}
	managerToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, managerID, "landing_manager", "landing_manager@test.com", models.RoleAdmin, models.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccessToken manager: %v", err)
	}

	makeImageReq := func(path string) *http.Request {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "asset.png")
		_, _ = fw.Write(validPNGBytes)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, path, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return req
	}

	makePDFReq := func(path string) *http.Request {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "deck.pdf")
		_, _ = fw.Write([]byte("%PDF-1.7\n..."))
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, path, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return req
	}

	endpoints := []struct {
		name           string
		buildReq       func() *http.Request
		needsManage    bool
		expectedStatus int
	}{
		{
			name: "1 GET /landing/sections",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/v1/admin/landing/sections", nil)
			},
			needsManage:    false,
			expectedStatus: http.StatusOK,
		},
		{
			name: "2 GET /landing/sections/{key}",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/v1/admin/landing/sections/hero", nil)
			},
			needsManage:    false,
			expectedStatus: http.StatusOK,
		},
		{
			name: "3 PUT /landing/sections/{key}",
			buildReq: func() *http.Request {
				req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/landing/sections/numbers_section", strings.NewReader(`{"value":{"eyebrow":"Numbers","title":"Craft","items":[{"key":"projects","figure":"675","suffix":"+","label":"Projects","sublabel":"Shipped"}],"ambientImages":[{"slot":"1","alt":"One"},{"slot":"2","alt":"Two"}]}}`))
				req.Header.Set("Content-Type", "application/json")
				return req
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "4 POST /landing/hero/mascot",
			buildReq:       func() *http.Request { return makeImageReq("/api/v1/admin/landing/hero/mascot") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "5 DELETE /landing/hero/mascot",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/hero/mascot", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "6 POST /landing/about/mascot",
			buildReq:       func() *http.Request { return makeImageReq("/api/v1/admin/landing/about/mascot") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "7 DELETE /landing/about/mascot",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/about/mascot", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "8 POST /landing/founder/photo",
			buildReq:       func() *http.Request { return makeImageReq("/api/v1/admin/landing/founder/photo") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "9 DELETE /landing/founder/photo",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/founder/photo", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "10 POST /landing/founder/credentials/{index}/logo",
			buildReq:       func() *http.Request { return makeImageReq("/api/v1/admin/landing/founder/credentials/0/logo") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "11 DELETE /landing/founder/credentials/{index}/logo",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/founder/credentials/0/logo", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "12 POST /landing/ambient/{slot}",
			buildReq:       func() *http.Request { return makeImageReq("/api/v1/admin/landing/ambient/1") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "13 DELETE /landing/ambient/{slot}",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/ambient/1", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "14 POST /landing/services/cards/{key}/image",
			buildReq: func() *http.Request {
				return makeImageReq("/api/v1/admin/landing/services/cards/social-media-management/image")
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "15 DELETE /landing/services/cards/{key}/image",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/services/cards/social-media-management/image", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "16 POST /landing/clients/groups/{groupKey}/brands/{brandKey}/logo",
			buildReq: func() *http.Request {
				return makeImageReq("/api/v1/admin/landing/clients/groups/food-beverage/brands/kopi-nala/logo")
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "17 DELETE /landing/clients/groups/{groupKey}/brands/{brandKey}/logo",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/clients/groups/food-beverage/brands/kopi-nala/logo", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "18 POST /landing/deck/file",
			buildReq:       func() *http.Request { return makePDFReq("/api/v1/admin/landing/deck/file") },
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
		{
			name: "19 DELETE /landing/deck/file",
			buildReq: func() *http.Request {
				return httptest.NewRequest(http.MethodDelete, "/api/v1/admin/landing/deck/file", nil)
			},
			needsManage:    true,
			expectedStatus: http.StatusOK,
		},
	}

	if len(endpoints) != 19 {
		t.Fatalf("expected 19 endpoints under test, got %d", len(endpoints))
	}

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			// A. Anonymous -> 401
			reqAnon := ep.buildReq()
			recAnon := httptest.NewRecorder()
			router.ServeHTTP(recAnon, reqAnon)
			if recAnon.Code != http.StatusUnauthorized {
				t.Fatalf("anonymous expected 401, got %d: %s", recAnon.Code, recAnon.Body.String())
			}

			// B. User with only landing.read -> 200 on GET, 403 on PUT/POST/DELETE
			reqReader := ep.buildReq()
			reqReader.Header.Set("Authorization", "Bearer "+readerToken)
			recReader := httptest.NewRecorder()
			router.ServeHTTP(recReader, reqReader)
			wantReaderStatus := ep.expectedStatus
			if ep.needsManage {
				wantReaderStatus = http.StatusForbidden
			}
			if recReader.Code != wantReaderStatus {
				t.Fatalf("landing.read user expected %d, got %d: %s", wantReaderStatus, recReader.Code, recReader.Body.String())
			}

			// C. User with landing.read + landing.manage -> 200
			reqManager := ep.buildReq()
			reqManager.Header.Set("Authorization", "Bearer "+managerToken)
			recManager := httptest.NewRecorder()
			router.ServeHTTP(recManager, reqManager)
			if recManager.Code != ep.expectedStatus {
				t.Fatalf("landing.manage user expected %d, got %d: %s", ep.expectedStatus, recManager.Code, recManager.Body.String())
			}
		})
	}
}
