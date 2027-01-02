package captcha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSiteverify(t *testing.T) {
	var gotSecret, gotResponse string
	status, body := http.StatusOK, `{"success":true}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("请求方式不符: %s %s", r.Method, r.Header.Get("Content-Type"))
		}
		gotSecret, gotResponse = r.PostFormValue("secret"), r.PostFormValue("response")
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	defer srv.Close()
	v := &Siteverify{Endpoint: srv.URL, Client: srv.Client()}
	ctx := context.Background()

	if !v.Verify(ctx, "s", "r") || gotSecret != "s" || gotResponse != "r" {
		t.Fatalf("应校验通过并提交 secret 与 response: %q %q", gotSecret, gotResponse)
	}
	for _, c := range []struct {
		status int
		body   string
	}{
		{http.StatusOK, `{"success":false,"error-codes":["invalid-input-response"]}`},
		{http.StatusOK, `not json`},
		{http.StatusInternalServerError, `{"success":true}`},
	} {
		status, body = c.status, c.body
		if v.Verify(ctx, "s", "r") {
			t.Fatalf("%d %s 应校验失败", c.status, c.body)
		}
	}
	status, body = http.StatusOK, `{"success":true}`
	if v.Verify(ctx, "", "r") || v.Verify(ctx, "s", "") {
		t.Fatal("缺少密钥或验证结果时应直接失败")
	}
	if (&Siteverify{Endpoint: "http://127.0.0.1:1", Client: srv.Client()}).Verify(ctx, "s", "r") {
		t.Fatal("网络错误应校验失败")
	}
	if NewReCaptcha().Endpoint != DefaultEndpoint || NewTurnstile().Endpoint != TurnstileEndpoint {
		t.Fatal("默认地址不符")
	}
}
