package service

import (
	"encoding/json"
	"net/http"

	"young-book/internal/biz"
	"young-book/internal/pkg/auth"
	"young-book/internal/pkg/middleware"
	"young-book/internal/pkg/response"
)

type UserService struct {
	uc *biz.UserUsecase
}

func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc}
}

func (s *UserService) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code  string `json:"code"`
		Phone string `json:"phone"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	if req.Code == "" {
		response.BadRequest(w, "code不能为空")
		return
	}
	user, isNew, err := s.uc.WechatLogin(r.Context(), req.Code, req.Phone, req.Role)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	accessToken, err := auth.GenerateAccessToken(user.ID, string(user.Role))
	if err != nil {
		response.InternalError(w)
		return
	}
	refreshToken, err := auth.GenerateRefreshToken(user.ID, string(user.Role))
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, map[string]interface{}{
		"token":         accessToken,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    int(auth.AccessTokenExpiry.Seconds()),
		"user":          user,
		"is_new":        isNew,
	})
}

func (s *UserService) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	claims, err := auth.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		response.Unauthorized(w)
		return
	}
	accessToken, err := auth.GenerateAccessToken(claims.UserID, claims.Role)
	if err != nil {
		response.InternalError(w)
		return
	}
	refreshToken, err := auth.GenerateRefreshToken(claims.UserID, claims.Role)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, map[string]interface{}{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"expires_in":    int(auth.AccessTokenExpiry.Seconds()),
	})
}

func (s *UserService) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	user, err := s.uc.GetProfile(r.Context(), userID)
	if err != nil {
		response.NotFound(w, "用户不存在")
		return
	}
	response.Success(w, user)
}

func (s *UserService) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	user, err := s.uc.UpdateProfile(r.Context(), userID, req.Nickname, req.Avatar)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, user)
}

func (s *UserService) UpdateMerchantProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		CompanyName string `json:"company_name"`
		ContactName string `json:"contact_name"`
		Industry    string `json:"industry"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	profile, err := s.uc.UpdateMerchantProfile(r.Context(), userID, req.CompanyName, req.ContactName, req.Industry, req.Description)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, profile)
}
