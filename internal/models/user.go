package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserRole string

const (
	RoleCustomer       UserRole = "customer"
	RoleStationManager UserRole = "station_manager"
	RoleAdmin          UserRole = "admin"
)

type User struct {
	Base
	Name          string     `gorm:"not null;size:100"               json:"name"`
	Email         string     `gorm:"uniqueIndex;not null;size:255"   json:"email"`
	Phone         string     `gorm:"uniqueIndex;not null;size:15"    json:"phone"`
	PasswordHash  string     `gorm:"not null"                        json:"-"`
	Role          UserRole   `gorm:"type:varchar(20);not null;default:'customer'" json:"role"`
	IsActive      bool       `gorm:"not null;default:true"           json:"is_active"`
	WalletBalance float64    `gorm:"type:decimal(10,2);default:0"   json:"wallet_balance"`
	StationID     *string    `gorm:"type:uuid"                       json:"station_id,omitempty"` // for station managers
	LastLoginAt   *time.Time `                                      json:"last_login_at,omitempty"`

	// Associations
	Tickets       []Ticket       `gorm:"foreignKey:UserID"  json:"-"`
	SOSAlerts     []SOSAlert     `gorm:"foreignKey:UserID"  json:"-"`
	RefreshTokens []RefreshToken `gorm:"foreignKey:UserID" json:"-"`
}

func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

type RefreshToken struct {
	Base
	UserID    string    `gorm:"type:uuid;not null;index" json:"user_id"`
	Token     string    `gorm:"uniqueIndex;not null"     json:"token"`
	ExpiresAt time.Time `gorm:"not null"                 json:"expires_at"`
	Revoked   bool      `gorm:"default:false"            json:"revoked"`
	User      User      `gorm:"foreignKey:UserID"        json:"-"`
}
