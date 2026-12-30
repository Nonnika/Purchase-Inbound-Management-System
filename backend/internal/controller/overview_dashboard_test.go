package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nonnika/pims/internal/database/dao"
	"github.com/nonnika/pims/internal/database/model"
	"github.com/nonnika/pims/internal/jwt"
	"github.com/nonnika/pims/internal/middleware"
)

func TestOverviewDashboardRoutePermissionsAndValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtMgr := jwt.NewJwtManager([]byte("test-secret-with-at-least-32-bytes"))
	adminToken, err := jwtMgr.GenerateToken(1, "admin", model.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateToken(admin) error = %v", err)
	}
	applicantToken, err := jwtMgr.GenerateToken(5, "applicant", model.RoleApplicant)
	if err != nil {
		t.Fatalf("GenerateToken(applicant) error = %v", err)
	}

	router := gin.New()
	api := router.Group("/api")
	auth := api.Group("")
	auth.Use(middleware.Auth(jwtMgr))
	NewOverviewController(&dao.OverviewDao{}).RegisterAuthRouter(auth)

	tests := []struct {
		name       string
		path       string
		token      string
		wantStatus int
	}{
		{name: "missing token", path: "/api/overview/dashboard", token: "", wantStatus: http.StatusUnauthorized},
		{name: "applicant forbidden", path: "/api/overview/dashboard", token: applicantToken, wantStatus: http.StatusForbidden},
		{name: "invalid days", path: "/api/overview/dashboard?days=0", token: adminToken, wantStatus: http.StatusBadRequest},
		{name: "non numeric days", path: "/api/overview/dashboard?days=abc", token: adminToken, wantStatus: http.StatusBadRequest},
		{name: "invalid limit", path: "/api/overview/dashboard?limit=0", token: adminToken, wantStatus: http.StatusBadRequest},
		{name: "limit too large", path: "/api/overview/dashboard?limit=51", token: adminToken, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.token != "" {
				request.Header.Set("Authorization", "Bearer "+tt.token)
			}
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status code = %d, want %d, body = %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
		})
	}
}
