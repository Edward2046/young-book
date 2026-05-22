package biz

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"young-book/internal/data/model"
)

type BloggerUsecase struct {
	bloggerRepo BloggerRepo
}

func NewBloggerUsecase(bloggerRepo BloggerRepo) *BloggerUsecase {
	return &BloggerUsecase{bloggerRepo: bloggerRepo}
}

func (uc *BloggerUsecase) GetProfile(ctx context.Context, userID uint64) (*model.BloggerProfile, error) {
	return uc.bloggerRepo.FindByUserID(ctx, userID)
}

func (uc *BloggerUsecase) SubmitVerification(ctx context.Context, userID uint64, realName, idCard, idCardFront, idCardBack string) (*model.BloggerProfile, error) {
	profile, err := uc.bloggerRepo.FindByUserID(ctx, userID)
	if err != nil {
		profile = &model.BloggerProfile{UserID: userID}
	}
	hashedIDCard, err := bcrypt.GenerateFromPassword([]byte(idCard), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	profile.RealName = realName
	profile.IDCard = string(hashedIDCard)
	profile.IDCardFront = idCardFront
	profile.IDCardBack = idCardBack
	profile.VerifyStatus = model.VerifyPending
	profile.RejectReason = ""
	if err := uc.bloggerRepo.Save(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}

func (uc *BloggerUsecase) UpdateBloggerInfo(ctx context.Context, userID uint64, platform, socialURL, bio, tags, city string, followersCount int64) (*model.BloggerProfile, error) {
	profile, err := uc.bloggerRepo.FindByUserID(ctx, userID)
	if err != nil {
		profile = &model.BloggerProfile{UserID: userID}
	}
	profile.Platform = model.Platform(platform)
	profile.SocialURL = socialURL
	profile.Bio = bio
	profile.Tags = tags
	profile.City = city
	profile.FollowersCount = followersCount
	if err := uc.bloggerRepo.Save(ctx, profile); err != nil {
		return nil, err
	}
	return profile, nil
}
