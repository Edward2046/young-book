package server

import (
	"net/http"

	"young-book/internal/conf"
	"young-book/internal/pkg/middleware"
	"young-book/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/mux"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func NewHTTPServer(
	c *conf.Server,
	logger log.Logger,
	userSvc *service.UserService,
	orderSvc *service.OrderService,
	bloggerSvc *service.BloggerService,
	adminSvc *service.AdminService,
) *kratoshttp.Server {
	_ = logger
	var opts []kratoshttp.ServerOption
	if httpConf := c.GetHttp(); httpConf != nil {
		if httpConf.GetNetwork() != "" {
			opts = append(opts, kratoshttp.Network(httpConf.GetNetwork()))
		}
		if httpConf.GetAddr() != "" {
			opts = append(opts, kratoshttp.Address(httpConf.GetAddr()))
		}
		if httpConf.GetTimeout() != nil {
			opts = append(opts, kratoshttp.Timeout(httpConf.GetTimeout().AsDuration()))
		}
	}
	opts = append(opts, kratoshttp.Middleware(recovery.Recovery()))
	srv := kratoshttp.NewServer(opts...)

	r := mux.NewRouter()
	r.Use(corsMiddleware)
	api := r.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/auth/login", userSvc.Login).Methods(http.MethodPost)
	api.HandleFunc("/auth/refresh", userSvc.RefreshToken).Methods(http.MethodPost)

	auth := middleware.AuthMiddleware
	merchantOnly := func(h http.HandlerFunc) http.Handler {
		return auth(middleware.RoleMiddleware("merchant")(http.HandlerFunc(h)))
	}
	bloggerOnly := func(h http.HandlerFunc) http.Handler {
		return auth(middleware.RoleMiddleware("blogger")(http.HandlerFunc(h)))
	}
	adminOnly := func(h http.HandlerFunc) http.Handler { return auth(middleware.AdminMiddleware(http.HandlerFunc(h))) }

	adminRouter := r.PathPrefix("/api/admin").Subrouter()
	adminRouter.HandleFunc("/login", adminSvc.AdminLogin).Methods(http.MethodPost)
	adminRouter.Handle("/bloggers", adminOnly(adminSvc.ListBloggers)).Methods(http.MethodGet)
	adminRouter.Handle("/bloggers/{user_id}/review", adminOnly(adminSvc.ReviewBlogger)).Methods(http.MethodPut)
	adminRouter.Handle("/stats", adminOnly(adminSvc.GetStats)).Methods(http.MethodGet)
	adminRouter.Handle("/orders", adminOnly(adminSvc.ListOrders)).Methods(http.MethodGet)

	api.Handle("/user/profile", auth(http.HandlerFunc(userSvc.GetProfile))).Methods(http.MethodGet)
	api.Handle("/user/profile", auth(http.HandlerFunc(userSvc.UpdateProfile))).Methods(http.MethodPut)
	api.Handle("/merchant/profile", merchantOnly(userSvc.UpdateMerchantProfile)).Methods(http.MethodPut)

	api.HandleFunc("/orders", orderSvc.ListOrders).Methods(http.MethodGet)
	api.HandleFunc("/orders/{id}", orderSvc.GetOrder).Methods(http.MethodGet)
	api.Handle("/orders", merchantOnly(orderSvc.CreateOrder)).Methods(http.MethodPost)
	api.Handle("/orders/{id}", merchantOnly(orderSvc.UpdateOrder)).Methods(http.MethodPut)
	api.Handle("/orders/{id}", merchantOnly(orderSvc.CancelOrder)).Methods(http.MethodDelete)
	api.Handle("/merchant/orders", merchantOnly(orderSvc.ListMyOrders)).Methods(http.MethodGet)
	api.Handle("/orders/{id}/apply", bloggerOnly(orderSvc.ApplyOrder)).Methods(http.MethodPost)
	api.Handle("/orders/{id}/applications", merchantOnly(orderSvc.ListOrderApplications)).Methods(http.MethodGet)
	api.Handle("/applications/{id}/confirm", merchantOnly(orderSvc.ConfirmApplication)).Methods(http.MethodPut)
	api.Handle("/blogger/applications", bloggerOnly(orderSvc.ListMyApplications)).Methods(http.MethodGet)
	api.Handle("/applications/{id}/submit-note", bloggerOnly(orderSvc.SubmitNote)).Methods(http.MethodPut)

	api.Handle("/blogger/profile", bloggerOnly(bloggerSvc.GetBloggerProfile)).Methods(http.MethodGet)
	api.Handle("/blogger/verify", bloggerOnly(bloggerSvc.SubmitVerification)).Methods(http.MethodPost)
	api.Handle("/blogger/info", bloggerOnly(bloggerSvc.UpdateBloggerInfo)).Methods(http.MethodPut)

	srv.HandlePrefix("/", r)
	return srv
}
