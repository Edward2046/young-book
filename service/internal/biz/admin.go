package biz

import (
	"context"

	"young-book/internal/data/model"
)

type StatsRepo interface {
	GetStats(ctx context.Context) (*StatsResult, error)
}

type StatsResult struct {
	TotalUsers        int64 `json:"total_users"`
	TotalBloggers     int64 `json:"total_bloggers"`
	TotalMerchants    int64 `json:"total_merchants"`
	PendingVerify     int64 `json:"pending_verify"`
	TotalOrders       int64 `json:"total_orders"`
	ActiveOrders      int64 `json:"active_orders"`
	TotalApplications int64 `json:"total_applications"`
}

type AdminUsecase struct {
	bloggerRepo BloggerRepo
	orderRepo   OrderRepo
	statsRepo   StatsRepo
}

func NewAdminUsecase(bloggerRepo BloggerRepo, orderRepo OrderRepo, statsRepo StatsRepo) *AdminUsecase {
	return &AdminUsecase{bloggerRepo: bloggerRepo, orderRepo: orderRepo, statsRepo: statsRepo}
}

func (uc *AdminUsecase) ListBloggers(ctx context.Context, page, pageSize int, status string) ([]*model.BloggerProfile, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return uc.bloggerRepo.ListAll(ctx, page, pageSize, status)
}

func (uc *AdminUsecase) ReviewBlogger(ctx context.Context, userID uint64, approved bool, reason string) error {
	status := model.VerifyApproved
	if !approved {
		status = model.VerifyRejected
	}
	return uc.bloggerRepo.UpdateStatus(ctx, userID, status, reason)
}

func (uc *AdminUsecase) GetStats(ctx context.Context) (*StatsResult, error) {
	return uc.statsRepo.GetStats(ctx)
}

func (uc *AdminUsecase) ListOrders(ctx context.Context, page, pageSize int) ([]*model.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return uc.orderRepo.List(ctx, OrderListFilter{Page: page, PageSize: pageSize, Status: "all"})
}
