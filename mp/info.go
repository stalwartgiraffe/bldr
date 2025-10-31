package mp

import (
	"fmt"
	"net"
	"strings"
)

type multipassInfo struct {
	cmd
}

func newMultipassInfo() *multipassInfo {
	return &multipassInfo{
		cmd: *newCmd(),
	}
}

func GetMultipassInfo(name string) (map[string]string, error) {
	return newMultipassInfo().get(name)
}

// TODO discard bespoke parsing
// we can emit the info a structured txt format (yaml, et al)
// multipass info k8s-dev --format yaml
func (g *multipassInfo) get(name string) (map[string]string, error) {
	out, err := g.output(multipass, info, name)
	if err != nil {
		return nil, err
	}
	info := make(map[string]string)
	prevKey := ""
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimSpace(line)
		if len(line) < 1 {
			continue
		}
		if prevKey == ipv4 {
			if containsIPWithOptionalPort(line) {
				info[prevKey] = info[prevKey] + " " + line
				continue
			}
		}
		kv := strings.Split(line, ":")
		if len(kv) != 2 {
			return nil, fmt.Errorf("multipass info returned unexpected output:\n%s", out)
		}
		key, value := strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1])
		info[key] = value
		prevKey = key
	}
	return info, nil
}

func containsIPWithOptionalPort(rawTxt string) bool {
	// Try parsing as host:port first
	ip, _, err := net.SplitHostPort(rawTxt)
	if err == nil {
		return net.ParseIP(ip) != nil
	}

	return net.ParseIP(rawTxt) != nil
}
