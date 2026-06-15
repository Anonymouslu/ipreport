package reporter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

const version = "1.0.0"

// Payload is the JSON body sent to the server.
type Payload struct {
	ClientID   string `json:"clientId"`
	Hostname   string `json:"hostname"`
	ClientName string `json:"clientName"`
	IP         string `json:"ip"`
	Timestamp  string `json:"timestamp"`
	Version    string `json:"version"`
}

// Report sends the current IP to the configured server.
// Returns the reported IP on success.
func Report(serverURL, clientName, currentIP string) (string, *Payload, error) {
	hostname, _ := os.Hostname()
	clientID := getMAC()

	if currentIP == "" {
		return "", nil, fmt.Errorf("no IP provided")
	}

	payload := &Payload{
		ClientID:   clientID,
		Hostname:   hostname,
		ClientName: clientName,
		IP:         currentIP,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Version:    version,
	}
	if clientName == "" {
		payload.ClientName = hostname
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", nil, fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, serverURL, bytes.NewReader(body))
	if err != nil {
		return "", nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", nil, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	log.Printf("[ipreport] reported %s → %s", currentIP, serverURL)
	return currentIP, payload, nil
}

func getMAC() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "unknown"
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.HardwareAddr == nil {
			continue
		}
		mac := iface.HardwareAddr.String()
		if mac != "" && iface.Flags&net.FlagLoopback == 0 {
			return mac
		}
	}
	return "unknown"
}
