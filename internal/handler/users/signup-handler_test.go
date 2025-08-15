package users

import (
	"bytes"
	"encoding/json"
	"music-catalogue/internal/models/users"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandler_SignUp(t *testing.T) {

	ctrlMock := gomock.NewController(t)
	defer ctrlMock.Finish()

	mockService := NewMockservice(ctrlMock)

	tests := []struct {
		name               string
		mockFn             func()
		expectedStatusCode int
	}{
		{
			name: "success",
			mockFn: func() {
				mockService.EXPECT().SignUp(users.SignUpRequest{
					Email:    "test@gmail.com",
					Username: "testusername",
					Password: "testpassword",
				}).Return(nil)
			},
			expectedStatusCode: http.StatusOK,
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
			router.POST("/users/register", h.SignUp)

			w := httptest.NewRecorder()

			model := users.SignUpRequest{
				Email:    "test@gmail.com",
				Username: "testusername",
				Password: "testpassword",
			}
			val, err := json.Marshal(model)
			assert.NoError(t, err)
			body := bytes.NewReader(val)
			req, err := http.NewRequest("POST", "/users/register", body)
			assert.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			router.ServeHTTP(w, req)
			assert.Equal(t, tt.expectedStatusCode, w.Code)
		})
	}
}
