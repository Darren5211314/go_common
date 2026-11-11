package dproxy

import "testing"

func TestParseProxyLine(t *testing.T) {
	cases := []struct {
		line          string
		defaultScheme string
		want          string
		wantErr       bool
	}{
		{line: "1.2.3.4:8080", defaultScheme: "http", want: "http://1.2.3.4:8080"},
		{line: "socks5://1.2.3.4:1080", defaultScheme: "http", want: "socks5://1.2.3.4:1080"},
		{line: "socks5h://1.2.3.4:1080", defaultScheme: "http", want: "socks5://1.2.3.4:1080"},
		{line: "user:pass@1.2.3.4:8080", defaultScheme: "http", want: "http://user:pass@1.2.3.4:8080"},
		{line: "  1.2.3.4:8080/path?q=1  ", defaultScheme: "http", want: "http://1.2.3.4:8080"},
		{line: "", defaultScheme: "http", wantErr: true},
		{line: "# comment", defaultScheme: "http", wantErr: true},
		{line: "ftp://1.2.3.4:21", defaultScheme: "http", wantErr: true},
	}
	for _, one := range cases {
		got, err := parseProxyLine(one.line, one.defaultScheme)
		if one.wantErr {
			if err == nil {
				t.Fatalf("parseProxyLine(%q) 期望错误，实际=%q", one.line, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseProxyLine(%q) 错误: %v", one.line, err)
		}
		if got != one.want {
			t.Fatalf("parseProxyLine(%q)=%q，期望 %q", one.line, got, one.want)
		}
	}
}

func TestProxyKey(t *testing.T) {
	key := proxyKey("HTTP://User:Pass@1.2.3.4:8080")
	if key != "http://User:Pass@1.2.3.4:8080" {
		t.Fatalf("proxyKey=%q", key)
	}
	if proxyKey("http://1.2.3.4:8080") != proxyKey("http://1.2.3.4:8080/") {
		t.Fatal("同主机不同路径应得到相同 key")
	}
}
