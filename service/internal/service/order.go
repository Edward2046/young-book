package service

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"young-book/internal/biz"
	"young-book/internal/data/model"
	"young-book/internal/pkg/middleware"
	"young-book/internal/pkg/response"

	"github.com/gorilla/mux"
)

type OrderService struct {
	uc *biz.OrderUsecase
}

func NewOrderService(uc *biz.OrderUsecase) *OrderService {
	return &OrderService{uc: uc}
}

func (s *OrderService) ListOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	page, pageSize = normalizePage(page, pageSize)
	minBudget, _ := strconv.ParseFloat(q.Get("min_budget"), 64)
	maxBudget, _ := strconv.ParseFloat(q.Get("max_budget"), 64)

	filter := biz.OrderListFilter{
		City:      q.Get("city"),
		Category:  q.Get("category"),
		Platform:  q.Get("platform"),
		Status:    q.Get("status"),
		MinBudget: minBudget,
		MaxBudget: maxBudget,
		Page:      page,
		PageSize:  pageSize,
	}
	orders, total, err := s.uc.ListOrders(r.Context(), filter)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.PageData(w, orders, total, page, pageSize)
}

func (s *OrderService) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的商单ID")
		return
	}
	order, err := s.uc.GetOrder(r.Context(), id)
	if err != nil {
		response.NotFound(w, "商单不存在")
		return
	}
	response.Success(w, order)
}

func (s *OrderService) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		Title                string  `json:"title"`
		Category             string  `json:"category"`
		City                 string  `json:"city"`
		District             string  `json:"district"`
		Address              string  `json:"address"`
		Budget               float64 `json:"budget"`
		Requirements         string  `json:"requirements"`
		ShootingRequirements string  `json:"shooting_requirements"`
		ShootingDeadline     string  `json:"shooting_deadline"`
		PublishDeadline      string  `json:"publish_deadline"`
		Platform             string  `json:"platform"`
		MinFollowers         int64   `json:"min_followers"`
		Images               string  `json:"images"`
		MaxApplicants        int     `json:"max_applicants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	order := &model.Order{
		MerchantID:           userID,
		Title:                req.Title,
		Category:             model.OrderCategory(req.Category),
		City:                 req.City,
		District:             req.District,
		Address:              req.Address,
		Budget:               req.Budget,
		Requirements:         req.Requirements,
		ShootingRequirements: req.ShootingRequirements,
		Platform:             model.Platform(req.Platform),
		MinFollowers:         req.MinFollowers,
		Images:               req.Images,
		MaxApplicants:        req.MaxApplicants,
	}
	if req.ShootingDeadline != "" {
		t, err := time.Parse("2006-01-02", req.ShootingDeadline)
		if err != nil {
			response.BadRequest(w, "无效的拍摄截止日期")
			return
		}
		order.ShootingDeadline = &t
	}
	if req.PublishDeadline != "" {
		t, err := time.Parse("2006-01-02", req.PublishDeadline)
		if err != nil {
			response.BadRequest(w, "无效的发布时间")
			return
		}
		order.PublishDeadline = &t
	}
	result, err := s.uc.CreateOrder(r.Context(), order)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, result)
}

func (s *OrderService) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的商单ID")
		return
	}
	var req struct {
		Title                string  `json:"title"`
		Category             string  `json:"category"`
		City                 string  `json:"city"`
		District             string  `json:"district"`
		Address              string  `json:"address"`
		Budget               float64 `json:"budget"`
		Requirements         string  `json:"requirements"`
		ShootingRequirements string  `json:"shooting_requirements"`
		ShootingDeadline     string  `json:"shooting_deadline"`
		PublishDeadline      string  `json:"publish_deadline"`
		Platform             string  `json:"platform"`
		MinFollowers         int64   `json:"min_followers"`
		Images               string  `json:"images"`
		MaxApplicants        int     `json:"max_applicants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	order := &model.Order{
		ID:                   id,
		Title:                req.Title,
		Category:             model.OrderCategory(req.Category),
		City:                 req.City,
		District:             req.District,
		Address:              req.Address,
		Budget:               req.Budget,
		Requirements:         req.Requirements,
		ShootingRequirements: req.ShootingRequirements,
		Platform:             model.Platform(req.Platform),
		MinFollowers:         req.MinFollowers,
		Images:               req.Images,
		MaxApplicants:        req.MaxApplicants,
	}
	if req.ShootingDeadline != "" {
		t, err := time.Parse("2006-01-02", req.ShootingDeadline)
		if err != nil {
			response.BadRequest(w, "无效的拍摄截止日期")
			return
		}
		order.ShootingDeadline = &t
	}
	if req.PublishDeadline != "" {
		t, err := time.Parse("2006-01-02", req.PublishDeadline)
		if err != nil {
			response.BadRequest(w, "无效的发布时间")
			return
		}
		order.PublishDeadline = &t
	}
	result, err := s.uc.UpdateOrder(r.Context(), userID, order)
	if err != nil {
		switch err {
		case biz.ErrForbidden:
			response.Forbidden(w)
		case biz.ErrOrderNotFound:
			response.NotFound(w, err.Error())
		default:
			response.InternalError(w)
		}
		return
	}
	response.Success(w, result)
}

func (s *OrderService) CancelOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的商单ID")
		return
	}
	if err := s.uc.CancelOrder(r.Context(), userID, id); err != nil {
		switch err {
		case biz.ErrForbidden:
			response.Forbidden(w)
		case biz.ErrOrderNotFound:
			response.NotFound(w, err.Error())
		default:
			response.InternalError(w)
		}
		return
	}
	response.Success(w, nil)
}

func (s *OrderService) ListMyOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	page, pageSize = normalizePage(page, pageSize)
	orders, total, err := s.uc.ListMyOrders(r.Context(), userID, page, pageSize)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.PageData(w, orders, total, page, pageSize)
}

func (s *OrderService) ApplyOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的商单ID")
		return
	}
	var req struct {
		BloggerNote string `json:"blogger_note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		response.BadRequest(w, "参数错误")
		return
	}
	app, err := s.uc.ApplyOrder(r.Context(), userID, id, req.BloggerNote)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	response.Success(w, app)
}

func (s *OrderService) ListOrderApplications(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的商单ID")
		return
	}
	apps, err := s.uc.ListOrderApplications(r.Context(), userID, id)
	if err != nil {
		if err == biz.ErrForbidden {
			response.Forbidden(w)
		} else if err == biz.ErrOrderNotFound {
			response.NotFound(w, err.Error())
		} else {
			response.BadRequest(w, err.Error())
		}
		return
	}
	response.Success(w, apps)
}

func (s *OrderService) ConfirmApplication(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的申请ID")
		return
	}
	var req struct {
		Confirmed bool   `json:"confirmed"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		response.BadRequest(w, "参数错误")
		return
	}
	app, err := s.uc.ConfirmApplication(r.Context(), userID, id, req.Confirmed, req.Note)
	if err != nil {
		if err == biz.ErrForbidden {
			response.Forbidden(w)
		} else {
			response.BadRequest(w, err.Error())
		}
		return
	}
	response.Success(w, app)
}

func (s *OrderService) ListMyApplications(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	page, pageSize = normalizePage(page, pageSize)
	apps, total, err := s.uc.ListMyApplications(r.Context(), userID, page, pageSize)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.PageData(w, apps, total, page, pageSize)
}

func (s *OrderService) SubmitNote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的申请ID")
		return
	}
	var req struct {
		NoteURL string `json:"note_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	if req.NoteURL == "" {
		response.BadRequest(w, "笔记链接不能为空")
		return
	}
	if err := s.uc.SubmitNote(r.Context(), userID, id, req.NoteURL); err != nil {
		if err == biz.ErrForbidden {
			response.Forbidden(w)
		} else {
			response.BadRequest(w, err.Error())
		}
		return
	}
	response.Success(w, nil)
}
