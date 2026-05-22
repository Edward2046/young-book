package biz

import (
	"context"
	"errors"

	"young-book/internal/data/model"
)

var (
	ErrUserMissing    = errors.New("用户不存在")
	ErrInvalidRole    = errors.New("无效角色")
	ErrNotVerified    = errors.New("博主尚未通过实名认证")
	ErrAlreadyApplied = errors.New("已申请过该商单")
	ErrOrderNotFound  = errors.New("商单不存在")
	ErrForbidden      = errors.New("无操作权限")
)

type UserRepo interface {
	FindByOpenID(ctx context.Context, openID string) (*model.User, error)
	FindByID(ctx context.Context, id uint64) (*model.User, error)
	FindByPhone(ctx context.Context, phone string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
	FindMerchantProfile(ctx context.Context, userID uint64) (*model.MerchantProfile, error)
	SaveMerchantProfile(ctx context.Context, profile *model.MerchantProfile) error
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) WechatLogin(ctx context.Context, openID, phone, role string) (*model.User, bool, error) {
	user, err := uc.repo.FindByOpenID(ctx, openID)
	if err == nil {
		if role != "" && string(user.Role) != role {
			user.Role = model.UserRole(role)
			if err := uc.repo.Update(ctx, user); err != nil {
				return nil, false, err
			}
		}
		if phone != "" && user.Phone == "" {
			user.Phone = phone
			if err := uc.repo.Update(ctx, user); err != nil {
				return nil, false, err
			}
		}
		return user, false, nil
	}
	if role == "" {
		role = string(model.RoleBlogger)
	}
	if role != string(model.RoleMerchant) && role != string(model.RoleBlogger) {
		return nil, false, ErrInvalidRole
	}
	nickname := "用户"
	if len(openID) >= 6 {
		nickname += openID[:6]
	} else {
		nickname += openID
	}
	newUser := &model.User{
		OpenID:   openID,
		Phone:    phone,
		Nickname: nickname,
		Role:     model.UserRole(role),
	}
	if err := uc.repo.Create(ctx, newUser); err != nil {
		return nil, false, err
	}
	return newUser, true, nil
}

func (uc *UserUsecase) GetProfile(ctx context.Context, userID uint64) (*model.User, error) {
	return uc.repo.FindByID(ctx, userID)
}

func (uc *UserUsecase) UpdateProfile(ctx context.Context, userID uint64, nickname, avatar string) (*model.User, error) {
	user, err := uc.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, ErrUserMissing
	}
	if nickname != "" {
		user.Nickname = nickname
	}
	if avatar != "" {
		user.Avatar = avatar
	}
	if err := uc.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUsecase) UpdateMerchantProfile(ctx context.Context, userID uint64, companyName, contactName, industry, description string) (*model.MerchantProfile, error) {
	profile, err := uc.repo.FindMerchantProfile(ctx, userID)
	if err != nil {
		profile = &model.MerchantProfile{UserID: userID}
	}
	profile.CompanyName = companyName
	profile.ContactName = contactName
	profile.Industry = industry
	profile.Description = description
	if err := uc.repo.SaveMerchantProfile(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}
