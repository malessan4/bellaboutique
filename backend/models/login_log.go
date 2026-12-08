package models

import "gorm.io/gorm"

type LoginLog struct {
	gorm.Model
	Email     string `json:"email" gorm:"index"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	Status    string `json:"status"` // "success", "failed", "locked"
	Reason    string `json:"reason"`
}
