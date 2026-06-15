package ip

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

var services = []string{
	"https://api.ipify.org",
	"https://ifconfig.me/ip",
	"https://icanhazip.com",
}

var client = &http.Client{Timeout: 10 * time.Second}

// GetPublic fetches the public IP by trying multiple services in order.
func GetPublic() (string, error) {
	var errs []string
	for _, url := range services {
		ip, err := fetch(url)
		if err == nil && ip != "" {
			return ip, nil
		}
		errs = append(errs, fmt.Sprintf("%s: %v", url, err))
	}
	return "", fmt.Errorf("all services failed: %s", strings.Join(errs, "; "))
}

func fetch(url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	buf := make([]byte, 64)
	n, _ := resp.Body.Read(buf)
	ip := strings.TrimSpace(string(buf[:n]))
	if ip == "" {
		return "", fmt.Errorf("empty response")
	}
	return ip, nil
}
