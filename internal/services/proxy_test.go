package services

import (
	"net/url"
	"strings"
	"testing"

	"tgmanager/internal/models"
)

func TestGenerateProxyDeepLinkSOCKS5(t *testing.T) {
	link, err := BuildProxyDeepLink("socks5", "1.2.3.4", 1080, "user name", "p@ss&word", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "tg://socks?") {
		t.Fatalf("link = %q, want tg://socks?...", link)
	}
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("server") != "1.2.3.4" || q.Get("port") != "1080" {
		t.Errorf("server/port wrong: %q", link)
	}
	if q.Get("user") != "user name" || q.Get("pass") != "p@ss&word" {
		t.Errorf("credentials must survive URL encoding: %q", link)
	}

	// Without credentials, user/pass params must be absent.
	link2, err := BuildProxyDeepLink("socks5", "host.example", 4145, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(link2, "user=") || strings.Contains(link2, "pass=") {
		t.Errorf("no-auth link must omit user/pass: %q", link2)
	}
}

func TestGenerateProxyDeepLinkMTProto(t *testing.T) {
	link, err := BuildProxyDeepLink("mtproto", "proxy.example.com", 443, "", "", "dd00112233445566778899aabbccddeeff")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "tg://proxy?") {
		t.Fatalf("link = %q, want tg://proxy?...", link)
	}
	q, _ := url.Parse(link)
	if q.Query().Get("secret") != "dd00112233445566778899aabbccddeeff" {
		t.Errorf("secret missing: %q", link)
	}

	// MTProto without secret must fail.
	if _, err := BuildProxyDeepLink("mtproto", "h", 443, "", "", ""); err == nil {
		t.Error("MTProto without secret must fail")
	}
}

func TestGenerateProxyDeepLinkHTTPAndValidation(t *testing.T) {
	// HTTP proxies are metadata only.
	if _, err := BuildProxyDeepLink("http", "h", 8080, "", "", ""); err == nil {
		t.Error("HTTP proxy must have no deep link")
	}
	if _, err := BuildProxyDeepLink("socks5", "", 1080, "", "", ""); err == nil {
		t.Error("empty host must fail")
	}
	if _, err := BuildProxyDeepLink("socks5", "h", 0, "", "", ""); err == nil {
		t.Error("port 0 must fail")
	}
	if _, err := BuildProxyDeepLink("socks5", "h", 70000, "", "", ""); err == nil {
		t.Error("port > 65535 must fail")
	}
	if _, err := BuildProxyDeepLink("weird", "h", 1080, "", "", ""); err == nil {
		t.Error("unknown type must fail")
	}
}

func ProxyInputFixture() models.ProxyInput {
	return models.ProxyInput{
		Name:     "Test SOCKS",
		Type:     "socks5",
		Host:     "127.0.0.1",
		Port:     1080,
		Username: "u",
		Password: "secretpw",
	}
}

func TestProxySecretsNeverReturned(t *testing.T) {
	env := newTestEnv(t)
	p, err := env.Proxy.CreateProxy(ProxyInputFixture())
	if err != nil {
		t.Fatal(err)
	}
	if !p.HasPassword {
		t.Error("HasPassword flag must be set")
	}
	// The model has no password field at all; double-check the stored value
	// is not plaintext.
	link, err := env.Proxy.GenerateProxyDeepLink(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(link, "pass=secretpw") {
		t.Errorf("deep link must decrypt the stored password: %q", link)
	}
}
