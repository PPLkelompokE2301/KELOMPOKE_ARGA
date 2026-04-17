// Author: Aura
// PBI: KF-15
// Sprint: Sprint 2
package models

import "time"

type Rating struct {
	ID             uint `gorm:"primaryKey"`
	Nilai          float64
	TotalPenilaian int
	Komentar       string
	ClientID       uint
	CreatedAt      time.Time
}
