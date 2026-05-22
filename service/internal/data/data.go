package data

import (
	"time"

	"young-book/internal/conf"
	"young-book/internal/data/model"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewOrderRepo, NewBloggerRepo, NewStatsRepo)

// Data holds database clients.
type Data struct {
	DB  *gorm.DB
	RDB *redis.Client
}

// NewData creates data resources.
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(logger)
	dbConf := c.GetDatabase()
	db, err := gorm.Open(mysql.Open(dbConf.GetSource()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})
	if err != nil {
		return nil, nil, err
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.MerchantProfile{},
		&model.BloggerProfile{},
		&model.Order{},
		&model.OrderApplication{},
	); err != nil {
		return nil, nil, err
	}
	redisConf := c.GetRedis()
	rdb := redis.NewClient(&redis.Options{
		Addr:         redisConf.GetAddr(),
		ReadTimeout:  durationOrZero(redisConf.GetReadTimeout()),
		WriteTimeout: durationOrZero(redisConf.GetWriteTimeout()),
	})
	cleanup := func() {
		helper.Info("closing the data resources")
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		_ = rdb.Close()
	}
	return &Data{DB: db, RDB: rdb}, cleanup, nil
}

func durationOrZero(d interface{ AsDuration() time.Duration }) time.Duration {
	if d == nil {
		return 0
	}
	return d.AsDuration()
}
