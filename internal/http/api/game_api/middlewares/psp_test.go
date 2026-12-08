package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
)

func TestPSPVersionMiddleware(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	restricted := &config.Config{}
	restricted.GameAPI.PSPExeVersions = []string{"exe2"}
	restricted.GameAPI.PSPDataVersions = []string{"data2", "data3"}

	tests := []struct {
		name      string
		cfg       *config.Config
		exe, data string
		want      int
	}{
		{"not PSP, open", &config.Config{}, "", "", 200},
		{"not PSP, restricted", restricted, "", "", 200},
		{"PSP, open", &config.Config{}, "exe1", "data1", 200},
		{"PSP, allowed", restricted, "exe2", "data3", 200},
		{"PSP, old exe", restricted, "exe1", "data2", 403},
		{"PSP, old data", restricted, "exe2", "data1", 403},
		{"PSP, no data header", restricted, "exe2", "", 403},
	}
	for _, test := range tests {
		r := httptest.NewRequest("GET", "/announce", nil)
		if test.exe != "" {
			r.Header.Set(PSPExeHeader, test.exe)
		}
		if test.data != "" {
			r.Header.Set(PSPDataHeader, test.data)
		}
		w := httptest.NewRecorder()
		PSPVersionMiddleware(test.cfg)(ok).ServeHTTP(w, r)

		if w.Code != test.want {
			t.Errorf("%s: got %d, want %d", test.name, w.Code, test.want)
		}
		if test.want == 200 && test.exe != "" &&
			(w.Header().Get(PSPExeHeader) != test.exe || w.Header().Get(PSPDataHeader) != test.data) {
			t.Errorf("%s: version headers not echoed: %q %q", test.name, w.Header().Get(PSPExeHeader), w.Header().Get(PSPDataHeader))
		}
	}
}
