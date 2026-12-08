package utils

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGameAPIURL(t *testing.T) {
	request := func(url, forwardedProto string, withTLS bool) *http.Request {
		r := httptest.NewRequest("GET", url, nil)
		if forwardedProto != "" {
			r.Header.Set("X-Forwarded-Proto", forwardedProto)
		}
		if withTLS {
			r.TLS = &tls.ConnectionState{}
		}
		return r
	}

	tests := []struct {
		name     string
		external string
		request  *http.Request
		want     string
	}{
		{"configured", "https://lbp.example.com/api/LBP_XML", request("http://10.0.0.1:10060/api/LBP_XML/login", "", false), "https://lbp.example.com/api/LBP_XML"},
		{"configured with a trailing slash", "https://lbp.example.com/api/LBP_XML/", request("http://10.0.0.1:10060/", "", false), "https://lbp.example.com/api/LBP_XML"},
		{"plain HTTP, port kept", "", request("http://lbp.example.com:10060/api/LBP_XML/network_settings.nws", "", false), "http://lbp.example.com:10060/api/LBP_XML"},
		{"behind an HTTPS proxy", "", request("http://lbp.example.com/api/LBP_XML/login", "https", false), "https://lbp.example.com/api/LBP_XML"},
		{"direct TLS", "", request("https://lbp.example.com/api/LBP_XML/login", "", true), "https://lbp.example.com/api/LBP_XML"},
		{"unknown forwarded scheme ignored", "", request("http://lbp.example.com/api/LBP_XML/login", "javascript", false), "http://lbp.example.com/api/LBP_XML"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := GameAPIURL(test.external, test.request); got != test.want {
				t.Errorf("GameAPIURL() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestGameAPIHostName(t *testing.T) {
	withPort := httptest.NewRequest("GET", "http://lbp.example.com:10060/api/LBP_XML/network_settings.nws", nil)
	if got := GameAPIHostName("", withPort); got != "lbp.example.com" {
		t.Errorf("from the request: %q, want lbp.example.com", got)
	}
	if got := GameAPIHostName("https://lbp.example.org:8443/api/LBP_XML", withPort); got != "lbp.example.org" {
		t.Errorf("from the external URL: %q, want lbp.example.org", got)
	}
}
