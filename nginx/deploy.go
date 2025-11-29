// --------------------------------------------------
// PUQcloud WebProxy
// Author: Ruslan Polovyi <ruslan@polovyi.com>
// Website: https://puqcloud.com
// This file is part of the PUQcloud project.
// --------------------------------------------------

package nginx

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	MainConfigPath = "/etc/nginx/nginx.conf"
	ConfDPath      = "/etc/nginx/conf.d"
	SSLPath        = "/etc/nginx/ssl"
)

// ===============================
// Helper: save base64 → file
// ===============================
func saveBase64(path string, b64 string) error {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return fmt.Errorf("base64 decode error: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write file error (%s): %v", path, err)
	}
	return nil
}

// ===============================
// Validate nginx config
// ===============================
func Validate(path string) error {
	var cmd *exec.Cmd

	if path == "" {
		// Validate full nginx config
		cmd = exec.Command("nginx", "-t")
	} else {
		// Validate specific config file
		cmd = exec.Command("nginx", "-t", "-c", path)
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nginx test failed: %s", string(out))
	}

	return nil
}

// ===============================
// func ColdReload() error {
// 	out, err := exec.Command("systemctl", "restart", "nginx").CombinedOutput()
// 	if err != nil {
// 		return fmt.Errorf("cold reload error: %s", string(out))
// 	}
// 	return nil
// }

func SoftReload() error {
	out, err := exec.Command("nginx", "-s", "reload").CombinedOutput()
	if err != nil {
		return fmt.Errorf("soft reload error: %s", string(out))
	}
	return nil
}

func DeployMainConfig(b64 string, reload bool) error {
	temp := MainConfigPath + ".temp"

	if err := saveBase64(temp, b64); err != nil {
		return err
	}

	if err := Validate(temp); err != nil {
		return err
	}

	if err := os.Rename(temp, MainConfigPath); err != nil {
		return fmt.Errorf("replace nginx.conf error: %v", err)
	}

	if reload {
		// reload nginx
		return SoftReload()
	}
	return nil
}

func DeployServiceConf(domain, filename, confB64, certB64, keyB64 string, reload bool) error {

	// --- 1. SSL ---
	if domain != "" && (certB64 != "" || keyB64 != "") {
		sslDir := fmt.Sprintf("%s/%s", SSLPath, domain)
		os.MkdirAll(sslDir, 0755)

		if certB64 != "" {
			if err := saveBase64(sslDir+"/fullchain.pem", certB64); err != nil {
				return fmt.Errorf("ssl certificate error: %v", err)
			}
		}

		if keyB64 != "" {
			if err := saveBase64(sslDir+"/privkey.pem", keyB64); err != nil {
				return fmt.Errorf("ssl key error: %v", err)
			}
		}
	}

	// --- 2. conf.d ---
	if filename == "" {
		filename = domain + ".conf"
	}

	path := fmt.Sprintf("%s/%s", ConfDPath, filename)

	// write directly to real file
	if err := saveBase64(path, confB64); err != nil {
		return fmt.Errorf("write conf error: %v", err)
	}

	// validate ALL nginx config
	if err := Validate(""); err != nil {
		os.Remove(path)
		return fmt.Errorf("nginx validate error: %v", err)
	}

	if reload {
		// reload nginx
		return SoftReload()
	}
	return nil

}

func RemoveServiceConf(domain, filename string, reload bool) error {

	// --- 1. conf.d ---
	if filename == "" && domain != "" {
		filename = domain + ".conf"
	}
	confPath := fmt.Sprintf("%s/%s", ConfDPath, filename)

	if _, err := os.Stat(confPath); err == nil {
		if err := os.Remove(confPath); err != nil {
			return fmt.Errorf("failed to remove conf: %v", err)
		}
	}

	// --- 2. SSL ---
	if domain != "" {
		sslDir := fmt.Sprintf("%s/%s", SSLPath, domain)
		if _, err := os.Stat(sslDir); err == nil {
			if err := os.RemoveAll(sslDir); err != nil {
				return fmt.Errorf("failed to remove SSL directory: %v", err)
			}
		}
	}

	if reload {
		// reload nginx
		return SoftReload()
	}
	return nil
}

func RemoveServiceConfs(reload bool) error {
	// 1. Clean conf.d except service.conf
	files, err := os.ReadDir(ConfDPath)
	if err != nil {
		return fmt.Errorf("failed to read conf.d: %v", err)
	}

	for _, f := range files {
		name := f.Name()
		if !strings.HasSuffix(name, ".conf") {
			continue
		}
		if name == "service.conf" {
			continue
		}

		path := fmt.Sprintf("%s/%s", ConfDPath, name)
		if err := os.Remove(path); err != nil {
			return fmt.Errorf("failed to remove %s: %v", name, err)
		}
	}

	// 2. Remove everything inside SSL directory
	sslItems, err := os.ReadDir(SSLPath)
	if err != nil {
		return fmt.Errorf("failed to read SSL path: %v", err)
	}

	for _, item := range sslItems {
		itemPath := fmt.Sprintf("%s/%s", SSLPath, item.Name())
		if err := os.RemoveAll(itemPath); err != nil {
			return fmt.Errorf("failed to remove SSL item %s: %v", item.Name(), err)
		}
	}

	// 3. Reload nginx if needed
	if reload {
		return SoftReload()
	}

	return nil
}
