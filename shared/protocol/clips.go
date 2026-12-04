package protocol

import "time"

type Clip struct {
	ID        string     `json:"id"`
	DeviceID  string     `json:"deviceId"`
	Kind      string     `json:"kind"`
	Content   string     `json:"content"`
	Hash      string     `json:"hash"`
	Seq       int64      `json:"seq"`
	CreatedAt time.Time  `json:"createdAt"`
	DeleteAt  *time.Time `json:"deletedAt,omitempty"`
}

type CreateClipReq struct {
	Kind    string `json:"kind" validate:"required,oneof=text"`
	Content string `json:"content" validate:"required"`
}

type HistoryResp struct {
	Clips  []Clip `json:"clips"`
	Cursor int64  `json:"cursor"`
}

type SyncResp struct {
	Clips   []Clip `json:"clips"`
	Cursor  int64  `json:"cursor"`
	HasMore bool   `json:"hasMore"`
}
