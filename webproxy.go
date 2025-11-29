// --------------------------------------------------
// PUQcloud WebProxy
// Author: Ruslan Polovyi <ruslan@polovyi.com>
// Website: https://puqcloud.com
// This file is part of the PUQcloud project.
// --------------------------------------------------
package main

import (
	"fmt"
	"webproxy/nginx"
	"webproxy/system"

	"github.com/gin-gonic/gin"
)

var SystemInfoMain = system.SystemInfo{}
var NginxInfoMain = nginx.NginxInfo{}

func main() {

	// Parse CLI flags
	cfg := ParseFlags()

	// Example usage of parsed config
	fmt.Println("PUQcloud IP:", cfg.PuqcloudIP)
	fmt.Println("API Key:", cfg.ApiKey)
	fmt.Println("Port:", cfg.Port)
	fmt.Println("Debug:", cfg.Debug)

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	SystemInfoMain.GetInfo()

	// System -----------------------------------------------------
	r.GET("system/status", AuthMiddleware(cfg), SystemStatus(cfg))

	// Nginx -----------------------------------------------------
	r.GET("nginx/status", AuthMiddleware(cfg), NginxStatus(cfg))

	r.PUT("nginx/deploy/main_config", AuthMiddleware(cfg), NginxDeployMainConfig(cfg))

	r.PUT("nginx/deploy/service_config", AuthMiddleware(cfg), NginxDeployServiceConfig(cfg))

	r.DELETE("nginx/deploy/service_config", AuthMiddleware(cfg), NginxRemoveServiceConfig(cfg))

	r.DELETE("nginx/deploy/service_configs", AuthMiddleware(cfg), NginxRemoveServiceConfigs(cfg))

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"status": "error",
			"errors": []string{"Route not found"},
		})
	})

	fmt.Println("[INFO] Starting server on:", cfg.Port)
	r.Run(fmt.Sprintf(":%d", cfg.Port))
}
