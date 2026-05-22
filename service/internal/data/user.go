package data

import (
	"context"

	"young-book/internal/biz"
	"young-book/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{data: data, log: log.NewHelper(logger)}
}

func (r *userRepo) FindByOpenID(ctx context.Context, openID string) (*model.User, error) {
	var user model.User
	result := r.data.DB.WithContext(ctx).Where("open_id = ?", openID).First(&user)
	return &user, result.Error
}

func (r *userRepo) FindByID(ctx context.Context, id uint64) (*model.User, error) {
	var user model.User
	result := r.data.DB.WithContext(ctx).First(&user, id)
	return &user, result.Error
}

func (r *userRepo) FindByPhone(ctx context.Context, phone string) (*model.User, error) {
	var user model.User
	result := r.data.DB.WithContext(ctx).Where("phone = ?", phone).First(&user)
	return &user, result.Error
}

func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	return r.data.DB.WithContext(ctx).Create(user).Error
}

func (r *userRepo) Update(ctx context.Context, user *model.User) error {
	return r.data.DB.WithContext(ctx).Save(user).Error
}

func (r *userRepo) FindMerchantProfile(ctx context.Context, userID uint64) (*model.MerchantProfile, error) {
	var profile model.MerchantProfile
	result := r.data.DB.WithContext(ctx).Where("user_id = ?", userID).First(&profile)
	return &profile, result.Error
}

func (r *userRepo) SaveMerchantProfile(ctx context.Context, profile *model.MerchantProfile) error {
	return r.data.DB.WithContext(ctx).Save(profile).Error
}
