package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sambhavdwivediofficial/Hostd/control-plane/internal/ssl"
)

type SSLService struct {
	caddyAdminAPI string
	httpClient    *http.Client
}

func NewSSLService(caddyAdminAPI string) *SSLService {
	return &SSLService{caddyAdminAPI: caddyAdminAPI, httpClient: &http.Client{}}
}

func (s *SSLService) Status(hostname string) ssl.CertStatus {
	return ssl.CheckStatus(hostname)
}

func routeID(domainID string) string {
	return "hostd-route-" + domainID
}

func (s *SSLService) AddSite(ctx context.Context, domainID, hostname, upstream string) error {
	route := map[string]interface{}{
		"@id":   routeID(domainID),
		"match": []map[string][]string{{"host": {hostname}}},
		"handle": []map[string]interface{}{
			{
				"handler": "reverse_proxy",
				"upstreams": []map[string]string{
					{"dial": upstream},
				},
			},
		},
	}

	body, err := json.Marshal(route)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/config/apps/http/servers/srv0/routes", s.caddyAdminAPI)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach caddy admin api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("caddy admin api rejected route with status %d", resp.StatusCode)
	}

	return nil
}

func (s *SSLService) RemoveSite(ctx context.Context, domainID string) error {
	url := fmt.Sprintf("%s/id/%s", s.caddyAdminAPI, routeID(domainID))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach caddy admin api: %w", err)
	}
	defer resp.Body.Close()

	return nil
}
