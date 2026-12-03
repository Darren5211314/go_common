package dnetwork

import (
	"encoding/json"
	"testing"
)

func TestSM4EnvelopeRoundTrip(t *testing.T) {
	key := "257beb4752265d82d1ada668ea7f017b"
	iv := "58d096e6175bcae1511c133b6244d739"
	plain := []byte(`{"Action":"GetToken","Time":1730000000,"Status":84661}`)

	enc, err := encryptBody("sm4", plain, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal(enc, &env); err != nil {
		t.Fatal(err)
	}
	if env.A == "" || env.B == "" {
		t.Fatalf("bad envelope: %+v", env)
	}
	if env.B != signA(env.A, key) {
		t.Fatalf("sign mismatch")
	}

	dec, err := decryptBody("sm4", enc, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	if string(dec) != string(plain) {
		t.Fatalf("roundtrip mismatch: %s", dec)
	}
}

func TestAESEnvelopeRoundTrip(t *testing.T) {
	key := "0123456789abcdef0123456789abcdef"
	iv := "0123456789abcdef"
	plain := []byte(`{"Action":"GetAppNotice","Time":1,"Status":10001}`)
	enc, err := encryptBody("aes", plain, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := decryptBody("aes", enc, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	if string(dec) != string(plain) {
		t.Fatalf("got %s", dec)
	}
}

func TestPlainPassthrough(t *testing.T) {
	plain := []byte(`{"a":1}`)
	enc, err := encryptBody("plain", plain, "", "")
	if err != nil || string(enc) != string(plain) {
		t.Fatalf("plain encrypt: %v %s", err, enc)
	}
	dec, err := decryptBody("plain", plain, "", "")
	if err != nil || string(dec) != string(plain) {
		t.Fatalf("plain decrypt: %v %s", err, dec)
	}
}

func TestConfigResolve(t *testing.T) {
	cfg := Config{
		ServerURL:    "https://network.darren8.com/api/client?appKey=app_6bd6dd06f26b6adb",
		CryptoType:   "sm4",
		CryptoKeySm4: "257beb4752265d82d1ada668ea7f017b",
		CryptoIvSm4:  "58d096e6175bcae1511c133b6244d739",
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if c.appKey != "app_6bd6dd06f26b6adb" {
		t.Fatalf("appKey=%s", c.appKey)
	}
	if c.crypto.mode != "sm4" {
		t.Fatalf("mode=%s", c.crypto.mode)
	}
}

func TestLiveGetToken(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	raw := []byte(`{
  "serverUrl":"https://network.darren8.com/api/client?appKey=app_6bd6dd06f26b6adb",
  "CryptoType":"sm4",
  "CryptoKeySm4":"257beb4752265d82d1ada668ea7f017b",
  "CryptoIvSm4":"58d096e6175bcae1511c133b6244d739"
}`)
	c, err := NewFromJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	tok := c.GetToken()
	if !tok.IsOK() {
		t.Fatalf("GetToken: code=%d msg=%s", tok.Code, tok.Msg)
	}
	if tok.Data.Token == "" {
		t.Fatal("empty token")
	}
	notice := c.GetAppNotice()
	if !notice.IsOK() {
		t.Fatalf("GetAppNotice: code=%d msg=%s", notice.Code, notice.Msg)
	}
	info := c.GetAppInfo()
	if !info.IsOK() {
		t.Fatalf("GetAppInfo: code=%d msg=%s", info.Code, info.Msg)
	}
}
