package handler

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type ServiceConfig struct {
	URL     string `yaml:"url"`
	Timeout string `yaml:"timeout"`
}

type ProxyHandler struct {
	services map[string]ServiceConfig
	client   *http.Client
}

func NewProxyHandler() *ProxyHandler {
	services := make(map[string]ServiceConfig)

	services["auth"] = ServiceConfig{
		URL:     getEnv("D3_AUTH_SERVICE_URL", "http://localhost:8081"),
		Timeout: "30s",
	}
	services["smtp"] = ServiceConfig{
		URL:     getEnv("D3_SMTP_SERVICE_URL", "http://localhost:8082"),
		Timeout: "30s",
	}
	services["queue"] = ServiceConfig{
		URL:     getEnv("D3_QUEUE_SERVICE_URL", "http://localhost:8083"),
		Timeout: "30s",
	}
	services["domain"] = ServiceConfig{
		URL:     getEnv("D3_DOMAIN_SERVICE_URL", "http://localhost:8084"),
		Timeout: "30s",
	}
	services["transactional"] = ServiceConfig{
		URL:     getEnv("D3_TRANSACTIONAL_SERVICE_URL", "http://localhost:8085"),
		Timeout: "30s",
	}
	services["marketing"] = ServiceConfig{
		URL:     getEnv("D3_MARKETING_SERVICE_URL", "http://localhost:8086"),
		Timeout: "30s",
	}

	timeout := 30 * time.Second

	return &ProxyHandler{
		services: services,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (p *ProxyHandler) Forward(serviceName, path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		service, exists := p.services[serviceName]
		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "service not found"})
			return
		}

		url := service.URL + path

		var body io.Reader
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
				return
			}
			body = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequest(c.Request.Method, url, body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request"})
			return
		}

		req.Header = make(http.Header)
		for key, values := range c.Request.Header {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}

		resp, err := p.client.Do(req)
		if err != nil {
			log.Printf("Error forwarding to %s: %v", serviceName, err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "service unavailable"})
			return
		}
		defer resp.Body.Close()

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read response"})
			return
		}

		for key, values := range resp.Header {
			for _, value := range values {
				c.Header(key, value)
			}
		}

		c.Status(resp.StatusCode)
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), respBody)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
