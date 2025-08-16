package users

import (
	"bytes"
	"encoding/json"
	"errors"
	"music-catalogue/internal/models/users"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandler_Login(t *testing.T) {

	ctrlMock := gomock.NewController(t)
	defer ctrlMock.Finish()

	mockService := NewMockservice(ctrlMock)

	tests := []struct {
		name               string
		mockFn             func()
		expectedStatusCode int
		requestBody        interface{}
		expectError        bool
	}{
		{
			name: "success",
			mockFn: func() {
				mockService.EXPECT().Login(users.LoginRequest{
					Email:    "test@gmail.com",
					Password: "testpassword",
				}).Return("mock-jwt-token", nil)
			},
			expectedStatusCode: http.StatusOK,
			requestBody: users.LoginRequest{
				Email:    "test@gmail.com",
				Password: "testpassword",
			},
			expectError: false,
		},
		{
			name: "invalid_json",
			mockFn: func() {
				// No mock expectation needed for JSON binding error
			},
			expectedStatusCode: http.StatusBadRequest,
			requestBody:        "invalid json",
			expectError:        true,
		},
		{
			name: "service_error",
			mockFn: func() {
				mockService.EXPECT().Login(users.LoginRequest{
					Email:    "test@gmail.com",
					Password: "wrongpassword",
				}).Return("", errors.New("invalid password"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			requestBody: users.LoginRequest{
				Email:    "test@gmail.com",
				Password: "wrongpassword",
			},
			expectError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			h := &Handler{
				userService: mockService,
			}

			gin.SetMode(gin.TestMode)
			router := gin.New()
			router.POST("/users/login", h.Login)

			w := httptest.NewRecorder()

			var body *bytes.Reader
			if tt.requestBody == "invalid json" {
				body = bytes.NewReader([]byte("invalid json"))
			} else {
				val, err := json.Marshal(tt.requestBody)
				assert.NoError(t, err)
				body = bytes.NewReader(val)
			}

			req, err := http.NewRequest("POST", "/users/login", body)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatusCode, w.Code)

			if !tt.expectError {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, "Login successful", response["message"])
				assert.NotNil(t, response["token"])
			}
		})
	}
}
