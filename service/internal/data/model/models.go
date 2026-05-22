package model

import (
	"time"

	"gorm.io/gorm"
)

// UserRole 用户角色
type UserRole string

const (
	RoleMerchant UserRole = "merchant"
	RoleBlogger  UserRole = "blogger"
	RoleAdmin    UserRole = "admin"
)

// VerifyStatus 认证状态
type VerifyStatus string

const (
	VerifyPending  VerifyStatus = "pending"
	VerifyApproved VerifyStatus = "approved"
	VerifyRejected VerifyStatus = "rejected"
)

// OrderStatus 商单状态
type OrderStatus string

const (
	OrderDraft      OrderStatus = "draft"
	OrderPublished  OrderStatus = "published"
	OrderInProgress OrderStatus = "in_progress"
	OrderCompleted  OrderStatus = "completed"
	OrderCancelled  OrderStatus = "cancelled"
)

// ApplicationStatus 接单申请状态
type ApplicationStatus string

const (
	AppPending   ApplicationStatus = "pending"
	AppConfirmed ApplicationStatus = "confirmed"
	AppRejected  ApplicationStatus = "rejected"
	AppCompleted ApplicationStatus = "completed"
)

// OrderCategory 商单类别
type OrderCategory string

const (
	CategoryRestaurant OrderCategory = "restaurant"
	CategoryHotel      OrderCategory = "hotel"
	CategoryShopping   OrderCategory = "shopping"
	CategoryBeauty     OrderCategory = "beauty"
	CategoryFitness    OrderCategory = "fitness"
	CategoryTravel     OrderCategory = "travel"
	CategoryOther      OrderCategory = "other"
)

// Platform 社交平台
type Platform string

const (
	PlatformXiaohongshu Platform = "xiaohongshu"
	PlatformDouyin      Platform = "douyin"
	PlatformWeibo       Platform = "weibo"
	PlatformBilibili    Platform = "bilibili"
)

// User 用户表 (商家+博主共用)
type User struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	OpenID    string         `gorm:"uniqueIndex;size:64" json:"open_id"`
	Phone     string         `gorm:"index;size:20" json:"phone"`
	Nickname  string         `gorm:"size:64" json:"nickname"`
	Avatar    string         `gorm:"size:500" json:"avatar"`
	Role      UserRole       `gorm:"size:20;default:blogger" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// MerchantProfile 商家资料
type MerchantProfile struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64         `gorm:"uniqueIndex" json:"user_id"`
	CompanyName string         `gorm:"size:100" json:"company_name"`
	ContactName string         `gorm:"size:50" json:"contact_name"`
	Industry    string         `gorm:"size:50" json:"industry"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// BloggerProfile 博主资料
type BloggerProfile struct {
	ID             uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint64         `gorm:"uniqueIndex" json:"user_id"`
	RealName       string         `gorm:"size:50" json:"real_name"`
	IDCard         string         `gorm:"size:255" json:"-"`
	IDCardFront    string         `gorm:"size:500" json:"id_card_front"`
	IDCardBack     string         `gorm:"size:500" json:"id_card_back"`
	VerifyStatus   VerifyStatus   `gorm:"size:20;default:pending" json:"verify_status"`
	RejectReason   string         `gorm:"size:500" json:"reject_reason"`
	Platform       Platform       `gorm:"size:30" json:"platform"`
	SocialURL      string         `gorm:"size:500" json:"social_url"`
	FollowersCount int64          `json:"followers_count"`
	Bio            string         `gorm:"type:text" json:"bio"`
	Tags           string         `gorm:"size:500" json:"tags"`
	City           string         `gorm:"size:50" json:"city"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// Order 商单
type Order struct {
	ID                   uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	MerchantID           uint64         `gorm:"index" json:"merchant_id"`
	Title                string         `gorm:"size:200" json:"title"`
	Category             OrderCategory  `gorm:"size:30;index" json:"category"`
	City                 string         `gorm:"size:50;index" json:"city"`
	District             string         `gorm:"size:50" json:"district"`
	Address              string         `gorm:"size:300" json:"address"`
	Budget               float64        `json:"budget"`
	Requirements         string         `gorm:"type:text" json:"requirements"`
	ShootingRequirements string         `gorm:"type:text" json:"shooting_requirements"`
	ShootingDeadline     *time.Time     `json:"shooting_deadline"`
	PublishDeadline      *time.Time     `json:"publish_deadline"`
	Platform             Platform       `gorm:"size:30" json:"platform"`
	MinFollowers         int64          `json:"min_followers"`
	Images               string         `gorm:"type:text" json:"images"`
	Status               OrderStatus    `gorm:"size:20;index;default:draft" json:"status"`
	MaxApplicants        int            `gorm:"default:1" json:"max_applicants"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	Merchant     *User              `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Applications []OrderApplication `gorm:"foreignKey:OrderID" json:"applications,omitempty"`
}

// OrderApplication 接单申请
type OrderApplication struct {
	ID           uint64            `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID      uint64            `gorm:"uniqueIndex:idx_order_blogger;index" json:"order_id"`
	BloggerID    uint64            `gorm:"uniqueIndex:idx_order_blogger;index" json:"blogger_id"`
	Status       ApplicationStatus `gorm:"size:20;default:pending" json:"status"`
	MerchantNote string            `gorm:"type:text" json:"merchant_note"`
	BloggerNote  string            `gorm:"type:text" json:"blogger_note"`
	NoteURL      string            `gorm:"size:500" json:"note_url"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	DeletedAt    gorm.DeletedAt    `gorm:"index" json:"-"`

	Order          *Order          `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Blogger        *User           `gorm:"foreignKey:BloggerID" json:"blogger,omitempty"`
	BloggerProfile *BloggerProfile `gorm:"-" json:"blogger_profile,omitempty"`
}
