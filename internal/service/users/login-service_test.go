package users

import (
	"music-catalogue/internal/configs"
	"music-catalogue/internal/models/users"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func TestService_Login(t *testing.T) {

	ctrlMock := gomock.NewController(t)
	defer ctrlMock.Finish()
	mockRepo := NewMockrepository(ctrlMock)

	type args struct {
		req users.LoginRequest
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
		mockFn  func(a args)
	}{
		{
			name: "success",
			args: args{
				req: users.LoginRequest{
					Email:    "test@gmail.com",
					Password: "testpassword",
				},
			},
			wantErr: false,
			mockFn: func(a args) {
				mockRepo.EXPECT().GetUser(a.req.Email, "", uint(0)).
					Return(&users.User{
						Model: gorm.Model{
							ID: 1,
						},
						Email:    "test@gmail.com",
						Password: "$2a$10$Qmj1A1p96AmBO7EVMRJl3.kv/GUi/cnF0ebecwSXmXYJzxDmnlyEW",
						Username: "reganputra",
					}, nil)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn(tt.args)
			s := &Service{
				cfg: &configs.Config{
					Service: configs.Service{
						SecretJWT: "testsecret",
					},
				},
				userRepo: mockRepo,
			}
			got, err := s.Login(tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				assert.NotEmpty(t, got)
			} else {
				assert.Empty(t, got)
			}
		})
	}
}
