package settings

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
)

func TestNetSettingsCDNHostName(t *testing.T) {
	cfg := &config.Config{}
	r := httptest.NewRequest("GET", "http://lbp.example.com/api/LBP_XML/network_settings.nws", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	NetSettingsHandler(cfg)(w, r)

	body := w.Body.String()
	if !strings.Contains(body, "\nCDNHostName lbp.example.com\n") {
		t.Errorf("CDNHostName isn't the request's host name:\n%s", body)
	}
	if strings.Contains(body, cdnHostPlaceholder) {
		t.Error("the placeholder was left in")
	}

	cfg.GameAPI.ExternalURL = "https://lbp.example.org/api/LBP_XML"
	w = httptest.NewRecorder()
	NetSettingsHandler(cfg)(w, r)
	if !strings.Contains(w.Body.String(), "\nCDNHostName lbp.example.org\n") {
		t.Error("CDNHostName isn't the configured external URL's host name")
	}

	cfg.GameAPI.CDNHostName = "cdn.example.org"
	w = httptest.NewRecorder()
	NetSettingsHandler(cfg)(w, r)
	if !strings.Contains(w.Body.String(), "\nCDNHostName cdn.example.org\n") {
		t.Error("CDNHostName doesn't use its own setting over the external URL")
	}
}
