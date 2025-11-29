// --------------------------------------------------
// PUQcloud WebProxy
// Author: Ruslan Polovyi <ruslan@polovyi.com>
// Website: https://puqcloud.com
// This file is part of the PUQcloud project.
// --------------------------------------------------
package nginx

import (
	"bufio"
	"fmt"
	"net"
	"os/exec"
	"strings"
)

type NginxInfo struct {
	Status     string   `json:"status"`      // active, inactive, failed
	Version    string   `json:"version"`     // nginx version
	ActiveConn string   `json:"active_conn"` // Active connections
	Accepted   string   `json:"accepted"`    // Accepted connections
	Handled    string   `json:"handled"`     // Handled connections
	Requests   string   `json:"requests"`    // Total requests
	Reading    string   `json:"reading"`     // Reading
	Writing    string   `json:"writing"`     // Writing
	Waiting    string   `json:"waiting"`     // Waiting
	Errors     []string `json:"errors"`
}

func (ni *NginxInfo) GetInfo() {
	ni.Errors = []string{}

	if err := ni.getVersion(); err != nil {
		ni.Errors = append(ni.Errors, err.Error())
	}

	if err := ni.getStatus(); err != nil {
		ni.Errors = append(ni.Errors, err.Error())
	}

	if err := ni.getStubStatusUnix(); err != nil {
		ni.Errors = append(ni.Errors, err.Error())
	}
}

func (ni *NginxInfo) getVersion() error {
	out, err := exec.Command("nginx", "-v").CombinedOutput()
	if err != nil {
		ni.Version = "unknown"
		return fmt.Errorf("cannot get nginx version: %v", err)
	}

	str := string(out)
	if strings.Contains(str, "nginx version:") {
		ver := strings.TrimSpace(strings.Split(str, ":")[1])
		ver = strings.TrimPrefix(ver, "nginx/")
		ni.Version = ver
		return nil
	}

	ni.Version = "unknown"
	return fmt.Errorf("cannot parse nginx version")
}

func (ni *NginxInfo) getStatus() error {
	out, err := exec.Command("systemctl", "is-active", "nginx").CombinedOutput()
	status := strings.TrimSpace(string(out))

	if status == "" {
		ni.Status = "unknown"
		return fmt.Errorf("empty nginx status output")
	}

	ni.Status = status

	if status == "inactive" || status == "failed" || status == "unknown" {
		return fmt.Errorf("nginx is not active (status: %s)", status)
	}

	if err != nil {
		return fmt.Errorf("cannot get nginx status: %v", err)
	}

	return nil
}

func (ni *NginxInfo) getStubStatusUnix() error {
	conn, err := net.Dial("unix", "/var/run/nginx.sock")
	if err != nil {
		return fmt.Errorf("cannot connect to nginx unix socket: %v", err)
	}
	defer conn.Close()

	req := "GET /nginx_status HTTP/1.0\r\nHost: localhost\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		return fmt.Errorf("failed to write to socket: %v", err)
	}

	scanner := bufio.NewScanner(conn)
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) < 4 {
		return fmt.Errorf("invalid stub_status response")
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "Active connections:") {
			ni.ActiveConn = strings.TrimSpace(strings.Split(line, ":")[1])
		} else if strings.HasPrefix(line, "Reading:") {
			fields := strings.Fields(line)
			if len(fields) >= 6 {
				ni.Reading = fields[1]
				ni.Writing = fields[3]
				ni.Waiting = fields[5]
			}
		} else if strings.Count(line, " ") >= 2 && !strings.Contains(line, ":") {
			fields := strings.Fields(line)
			if len(fields) == 3 {
				ni.Accepted = fields[0]
				ni.Handled = fields[1]
				ni.Requests = fields[2]
			}
		}
	}

	return nil
}
