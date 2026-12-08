package admincli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunUsage(t *testing.T) {
	var out bytes.Buffer
	if code := Run(nil, nil, &out); code != 2 || !strings.Contains(out.String(), "set-role") {
		t.Errorf("Run with no command = %d, %q", code, out.String())
	}
}
