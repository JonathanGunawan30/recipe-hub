package impl

import (
	"context"
	"database/sql"
	"fmt"
	"jonathangunawan30/recipe-hub/internal/entity/converter"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	"jonathangunawan30/recipe-hub/internal/entity/response"
	errors "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/helper"
	"jonathangunawan30/recipe-hub/internal/model"
	"jonathangunawan30/recipe-hub/internal/repository"
	"jonathangunawan30/recipe-hub/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceImpl struct {
	log            *logrus.Logger
	db             *sql.DB
	validate       *validator.Validate
	userRepository repository.UserRepository
}

func NewUserService(log *logrus.Logger, db *sql.DB, validate *validator.Validate, userRepository repository.UserRepository) service.UserService {
	return &UserServiceImpl{log: log, db: db, validate: validate, userRepository: userRepository}
}

func (u *UserServiceImpl) Register(ctx context.Context, request *request.UserRegisterRequest) (*response.UserResponse, error) {
	if err := u.validate.Struct(request); err != nil {
		return nil, fmt.Errorf("%w: %s", errors.ErrValidation, err.Error())
	}

	tx, err := u.db.Begin()
	if err != nil {
		u.log.Errorf("database transaction failed: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.log.Errorf("failed to generate hash password")
		return nil, err
	}

	user := &model.User{
		ID:       0,
		Name:     request.Name,
		Email:    request.Email,
		Password: string(hashedPassword),
	}

	user, err = u.userRepository.Save(ctx, tx, user)
	if err != nil {
		return nil, err
	}

	return converter.ToUserResponse(user), nil
}

func (u *UserServiceImpl) GetAll(ctx context.Context) ([]*response.UserResponse, error) {
	tx, err := u.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		u.log.Errorf("database transaction failed: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	users, err := u.userRepository.GetAll(ctx, tx)
	if err != nil {
		return nil, err
	}

	return converter.ToUserResponses(users), nil
}
