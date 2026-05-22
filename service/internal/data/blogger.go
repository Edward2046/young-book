package data

import (
	"context"

	"young-book/internal/biz"
	"young-book/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
)

type bloggerRepo struct {
	data *Data
	log  *log.Helper
}

func NewBloggerRepo(data *Data, logger log.Logger) biz.BloggerRepo {
	return &bloggerRepo{data: data, log: log.NewHelper(logger)}
}

func (r *bloggerRepo) FindByUserID(ctx context.Context, userID uint64) (*model.BloggerProfile, error) {
	var profile model.BloggerProfile
	result := r.data.DB.WithContext(ctx).Where("user_id = ?", userID).First(&profile)
	return &profile, result.Error
}

func (r *bloggerRepo) Save(ctx context.Context, profile *model.BloggerProfile) error {
	return r.data.DB.WithContext(ctx).Save(profile).Error
}

func (r *bloggerRepo) ListPending(ctx context.Context, page, pageSize int) ([]*model.BloggerProfile, int64, error) {
	return r.ListAll(ctx, page, pageSize, string(model.VerifyPending))
}

func (r *bloggerRepo) ListAll(ctx context.Context, page, pageSize int, status string) ([]*model.BloggerProfile, int64, error) {
	var profiles []*model.BloggerProfile
	var total int64
	offset := (page - 1) * pageSize

	db := r.data.DB.WithContext(ctx).Model(&model.BloggerProfile{})
	if status != "" {
		db = db.Where("verify_status = ?", status)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	result := db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&profiles)
	return profiles, total, result.Error
}

func (r *bloggerRepo) UpdateStatus(ctx context.Context, userID uint64, status model.VerifyStatus, reason string) error {
	return r.data.DB.WithContext(ctx).Model(&model.BloggerProfile{}).Where("user_id = ?", userID).Updates(map[string]interface{}{
		"verify_status": status,
		"reject_reason": reason,
	}).Error
}

type statsRepo struct {
	data *Data
}

func NewStatsRepo(data *Data) biz.StatsRepo {
	return &statsRepo{data: data}
}

func (r *statsRepo) GetStats(ctx context.Context) (*biz.StatsResult, error) {
	stats := &biz.StatsResult{}
	db := r.data.DB.WithContext(ctx)
	if err := db.Model(&model.User{}).Count(&stats.TotalUsers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.User{}).Where("role = ?", model.RoleBlogger).Count(&stats.TotalBloggers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.User{}).Where("role = ?", model.RoleMerchant).Count(&stats.TotalMerchants).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.BloggerProfile{}).Where("verify_status = ?", model.VerifyPending).Count(&stats.PendingVerify).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.Order{}).Count(&stats.TotalOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.Order{}).Where("status IN ?", []model.OrderStatus{model.OrderPublished, model.OrderInProgress}).Count(&stats.ActiveOrders).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&model.OrderApplication{}).Count(&stats.TotalApplications).Error; err != nil {
		return nil, err
	}
	return stats, nil
}
