package alerts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	wxPusherAlias = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,31}$`)
	wxPusherToken = regexp.MustCompile(`^SPT_[A-Za-z0-9_-]+$`)
)

// ValidWxPusherAlias accepts only the public suffix of a server-side recipient setting.
func ValidWxPusherAlias(alias string) bool {
	return wxPusherAlias.MatchString(alias)
}

type wxPusherResult struct {
	Code    int             `json:"code"`
	Success json.RawMessage `json:"success"`
}

func (r wxPusherResult) accepted() bool {
	return r.Code == 1000 && (r.Success == nil || string(r.Success) == "true")
}

// SendWxPusherAlert sends only a fixed status, never monitor names, URLs or diagnostics.
func SendWxPusherAlert(alias, status string) error {
	return sendWxPusherAlert(alias, status, nil)
}

func sendWxPusherAlert(alias, status string, transport http.RoundTripper) error {
	if !ValidWxPusherAlias(alias) {
		return errors.New("invalid WxPusher recipient alias")
	}

	token := strings.TrimSpace(os.Getenv("UPSTAT_WXPUSHER_SPT_" + alias))
	if !wxPusherToken.MatchString(token) {
		return errors.New("WxPusher recipient is missing or invalid")
	}

	content := "Upstat: monitor status changed."
	switch status {
	case "green":
		content = "Upstat: a monitor is UP."
	case "red":
		content = "Upstat: a monitor is DOWN."
	}

	body, err := json.Marshal(map[string]any{"spt": token, "content": content, "contentType": 1})
	if err != nil {
		return errors.New("could not encode WxPusher alert")
	}
	client := http.Client{
		Timeout:       10 * time.Second,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Post("https://wxpusher.zjiecode.com/api/send/message/simple-push", "application/json", bytes.NewReader(body))
	if err != nil {
		return errors.New("WxPusher request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("WxPusher returned HTTP %d", resp.StatusCode)
	}

	const limit = 16 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	var reply struct {
		wxPusherResult
		Data []wxPusherResult `json:"data"`
	}
	if err != nil || len(data) > limit || json.Unmarshal(data, &reply) != nil {
		return errors.New("invalid WxPusher response")
	}
	if !reply.accepted() || len(reply.Data) != 1 || !reply.Data[0].accepted() {
		return errors.New("WxPusher did not confirm acceptance for this recipient")
	}
	return nil
}
