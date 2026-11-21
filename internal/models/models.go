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
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not null" json:"name"`
	Price        float64   `gorm:"not null" json:"price"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	OpenTime     string    `gorm:"size:5;default:'10:00'" json:"open_time"`     // Format "HH:MM"
	CloseTime    string    `gorm:"size:5;default:'21:00'" json:"close_time"`    // Format "HH:MM"
	SlotDuration int       `gorm:"default:10" json:"slot_duration"`             // Durasi sesi dalam menit
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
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

type Queue struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	BookingID   uint      `gorm:"not null" json:"booking_id"`
	MachineID   uint      `gorm:"not null" json:"machine_id"`
	QueueNumber int       `gorm:"not null" json:"queue_number"`
	QueueDate   string    `gorm:"type:date;not null" json:"queue_date"` // Format "YYYY-MM-DD"
	Status      string    `gorm:"size:50;default:'waiting'" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Report struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Type        string    `gorm:"size:50;not null" json:"type"` // misal: "income"
	Price       int       `gorm:"not null" json:"price"`
	Description string    `gorm:"type:text" json:"description"`
	BookingID   uint      `gorm:"not null" json:"booking_id"`
	UserID      *uint     `json:"user_id"` // Nullable jika booking mandiri oleh customer
	CreatedAt   time.Time `json:"created_at"`
}