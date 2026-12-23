package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ambanistrasi/src/config"
	"ambanistrasi/src/container"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/middleware"
	"ambanistrasi/src/models"
	"ambanistrasi/src/routes"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type testApp struct {
	router *gin.Engine
	jwt    *helper.JWTManager
}

func newTestApp() *testApp {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWT: config.JWT{
			Secret:     "test-secret-yang-panjangnya-cukup-32-char",
			Issuer:     "ambanistrasi",
			AccessTTL:  time.Minute,
			RefreshTTL: time.Hour,
		},
	}

	manager := helper.NewJWTManager(cfg.JWT)
	c := container.New(cfg, nil, nil)

	app := gin.New()
	app.Use(middleware.Recovery(), middleware.ErrorHandler())
	routes.Register(app, c, middleware.NewAuthMiddleware(manager))

	return &testApp{router: app, jwt: manager}
}

type apiResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors"`
}

func doRequest(t *testing.T, app *testApp, method, path, body, token string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	app.router.ServeHTTP(rec, req)

	return rec
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) apiResponse {
	t.Helper()

	var res apiResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("response bukan JSON valid: %v, body: %s", err, rec.Body.String())
	}

	return res
}

func TestHealthEndpoint(t *testing.T) {
	app := newTestApp()
	rec := doRequest(t, app, http.MethodGet, "/health", "", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); !res.Success {
		t.Fatalf("expected success=true, body: %s", rec.Body.String())
	}
}

func TestProtectedEndpointWithoutToken(t *testing.T) {
	app := newTestApp()
	rec := doRequest(t, app, http.MethodGet, "/api/users", "", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); res.Success {
		t.Fatalf("expected success=false, body: %s", rec.Body.String())
	}
}

func TestProfileEndpointWithoutToken(t *testing.T) {
	app := newTestApp()
	rec := doRequest(t, app, http.MethodGet, "/api/profile", "", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); res.Success {
		t.Fatalf("expected success=false, body: %s", rec.Body.String())
	}
}

func TestUserManagementRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodGet, "/api/users", "", pair.AccessToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); res.Success {
		t.Fatalf("expected success=false, body: %s", rec.Body.String())
	}
}

func TestLoginValidationError(t *testing.T) {
	app := newTestApp()
	rec := doRequest(t, app, http.MethodPost, "/api/auth/login", `{"email":"bukan-email"}`, "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}

	res := decodeResponse(t, rec)
	if res.Success || res.Errors["email"] == "" || res.Errors["password"] == "" {
		t.Fatalf("expected validation errors untuk email & password, body: %s", rec.Body.String())
	}
}

func TestSubjectManagementRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodPost, "/api/subjects", `{}`, pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); res.Success {
		t.Fatalf("expected success=false, body: %s", rec.Body.String())
	}
}

func TestAcademicYearManagementRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodPost, "/api/academic-years", `{}`, pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}

	if res := decodeResponse(t, rec); res.Success {
		t.Fatalf("expected success=false, body: %s", rec.Body.String())
	}
}

func TestAssignmentWriteRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodPost, "/api/assignments", `{}`, pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSupervisionFinalizeRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleSupervisor))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodPatch, "/api/supervisions/"+uuid.NewString()+"/finalize", `{}`, pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestReportRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodGet, "/api/reports/administrations", "", pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRubricWriteRequiresAdmin(t *testing.T) {
	app := newTestApp()

	pair, err := app.jwt.GenerateTokenPair(uuid.New(), string(models.RoleGuru))
	if err != nil {
		t.Fatalf("gagal membuat token: %v", err)
	}

	rec := doRequest(t, app, http.MethodPost, "/api/rubrics", `{}`, pair.AccessToken)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
}
