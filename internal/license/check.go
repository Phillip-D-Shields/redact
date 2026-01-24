package license

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const (
	lsEndpoint = "https://api.lemonsqueezy.com/v1/licenses/activate"
)

func Validate() bool {
    if _, err := os.Stat(".license_ok"); err == nil {
        return true
    }

    keyData, err := os.ReadFile("license.key")
    if err != nil {
        fmt.Println("--------------------------------------------------")
        fmt.Println("🔒 Pro Feature Locked")
        fmt.Println("--------------------------------------------------")
        fmt.Println("[!] Error: 'license.key' file not found.")
        fmt.Println("    Please place your key in this folder.")
        return false
    }
    licenseKey := strings.TrimSpace(string(keyData))

    fmt.Println("--------------------------------------------------")
    fmt.Println("🔑 First Run: Verifying License...")

    if verifyOnline(licenseKey) {
        fmt.Println("✅ License Verified! Offline token created.")
        fmt.Println("--------------------------------------------------")
        _ = os.WriteFile(".license_ok", []byte("valid"), 0644)
        return true
    }
    
    fmt.Println("--------------------------------------------------")
    return false
}

func verifyOnline(key string) bool {
	reqBody, _ := json.Marshal(map[string]string{
		"license_key": key,
		"instance_name": "Redact_Desktop_App", 
	})

	resp, err := http.Post(lsEndpoint, "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		fmt.Printf("[!] Network Error verifying license: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if strings.Contains(string(body), `"activated":true`) {
		return true
	}
	
	if strings.Contains(string(body), "error") {
		fmt.Printf("[!] License Rejected: Invalid or Expired Key.\n")
	}
	
	return false
}