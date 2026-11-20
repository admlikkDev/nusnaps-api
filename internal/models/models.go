package models

import (
	"time"

	"gorm.io/datatypes"
)

type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varhcar(255);unique;not null" json:"username"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"`
	Role      string    `gorm:"type:varhcar(255);unique;not null" json:"role"`
	Token     *string   `gorm:"type:varchar(255)" json:"token,omitempty"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

type Machine struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"unique;not null"`
	IsActive  *bool     `json:"is_active" gorm:"default:true"`
	Price     int       `json:"price" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

type RedeemCode struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Code          string    `json:"code" gorm:"unique;not null"`
	DiscountType  string    `json:"discount_type" gorm:"not null"`
	DiscountValue int       `json:"discount_value" gorm:"not null"`
	MaxUses       int       `json:"max_uses" gorm:"not null"`
	UsedCount     int       `json:"used_count" gorm:"default:0;not null"`
	IsActive      *bool     `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
	ExpiredAt     time.Time `json:"expired_at"`
}

type Frame struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"unique;not null"`
	ImageUrl  string         `json:"image_url" gorm:"not null"`
	Slots     datatypes.JSON `json:"slots" gorm:"type:json";default:null`
	Size      string         `json:"size" gorm:"not null"`
	IsActive  *bool          `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
}

type Booking struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	BookingCode   string     `json:"booking_code" gorm:"unique;not null"`
	MachineID     uint       `json:"machine_id" gorm:"not null"`
	FrameID       *uint      `json:"frame_id"`       // Nullable, bisa dipilih nanti saat sesi foto
	RedeemCodeID  *uint      `json:"redeem_code_id"` // Nullable, opsional saat booking
	TotalPrice    int        `json:"total_price" gorm:"not null"`
	PrintCopies   int        `json:"print_copies" gorm:"default:2;not null"`
	PaymentMethod string     `json:"payment_method" gorm:"default:'qris'"`
	PaymentURL    string     `json:"payment_url" gorm:"type:text"`
	PaymentStatus string     `json:"payment_status" gorm:"default:'pending'"` // pending, paid, expired, failed
	PaidAt        *time.Time `json:"paid_at"`
	Status        string     `json:"status" gorm:"default:'booked'"` // booked, active, completed, cancelled
	ActiveAt      time.Time  `json:"active_at" gorm:"not null"`
	DeactiveAt    time.Time  `json:"deactive_at" gorm:"not null"`
	CreatedAt     time.Time  `json:"created_at"`
}