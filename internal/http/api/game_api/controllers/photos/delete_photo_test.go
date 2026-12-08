package photos

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeletePhotoInvalid(t *testing.T) {
	for _, id := range []string{"", "0", "-1", "x"} {
		r := httptest.NewRequest(http.MethodPost, "/deletePhoto/"+id, nil)
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		DeletePhotoHandler()(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("deletePhoto/%s = %d", id, w.Code)
		}
	}
}
