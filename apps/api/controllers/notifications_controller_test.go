package controllers

import (
	"encoding/json"
	"testing"

	"github.com/chamanbravo/upstat/dto"
	"github.com/chamanbravo/upstat/models"
)

func TestWxPusherChannel(t *testing.T) {
	t.Setenv("UPSTAT_WXPUSHER_SPT_OPS", "")
	for _, tc := range []struct {
		provider, alias, webhook string
		valid                    bool
	}{
		{"WxPusher", "OPS", "", true},
		{"WxPusher", "", "", false},
		{"WxPusher", "SPT_example", "", false},
		{"WxPusher", "OPS", "https://example.invalid/", false},
		{"Discord", "OPS", "https://example.invalid/", false},
		{"Discord", "", "https://example.invalid/", true},
		{"Unknown", "", "", false},
	} {
		channel := &dto.NotificationCreateIn{
			Name: "Alerts", Provider: tc.provider,
			Data: dto.NotificationData{WxPusherAlias: tc.alias, WebhookUrl: tc.webhook},
		}
		if (len(validateNotificationChannel(channel)) == 0) != tc.valid {
			t.Errorf("unexpected validation result for %s", tc.provider)
		}
		if !tc.valid {
			continue
		}
		data, err := json.Marshal(channel.Data)
		var saved models.NotificationData
		if err != nil || json.Unmarshal(data, &saved) != nil || saved.WxPusherAlias != tc.alias || saved.WebhookUrl != tc.webhook {
			t.Errorf("channel data did not round trip for %s", tc.provider)
		}
	}
}
