package osc

import (
	"os"
	"regexp"

	"log/slog"

	"github.com/zalando/go-keyring"
)

type OscInfo struct {
	TenantId    string
	InstanceId  string
	Environment string
}

func IsEncoreOscUrl(url string) (bool, OscInfo) {

	re := regexp.MustCompile("https://(?P<tenant>[a-zA-Z_0-9])-(?P<instance>[a-zA-Z_0-9]).encore.(?P<environment>[a-zA-Z_0-9]).osaas.io")
	matches := re.FindStringSubmatch(url)
	if len(matches) == 0 {
		return false, OscInfo{}
	}
	return true, OscInfo{
		TenantId:    matches[1],
		InstanceId:  matches[2],
		Environment: matches[3],
	}
}

func GetPat(tenantId string, environment string) (string, error) {
	pat, ok := os.LookupEnv("OSC_PAT")
	if ok {
		slog.Debug("using PAT from OSC_PAT environment variable")
		return pat, nil
	}
	pat, ok = os.LookupEnv("OSC_PAT_" + tenantId + "_" + environment)
	if ok {
		slog.Debug("using PAT from OSC_PAT_" + tenantId + "_" + environment + " environment variable")
		return pat, nil
	}
	secret, err := keyring.Get("encore-tui", tenantId+"_"+environment)
	if err != nil {
		return "", err
	}
	slog.Debug("using PAT from keyring")
	return secret, nil

}
