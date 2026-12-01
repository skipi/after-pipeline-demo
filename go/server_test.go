package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEvalLocalized(t *testing.T) {
	mux := newMux(newServer())
	cases := map[string]string{"": "1,234.5", "de-DE,de;q=0.9": "1.234,5"}
	for lang, want := range cases {
		req := httptest.NewRequest("GET", "/eval?expr=1000%2B234.5", nil)
		req.Header.Set("Accept-Language", lang)
		rec := do(t, mux, req)
		var got result
		json.NewDecoder(rec.Body).Decode(&got)
		if rec.Code != http.StatusOK || got.Result != 1234.5 || got.Formatted != want {
			t.Errorf("Accept-Language %q: %d %+v, want formatted %q", lang, rec.Code, got, want)
		}
	}
}

func TestEvalBadExpression(t *testing.T) {
	rec := do(t, newMux(newServer()), httptest.NewRequest("GET", "/eval?expr=1%2B", nil))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", rec.Code)
	}
}

func TestBatch(t *testing.T) {
	body := "expressions:\n  - 1 + 1\n  - 2 * (3 + 4)\n  - 1 / 0\n"
	rec := do(t, newMux(newServer()), httptest.NewRequest("POST", "/batch", strings.NewReader(body)))
	var got []result
	json.NewDecoder(rec.Body).Decode(&got)
	if len(got) != 3 || got[0].Result != 2 || got[1].Result != 14 || got[2].Error == "" {
		t.Errorf("got %+v", got)
	}
}

func TestFormula(t *testing.T) {
	body := `{"formula": "price * qty * (1 + tax)", "vars": {"price": 10, "qty": 3, "tax": 0.5}}`
	rec := do(t, newMux(newServer()), httptest.NewRequest("POST", "/formula", strings.NewReader(body)))
	var got struct{ Result float64 }
	json.NewDecoder(rec.Body).Decode(&got)
	if rec.Code != http.StatusOK || got.Result != 45 {
		t.Errorf("got %d %+v, want 45", rec.Code, got)
	}
	rec = do(t, newMux(newServer()), httptest.NewRequest("POST", "/formula", strings.NewReader(`{"formula": "price *"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("bad formula: got %d, want 400", rec.Code)
	}
}

func TestEvalReceipt(t *testing.T) {
	s := newServer()
	rec := do(t, newMux(s), httptest.NewRequest("GET", "/eval?expr=2*21", nil))
	var got result
	json.NewDecoder(rec.Body).Decode(&got)
	parts := strings.Split(got.Receipt, ".")
	if len(parts) != 3 {
		t.Fatalf("receipt %q is not a JWT", got.Receipt)
	}
	mac := hmac.New(sha256.New, s.receiptKey)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if !hmac.Equal(sig, mac.Sum(nil)) {
		t.Error("receipt signature does not verify")
	}
	claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
	if !bytes.Contains(claims, []byte(`"result":42`)) {
		t.Errorf("claims %s lack the result", claims)
	}
}

func TestHistoryProto(t *testing.T) {
	mux := newMux(newServer())
	do(t, mux, httptest.NewRequest("GET", "/eval?expr=6*7", nil))
	rec := do(t, mux, httptest.NewRequest("GET", "/history.pb", nil))
	data, _ := io.ReadAll(rec.Body)
	var list structpb.ListValue
	if err := proto.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	items := list.AsSlice()
	if len(items) != 1 || items[0].(map[string]any)["result"] != 42.0 {
		t.Errorf("got %v", items)
	}
}

func TestPage(t *testing.T) {
	cases := []struct {
		query string
		code  int
		want  string
	}{
		{"", http.StatusOK, `<button class="submit" type="submit">Calculate</button>`},
		{"?a=6&op=mul&b=7", http.StatusOK, "Result: <strong>42</strong>"},
		{"?a=1.5&op=add&b=2", http.StatusOK, "Result: <strong>3.5</strong>"},
		{"?a=1&op=sub&b=3", http.StatusOK, "Result: <strong>-2</strong>"},
		{"?a=1&op=div&b=4", http.StatusOK, "Result: <strong>0.25</strong>"},
		{"?a=1&op=div&b=0", http.StatusBadRequest, "division by zero"},
		{"?a=x&op=add&b=1", http.StatusBadRequest, "first number is not a number"},
		{"?a=1&op=add&b=", http.StatusBadRequest, "second number is not a number"},
		{"?a=1&op=pow&b=2", http.StatusBadRequest, "unknown operation"},
		{"?a=%3Cscript%3E&op=add&b=1", http.StatusBadRequest, `value="&lt;script&gt;"`},
	}
	mux := newMux(newServer())
	for _, c := range cases {
		rec := do(t, mux, httptest.NewRequest("GET", "/"+c.query, nil))
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("GET /%s: %d, want %d and %q in\n%s", c.query, rec.Code, c.code, c.want, rec.Body.String())
		}
	}
	if rec := do(t, mux, httptest.NewRequest("GET", "/?a=2&op=mul&b=3", nil)); !strings.Contains(rec.Body.String(), `<option value="mul" selected>`) {
		t.Error("the chosen operation is not kept selected")
	}
	if rec := do(t, mux, httptest.NewRequest("GET", "/missing", nil)); rec.Code != http.StatusNotFound {
		t.Errorf("GET /missing: %d, want 404", rec.Code)
	}
}
