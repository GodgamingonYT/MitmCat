package main

import "strings"

const (
	yuukiPSTarget     = "ps.yuuki.me"
	yuukiNebulaTarget = "nebula.yuuki.me"
)

var yuukiPSDomains = [...]string{
	"hoyoverse.com",
	"mihoyo.com",
	"yuanshen.com",
	"starrails.com",
	"bhsr.com",
}

var yuukiNebulaDomains = [...]string{
	"yostarplat.com",
	"stellasora.global",
}

func matchesDomainSuffix(host string, domains []string) bool {
	for _, d := range domains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func yuukiRewriteTarget(host string) (string, bool) {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.IndexByte(h, ':'); i >= 0 {
		h = h[:i]
	}
	if h == "" {
		return "", false
	}
	if matchesDomainSuffix(h, yuukiPSDomains[:]) {
		return yuukiPSTarget, true
	}
	if matchesDomainSuffix(h, yuukiNebulaDomains[:]) {
		return yuukiNebulaTarget, true
	}
	return "", false
}
