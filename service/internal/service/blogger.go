package service

import (
	"encoding/json"
	"net/http"

	"young-book/internal/biz"
	"young-book/internal/pkg/middleware"
	"young-book/internal/pkg/response"
)

type BloggerService struct {
	uc *biz.BloggerUsecase
}

func NewBloggerService(uc *biz.BloggerUsecase) *BloggerService {
	return &BloggerService{uc: uc}
}

func (s *BloggerService) GetBloggerProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	profile, err := s.uc.GetProfile(r.Context(), userID)
	if err != nil {
		response.Success(w, nil)
		return
	}
	response.Success(w, profile)
}

func (s *BloggerService) SubmitVerification(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		RealName    string `json:"real_name"`
		IDCard      string `json:"id_card"`
		IDCardFront string `json:"id_card_front"`
		IDCardBack  string `json:"id_card_back"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	if req.RealName == "" || req.IDCard == "" {
		response.BadRequest(w, "姓名和身份证号不能为空")
		return
	}
	profile, err := s.uc.SubmitVerification(r.Context(), userID, req.RealName, req.IDCard, req.IDCardFront, req.IDCardBack)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, profile)
}

func (s *BloggerService) UpdateBloggerInfo(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		Platform       string `json:"platform"`
		SocialURL      string `json:"social_url"`
		Bio            string `json:"bio"`
		Tags           string `json:"tags"`
		City           string `json:"city"`
		FollowersCount int64  `json:"followers_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "参数错误")
		return
	}
	profile, err := s.uc.UpdateBloggerInfo(r.Context(), userID, req.Platform, req.SocialURL, req.Bio, req.Tags, req.City, req.FollowersCount)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Success(w, profile)
}
