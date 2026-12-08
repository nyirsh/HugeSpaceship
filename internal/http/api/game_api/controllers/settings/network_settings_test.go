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
	if !strings.Contains(body, "\nCDNHostName https://lbp.example.com/api/LBP_XML\n") {
		t.Errorf("CDNHostName isn't the request's game API URL:\n%s", body)
	}
	if strings.Contains(body, cdnHostPlaceholder) {
		t.Error("the placeholder was left in")
	}

	cfg.GameAPI.ExternalURL = "https://lbp.example.org/api/LBP_XML"
	w = httptest.NewRecorder()
	NetSettingsHandler(cfg)(w, r)
	if !strings.Contains(w.Body.String(), "\nCDNHostName https://lbp.example.org/api/LBP_XML\n") {
		t.Error("CDNHostName doesn't use the configured external URL")
	}

	cfg.GameAPI.CDNHostName = "https://cdn.example.org/lbp/"
	w = httptest.NewRecorder()
	NetSettingsHandler(cfg)(w, r)
	if !strings.Contains(w.Body.String(), "\nCDNHostName https://cdn.example.org/lbp\n") {
		t.Error("CDNHostName doesn't use its own setting over the external URL")
	}
}
