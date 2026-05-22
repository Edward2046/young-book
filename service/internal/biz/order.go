package biz

import (
	"context"
	"errors"

	"young-book/internal/data/model"
)

type OrderListFilter struct {
	City      string
	Category  string
	MinBudget float64
	MaxBudget float64
	Platform  string
	Status    string
	Page      int
	PageSize  int
}

type OrderRepo interface {
	Create(ctx context.Context, order *model.Order) error
	Update(ctx context.Context, order *model.Order) error
	FindByID(ctx context.Context, id uint64) (*model.Order, error)
	List(ctx context.Context, filter OrderListFilter) ([]*model.Order, int64, error)
	ListByMerchant(ctx context.Context, merchantID uint64, page, pageSize int) ([]*model.Order, int64, error)
	Delete(ctx context.Context, id uint64) error
	CreateApplication(ctx context.Context, app *model.OrderApplication) error
	FindApplication(ctx context.Context, orderID, bloggerID uint64) (*model.OrderApplication, error)
	FindApplicationByID(ctx context.Context, id uint64) (*model.OrderApplication, error)
	ListApplicationsByOrder(ctx context.Context, orderID uint64) ([]*model.OrderApplication, error)
	ListApplicationsByBlogger(ctx context.Context, bloggerID uint64, page, pageSize int) ([]*model.OrderApplication, int64, error)
	UpdateApplication(ctx context.Context, app *model.OrderApplication) error
}

type BloggerRepo interface {
	FindByUserID(ctx context.Context, userID uint64) (*model.BloggerProfile, error)
	Save(ctx context.Context, profile *model.BloggerProfile) error
	ListPending(ctx context.Context, page, pageSize int) ([]*model.BloggerProfile, int64, error)
	ListAll(ctx context.Context, page, pageSize int, status string) ([]*model.BloggerProfile, int64, error)
	UpdateStatus(ctx context.Context, userID uint64, status model.VerifyStatus, reason string) error
}

type OrderUsecase struct {
	orderRepo   OrderRepo
	bloggerRepo BloggerRepo
	userRepo    UserRepo
}

func NewOrderUsecase(orderRepo OrderRepo, bloggerRepo BloggerRepo, userRepo UserRepo) *OrderUsecase {
	return &OrderUsecase{orderRepo: orderRepo, bloggerRepo: bloggerRepo, userRepo: userRepo}
}

func (uc *OrderUsecase) CreateOrder(ctx context.Context, order *model.Order) (*model.Order, error) {
	order.Status = model.OrderPublished
	if order.MaxApplicants <= 0 {
		order.MaxApplicants = 1
	}
	if err := uc.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (uc *OrderUsecase) UpdateOrder(ctx context.Context, merchantID uint64, order *model.Order) (*model.Order, error) {
	existing, err := uc.orderRepo.FindByID(ctx, order.ID)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	if existing.MerchantID != merchantID {
		return nil, ErrForbidden
	}
	existing.Title = order.Title
	existing.Category = order.Category
	existing.City = order.City
	existing.District = order.District
	existing.Address = order.Address
	existing.Budget = order.Budget
	existing.Requirements = order.Requirements
	existing.ShootingRequirements = order.ShootingRequirements
	existing.ShootingDeadline = order.ShootingDeadline
	existing.PublishDeadline = order.PublishDeadline
	existing.Platform = order.Platform
	existing.MinFollowers = order.MinFollowers
	existing.Images = order.Images
	if order.MaxApplicants > 0 {
		existing.MaxApplicants = order.MaxApplicants
	}
	if err := uc.orderRepo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (uc *OrderUsecase) GetOrder(ctx context.Context, id uint64) (*model.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

func (uc *OrderUsecase) ListOrders(ctx context.Context, filter OrderListFilter) ([]*model.Order, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	return uc.orderRepo.List(ctx, filter)
}

func (uc *OrderUsecase) ListMyOrders(ctx context.Context, merchantID uint64, page, pageSize int) ([]*model.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return uc.orderRepo.ListByMerchant(ctx, merchantID, page, pageSize)
}

func (uc *OrderUsecase) CancelOrder(ctx context.Context, merchantID, orderID uint64) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return ErrOrderNotFound
	}
	if order.MerchantID != merchantID {
		return ErrForbidden
	}
	order.Status = model.OrderCancelled
	return uc.orderRepo.Update(ctx, order)
}

func (uc *OrderUsecase) ApplyOrder(ctx context.Context, bloggerID, orderID uint64, bloggerNote string) (*model.OrderApplication, error) {
	profile, err := uc.bloggerRepo.FindByUserID(ctx, bloggerID)
	if err != nil || profile.VerifyStatus != model.VerifyApproved {
		return nil, ErrNotVerified
	}
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	if order.Status != model.OrderPublished {
		return nil, errors.New("该商单不接受申请")
	}
	existing, err := uc.orderRepo.FindApplication(ctx, orderID, bloggerID)
	if err == nil && existing != nil {
		return nil, ErrAlreadyApplied
	}
	app := &model.OrderApplication{
		OrderID:     orderID,
		BloggerID:   bloggerID,
		BloggerNote: bloggerNote,
		Status:      model.AppPending,
	}
	if err := uc.orderRepo.CreateApplication(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (uc *OrderUsecase) ListOrderApplications(ctx context.Context, merchantID, orderID uint64) ([]*model.OrderApplication, error) {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	if order.MerchantID != merchantID {
		return nil, ErrForbidden
	}
	return uc.orderRepo.ListApplicationsByOrder(ctx, orderID)
}

func (uc *OrderUsecase) ConfirmApplication(ctx context.Context, merchantID, appID uint64, confirmed bool, note string) (*model.OrderApplication, error) {
	app, err := uc.orderRepo.FindApplicationByID(ctx, appID)
	if err != nil {
		return nil, errors.New("申请不存在")
	}
	order, err := uc.orderRepo.FindByID(ctx, app.OrderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	if order.MerchantID != merchantID {
		return nil, ErrForbidden
	}
	app.MerchantNote = note
	if confirmed {
		app.Status = model.AppConfirmed
		order.Status = model.OrderInProgress
		if err := uc.orderRepo.Update(ctx, order); err != nil {
			return nil, err
		}
	} else {
		app.Status = model.AppRejected
	}
	if err := uc.orderRepo.UpdateApplication(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (uc *OrderUsecase) ListMyApplications(ctx context.Context, bloggerID uint64, page, pageSize int) ([]*model.OrderApplication, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return uc.orderRepo.ListApplicationsByBlogger(ctx, bloggerID, page, pageSize)
}

func (uc *OrderUsecase) SubmitNote(ctx context.Context, bloggerID, appID uint64, noteURL string) error {
	app, err := uc.orderRepo.FindApplicationByID(ctx, appID)
	if err != nil {
		return errors.New("申请不存在")
	}
	if app.BloggerID != bloggerID {
		return ErrForbidden
	}
	app.NoteURL = noteURL
	app.Status = model.AppCompleted
	return uc.orderRepo.UpdateApplication(ctx, app)
}
