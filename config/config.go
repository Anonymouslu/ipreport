package config

import (
	"log"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration.
type Config struct {
	ServerURL         string `yaml:"server_url"`
	ClientName        string `yaml:"client_name"`
	ReportInterval    int    `yaml:"report_interval"`
	HeartbeatInterval int    `yaml:"heartbeat_interval"`

	mu       sync.RWMutex
	path     string
	stopCh   chan struct{}
	callback func()
}

// Load reads config from path, applies defaults, and starts file watching.
func Load(path string) (*Config, error) {
	c := &Config{
		path: path,
	}
	if err := c.reload(); err != nil {
		return nil, err
	}
	c.watch()
	return c, nil
}

// OnReload registers a callback invoked when config file changes.
func (c *Config) OnReload(fn func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.callback = fn
}

// ServerURL returns the configured server URL.
func (c *Config) ServerURLVal() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ServerURL
}

// ClientName returns the configured client name.
func (c *Config) ClientNameVal() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ClientName
}

// ReportIntervalSec returns the report interval in seconds.
func (c *Config) ReportIntervalSec() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ReportInterval <= 0 {
		return 300
	}
	return c.ReportInterval
}

// HeartbeatIntervalSec returns the heartbeat interval in seconds.
func (c *Config) HeartbeatIntervalSec() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.HeartbeatInterval <= 0 {
		return 1800
	}
	return c.HeartbeatInterval
}

// SetServerURL updates the server URL and persists.
func (c *Config) SetServerURL(v string) error {
	c.mu.Lock()
	c.ServerURL = v
	c.mu.Unlock()
	return c.save()
}

// SetClientName updates the client name and persists.
func (c *Config) SetClientName(v string) error {
	c.mu.Lock()
	c.ClientName = v
	c.mu.Unlock()
	return c.save()
}

// SetReportInterval updates the report interval and persists.
func (c *Config) SetReportInterval(v int) error {
	c.mu.Lock()
	c.ReportInterval = v
	c.mu.Unlock()
	return c.save()
}

// SetHeartbeatInterval updates the heartbeat interval and persists.
func (c *Config) SetHeartbeatInterval(v int) error {
	c.mu.Lock()
	c.HeartbeatInterval = v
	c.mu.Unlock()
	return c.save()
}

// Path returns the config file path.
func (c *Config) Path() string {
	return c.path
}

// Stop stops the file watcher.
func (c *Config) Stop() {
	if c.stopCh != nil {
		close(c.stopCh)
	}
}

func (c *Config) reload() error {
	data, err := os.ReadFile(c.path)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return yaml.Unmarshal(data, c)
}

func (c *Config) save() error {
	c.mu.RLock()
	data, err := yaml.Marshal(c)
	c.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0644)
}

func (c *Config) watch() {
	c.stopCh = make(chan struct{})
	go func() {
		var lastMod time.Time
		if fi, err := os.Stat(c.path); err == nil {
			lastMod = fi.ModTime()
		}
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-c.stopCh:
				return
			case <-ticker.C:
				fi, err := os.Stat(c.path)
				if err != nil {
					continue
				}
				if fi.ModTime().After(lastMod) {
					lastMod = fi.ModTime()
					if err := c.reload(); err != nil {
						log.Printf("[ipreport] config reload error: %v", err)
						continue
					}
					log.Printf("[ipreport] config reloaded")
					c.mu.RLock()
					cb := c.callback
					c.mu.RUnlock()
					if cb != nil {
						cb()
					}
				}
			}
		}
	}()
}
