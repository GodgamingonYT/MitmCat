package main

import "testing"

func TestYuukiRewriteTarget(t *testing.T) {
	tests := []struct {
		name   string
		host   string
		want   string
		wantOK bool
	}{
		{name: "hoyoverse root", host: "hoyoverse.com", want: "ps.yuuki.me", wantOK: true},
		{name: "hoyoverse subdomain", host: "sdk-os-static.hoyoverse.com", want: "ps.yuuki.me", wantOK: true},
		{name: "mihoyo uppercase with port", host: "API-TAKUMI.MIHOYO.COM:443", want: "ps.yuuki.me", wantOK: true},
		{name: "yuanshen subdomain", host: "dispatch.yuanshen.com", want: "ps.yuuki.me", wantOK: true},
		{name: "starrails root", host: "starrails.com", want: "ps.yuuki.me", wantOK: true},
		{name: "bhsr subdomain", host: "prod.bhsr.com", want: "ps.yuuki.me", wantOK: true},
		{name: "evilmihoyocom no match", host: "evilmihoyocom", want: "", wantOK: false},
		{name: "evilmihoyo dot no match", host: "evilmihoyo.com", want: "", wantOK: false},
		{name: "yostarplat root", host: "yostarplat.com", want: "nebula.yuuki.me", wantOK: true},
		{name: "yostarplat subdomain", host: "login.yostarplat.com", want: "nebula.yuuki.me", wantOK: true},
		{name: "stellasora subdomain", host: "api.stellasora.global", want: "nebula.yuuki.me", wantOK: true},
		{name: "unrelated host", host: "example.com", want: "", wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := yuukiRewriteTarget(tc.host)
			if ok != tc.wantOK || got != tc.want {
				t.Fatalf("yuukiRewriteTarget(%q) = (%q, %v), want (%q, %v)", tc.host, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}
