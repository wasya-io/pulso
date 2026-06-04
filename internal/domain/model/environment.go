package model

import "time"

// Environment は環境ごとの Variable セットを管理する
type Environment struct {
	ID        string     `json:"id"`        // UUID v4
	Name      string     `json:"name"`      // ユニーク、環境名
	Variables []Variable `json:"variables"` // IsSecret=false のみ JSON に保存
	IsActive  bool       `json:"isActive"`  // アクティブな環境かどうか
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}
