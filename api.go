// --------------------------------------------------
// PUQcloud WebProxy
// Author: Ruslan Polovyi <ruslan@polovyi.com>
// Website: https://puqcloud.com
// This file is part of the PUQcloud project.
// --------------------------------------------------
package main

import (
	"fmt"
	"net/http"
	"strings"
	"webproxy/nginx"

	"github.com/gin-gonic/gin"
)

// System ---------------------------------------------------------------
func SystemStatus(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		SystemInfoMain.GetInfo()
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   SystemInfoMain,
		})
	}
}

// Nginx ---------------------------------------------------------------
func NginxStatus(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		NginxInfoMain.GetInfo()
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   NginxInfoMain,
		})
	}
}

func NginxDeployMainConfig(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Config string `json:"config"` // base64 nginx.conf
			Reload bool   `json:"reload"`
		}

		errorsList := []string{}

		if err := c.ShouldBindJSON(&req); err != nil {
			errorsList = append(errorsList, "bad request")
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "error",
				"errors": errorsList,
			})
			return
		}

		if req.Config == "" {
			errorsList = append(errorsList, "config empty")
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "error",
				"errors": errorsList,
			})
			return
		}

		// Deploy main nginx.conf
		if err := nginx.DeployMainConfig(req.Config, req.Reload); err != nil {
			errorsList = append(errorsList, err.Error())
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "error",
				"errors": errorsList,
			})
			return
		}

		// Success
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "main config deployed and nginx restarted",
		})
	}
}

func NginxDeployServiceConfig(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Filename string `json:"filename"`
			Domain   string `json:"domain"`
			Config   string `json:"config"`
			SSLCert  string `json:"ssl_certificate"`
			SSLKey   string `json:"ssl_certificate_key"`
			Reload   bool   `json:"reload"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{"bad request"},
			})
			return
		}

		if req.Config == "" {
			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{"config empty"},
			})
			return
		}

		if err := nginx.DeployServiceConf(
			req.Domain,
			req.Filename,
			req.Config,
			req.SSLCert,
			req.SSLKey,
			req.Reload,
		); err != nil {

			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{err.Error()},
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "service config deployed",
		})
	}
}

func NginxRemoveServiceConfig(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Filename string `json:"filename"`
			Domain   string `json:"domain"`
			Reload   bool   `json:"reload"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{"bad request"},
			})
			return
		}

		if err := nginx.RemoveServiceConf(
			req.Domain,
			req.Filename,
			req.Reload,
		); err != nil {

			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{err.Error()},
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "service config removed",
		})
	}
}

func NginxRemoveServiceConfigs(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Reload bool `json:"reload"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{"bad request"},
			})
			return
		}

		if err := nginx.RemoveServiceConfs(
			req.Reload,
		); err != nil {

			c.JSON(400, gin.H{
				"status": "error",
				"errors": []string{err.Error()},
			})
			return
		}

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "service configs removed",
		})
	}
}

// ======================================================================
func AuthMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !authorizeRequest(c, cfg) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status": "error",
				"errors": []string{"Unauthorized"},
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func authorizeRequest(c *gin.Context, cfg *Config) bool {

	clientIP := c.GetHeader("X-Forwarded-For")
	if clientIP == "" {
		clientIP = c.GetHeader("X-Real-IP")
	}
	if clientIP == "" {
		clientIP = c.ClientIP()
	}

	if strings.Contains(clientIP, ",") {
		clientIP = strings.TrimSpace(strings.Split(clientIP, ",")[0])
	}

	apiKey := c.GetHeader("X-API-Key")
	if apiKey == "" {
		apiKey = c.Query("api_key")
		if cfg.Debug {
			fmt.Printf("[DEBUG] API key found in query parameter\n")
		}
	} else if cfg.Debug {
		fmt.Printf("[DEBUG] API key found in header\n")
	}

	if cfg.Debug {
		if apiKey != "" {
			fmt.Printf("[DEBUG] API key length: %d characters\n", len(apiKey))
		} else {
			fmt.Printf("[DEBUG] No API key provided\n")
		}
	}

	if apiKey != cfg.ApiKey {
		fmt.Printf("[ERROR] Authentication failed for IP %s - invalid API key\n", clientIP)
		if cfg.Debug {
			fmt.Printf("[DEBUG] Expected key length: %d, received key length: %d\n",
				len(cfg.ApiKey), len(apiKey))
		}
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"errors": []string{"Invalid API Key"},
		})
		return false
	}

	if cfg.Debug {
		fmt.Printf("[DEBUG] Checking IP authorization: client=%s, allowed=%s\n",
			clientIP, cfg.PuqcloudIP)
	}

	if clientIP != cfg.PuqcloudIP {
		fmt.Printf("[ERROR] IP authorization failed - forbidden access from %s (expected %s)\n",
			clientIP, cfg.PuqcloudIP)
		if cfg.Debug {
			fmt.Printf("[DEBUG] X-Forwarded-For: %s\n", c.GetHeader("X-Forwarded-For"))
			fmt.Printf("[DEBUG] X-Real-IP: %s\n", c.GetHeader("X-Real-IP"))
		}
		c.JSON(http.StatusForbidden, gin.H{
			"status": "error",
			"errors": []string{"Forbidden IP"},
		})
		return false
	}

	fmt.Printf("[INFO] Authorization passed for %s\n", clientIP)
	return true
}
