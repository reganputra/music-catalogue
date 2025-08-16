package users

import (
	"music-catalogue/internal/configs"
	"music-catalogue/internal/models/users"
	"testing"

	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

func TestService_SignUp(t *testing.T) {

	ctrlMock := gomock.NewController(t)
	defer ctrlMock.Finish()

	mockRepo := NewMockrepository(ctrlMock)

	type args struct {
		request users.SignUpRequest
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
				request: users.SignUpRequest{
					Email:    "test@gmail.com",
					Username: "testusername",
					Password: "testpassword",
				},
			},
			wantErr: false,
			mockFn: func(a args) {
				mockRepo.EXPECT().GetUser(a.request.Email, a.request.Username, uint(0)).
					Return(nil, gorm.ErrRecordNotFound)
				mockRepo.EXPECT().CreateUser(gomock.Any()).Return(nil)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn(tt.args)
			s := &Service{
				cfg:      &configs.Config{},
				userRepo: mockRepo,
			}
			if err := s.SignUp(tt.args.request); (err != nil) != tt.wantErr {
				t.Errorf("SignUp() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
