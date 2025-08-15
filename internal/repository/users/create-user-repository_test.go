package users

import (
	"music-catalogue/internal/models/users"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestRepository_CreateUser(t *testing.T) {
	// Arrange DB and GORM
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	gormDb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}))
	assert.NoError(t, err)

	type args struct {
		model users.User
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
				model: users.User{
					Email:     "test@gmail.com",
					Username:  "testusername",
					Password:  "testpassword",
					CreatedBy: "test@gmail.com",
					UpdatedBy: "test@gmail.com",
				},
			},
			wantErr: false,
			mockFn: func(a args) {
				mock.ExpectBegin()
				mock.ExpectQuery(`INSERT INTO "users" (.+) VALUES (.+)`).
					WithArgs(

						sqlmock.AnyArg(),
						sqlmock.AnyArg(),
						sqlmock.AnyArg(),

						a.model.Email,
						a.model.Username,
						a.model.Password,
						a.model.CreatedBy,
						a.model.UpdatedBy,
					).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				mock.ExpectCommit()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			if tt.mockFn != nil {
				ttArgs := tt.args
				tt.mockFn(ttArgs)
			}

			r := &Repository{db: gormDb}

			// Act
			err := r.CreateUser(tt.args.model)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRepository_GetUser(t *testing.T) {

	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	gormDb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}))
	assert.NoError(t, err)

	now := time.Now()

	type args struct {
		email    string
		username string
		id       uint
	}
	tests := []struct {
		name    string
		args    args
		want    *users.User
		wantErr bool
		mockFn  func(a args)
	}{
		{
			name: "success",
			args: args{
				email:    "test@gmail.com",
				username: "testusername",
			},
			want: &users.User{
				Model: gorm.Model{
					ID:        1,
					CreatedAt: now,
					UpdatedAt: now,
				},
				Email:     "test@gmail.com",
				Username:  "testusername",
				Password:  "testpassword",
				CreatedBy: "test@gmail.com",
				UpdatedBy: "test@gmail.com",
			},
			wantErr: false,
			mockFn: func(a args) {
				mock.ExpectQuery(`SELECT \* FROM "users" WHERE \(email = \$1 OR username = \$2 OR id = \$3\) AND "users"\."deleted_at" IS NULL ORDER BY "users"\."id" LIMIT \$4`).
					WithArgs(a.email, a.username, a.id, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "email", "username", "password", "created_by", "updated_by"}).
						AddRow(1, now, now, nil, "test@gmail.com", "testusername", "testpassword", "test@gmail.com", "test@gmail.com"))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn(tt.args)
			r := &Repository{
				db: gormDb,
			}
			got, err := r.GetUser(tt.args.email, tt.args.username, tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetUser() got = %v, want %v", got, tt.want)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
