package models

import (
	"net"
	"strings"
	"time"

	"xelbot.com/reprogl/utils"
)

type Activity struct {
	Addr         net.IP          `json:"ip_addr"`
	UserAgent    string          `json:"user_agent"`
	RequestedURI string          `json:"url"`
	Time         utils.MicroTime `json:"time"`
	IsCDN        bool            `json:"is_cdn"`
	Status       int             `json:"status"`
	FingerPrint  string          `json:"-"`
	LocationID   int             `json:"location_id,omitempty"`
	Duration     time.Duration   `json:"duration"`
	Method       string          `json:"method,omitempty"`
	IsJS         bool            `json:"is_js,omitempty"`
}

func (a *Activity) IsBot() bool {
	return isBot(a.UserAgent)
}

func (a *Activity) IsInternalRequest() bool {
	return strings.HasPrefix(a.RequestedURI, "/_fragment/")
}
