package service

import (
	"encoding/json"
	"net/http"
	"strconv"

	"young-book/internal/biz"
	"young-book/internal/pkg/auth"
	"young-book/internal/pkg/response"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

const adminPasswordHash = "$2a$10$G/DmMEAWnWfoL/RUCCwIBevCYs3JJ77DjY9moxNDK7TvdRSyrnCy2"

type AdminService struct {
	uc *biz.AdminUsecase
}

func NewAdminService(uc *biz.AdminUsecase) *AdminService {
	return &AdminService{uc: uc}
}

func (s *AdminService) AdminLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	if req.Username != "admin" || bcrypt.CompareHashAndPassword([]byte(adminPasswordHash), []byte(req.Password)) != nil {
		response.Error(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	token, err := auth.GenerateAccessToken(0, "admin")
	if err != nil {
		response.InternalError(w)
		return
	}
	refreshToken, err := auth.GenerateRefreshToken(0, "admin")
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, map[string]string{
		"token":         token,
		"access_token":  token,
		"refresh_token": refreshToken,
	})
}

func (s *AdminService) ListBloggers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	page, pageSize = normalizePage(page, pageSize)
	status := r.URL.Query().Get("status")
	bloggers, total, err := s.uc.ListBloggers(r.Context(), page, pageSize, status)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.PageData(w, bloggers, total, page, pageSize)
}

func (s *AdminService) ReviewBlogger(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseUint(mux.Vars(r)["user_id"], 10, 64)
	if err != nil {
		response.BadRequest(w, "无效的用户ID")
		return
	}
	var req struct {
		Approved bool   `json:"approved"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	if err := s.uc.ReviewBlogger(r.Context(), userID, req.Approved, req.Reason); err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, nil)
}

func (s *AdminService) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.uc.GetStats(r.Context())
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, stats)
}

func (s *AdminService) ListOrders(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	page, pageSize = normalizePage(page, pageSize)
	orders, total, err := s.uc.ListOrders(r.Context(), page, pageSize)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.PageData(w, orders, total, page, pageSize)
}
