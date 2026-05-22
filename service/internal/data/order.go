package data

import (
	"context"

	"young-book/internal/biz"
	"young-book/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
)

type orderRepo struct {
	data *Data
	log  *log.Helper
}

func NewOrderRepo(data *Data, logger log.Logger) biz.OrderRepo {
	return &orderRepo{data: data, log: log.NewHelper(logger)}
}

func (r *orderRepo) Create(ctx context.Context, order *model.Order) error {
	return r.data.DB.WithContext(ctx).Create(order).Error
}

func (r *orderRepo) Update(ctx context.Context, order *model.Order) error {
	return r.data.DB.WithContext(ctx).Save(order).Error
}

func (r *orderRepo) FindByID(ctx context.Context, id uint64) (*model.Order, error) {
	var order model.Order
	result := r.data.DB.WithContext(ctx).Preload("Merchant").First(&order, id)
	return &order, result.Error
}

func (r *orderRepo) List(ctx context.Context, filter biz.OrderListFilter) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64

	db := r.data.DB.WithContext(ctx).Model(&model.Order{}).Preload("Merchant")
	if filter.City != "" {
		db = db.Where("city = ?", filter.City)
	}
	if filter.Category != "" {
		db = db.Where("category = ?", filter.Category)
	}
	if filter.Platform != "" {
		db = db.Where("platform = ?", filter.Platform)
	}
	if filter.Status != "" {
		if filter.Status != "all" {
			db = db.Where("status = ?", filter.Status)
		}
	} else {
		db = db.Where("status = ?", model.OrderPublished)
	}
	if filter.MinBudget > 0 {
		db = db.Where("budget >= ?", filter.MinBudget)
	}
	if filter.MaxBudget > 0 {
		db = db.Where("budget <= ?", filter.MaxBudget)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (filter.Page - 1) * filter.PageSize
	result := db.Offset(offset).Limit(filter.PageSize).Order("created_at DESC").Find(&orders)
	return orders, total, result.Error
}

func (r *orderRepo) ListByMerchant(ctx context.Context, merchantID uint64, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	offset := (page - 1) * pageSize
	if err := r.data.DB.WithContext(ctx).Model(&model.Order{}).Where("merchant_id = ?", merchantID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	result := r.data.DB.WithContext(ctx).Where("merchant_id = ?", merchantID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&orders)
	return orders, total, result.Error
}

func (r *orderRepo) Delete(ctx context.Context, id uint64) error {
	return r.data.DB.WithContext(ctx).Delete(&model.Order{}, id).Error
}

func (r *orderRepo) CreateApplication(ctx context.Context, app *model.OrderApplication) error {
	return r.data.DB.WithContext(ctx).Create(app).Error
}

func (r *orderRepo) FindApplication(ctx context.Context, orderID, bloggerID uint64) (*model.OrderApplication, error) {
	var app model.OrderApplication
	result := r.data.DB.WithContext(ctx).Where("order_id = ? AND blogger_id = ?", orderID, bloggerID).First(&app)
	return &app, result.Error
}

func (r *orderRepo) FindApplicationByID(ctx context.Context, id uint64) (*model.OrderApplication, error) {
	var app model.OrderApplication
	result := r.data.DB.WithContext(ctx).Preload("Order").Preload("Blogger").First(&app, id)
	return &app, result.Error
}

func (r *orderRepo) ListApplicationsByOrder(ctx context.Context, orderID uint64) ([]*model.OrderApplication, error) {
	var apps []*model.OrderApplication
	result := r.data.DB.WithContext(ctx).Where("order_id = ?", orderID).Preload("Blogger").Order("created_at DESC").Find(&apps)
	if result.Error != nil {
		return nil, result.Error
	}
	for _, app := range apps {
		var profile model.BloggerProfile
		if err := r.data.DB.WithContext(ctx).Where("user_id = ?", app.BloggerID).First(&profile).Error; err == nil {
			app.BloggerProfile = &profile
		}
	}
	return apps, nil
}

func (r *orderRepo) ListApplicationsByBlogger(ctx context.Context, bloggerID uint64, page, pageSize int) ([]*model.OrderApplication, int64, error) {
	var apps []*model.OrderApplication
	var total int64
	offset := (page - 1) * pageSize
	if err := r.data.DB.WithContext(ctx).Model(&model.OrderApplication{}).Where("blogger_id = ?", bloggerID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	result := r.data.DB.WithContext(ctx).Where("blogger_id = ?", bloggerID).Preload("Order").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&apps)
	return apps, total, result.Error
}

func (r *orderRepo) UpdateApplication(ctx context.Context, app *model.OrderApplication) error {
	return r.data.DB.WithContext(ctx).Save(app).Error
}
