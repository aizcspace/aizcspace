// Package client provides ADB client for virtual phone control
package client

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ADBClient provides ADB command interface
type ADBClient struct {
	timeout time.Duration
}

// NewADBClient creates a new ADB client
func NewADBClient() *ADBClient {
	return &ADBClient{
		timeout: 30 * time.Second,
	}
}

// SetTimeout sets the command timeout
func (c *ADBClient) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}

// run executes an ADB command
func (c *ADBClient) run(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "adb", args...)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("adb command failed: %w, stderr: %s", err, errOut.String())
	}

	return out.String(), nil
}

// runWithSerial executes an ADB command with device serial
func (c *ADBClient) runWithSerial(serial string, args ...string) (string, error) {
	fullArgs := append([]string{"-s", serial}, args...)
	return c.run(fullArgs...)
}

// Devices lists connected devices
func (c *ADBClient) Devices() ([]DeviceInfo, error) {
	output, err := c.run("devices", "-l")
	if err != nil {
		return nil, err
	}

	var devices []DeviceInfo
	lines := strings.Split(output, "\n")
	for _, line := range lines[1:] { // Skip header
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		device := DeviceInfo{
			Serial: parts[0],
			State:  parts[1],
		}

		// Parse additional info
		for i := 2; i < len(parts); i++ {
			kv := strings.SplitN(parts[i], ":", 2)
			if len(kv) == 2 {
				switch kv[0] {
				case "product":
					device.Product = kv[1]
				case "model":
					device.Model = kv[1]
				case "device":
					device.Device = kv[1]
				case "transport_id":
					device.TransportID = kv[1]
				}
			}
		}

		devices = append(devices, device)
	}

	return devices, nil
}

// DeviceInfo represents ADB device information
type DeviceInfo struct {
	Serial      string
	State       string
	Product     string
	Model       string
	Device      string
	TransportID string
}

// Connect connects to a device over network
func (c *ADBClient) Connect(host string, port int) error {
	address := fmt.Sprintf("%s:%d", host, port)
	_, err := c.run("connect", address)
	return err
}

// Disconnect disconnects from a device
func (c *ADBClient) Disconnect(host string, port int) error {
	address := fmt.Sprintf("%s:%d", host, port)
	_, err := c.run("disconnect", address)
	return err
}

// Shell executes a shell command on the device
func (c *ADBClient) Shell(serial string, command string) (string, error) {
	return c.runWithSerial(serial, "shell", command)
}

// Tap performs a tap action
func (c *ADBClient) Tap(serial string, x, y int) error {
	_, err := c.runWithSerial(serial, "shell", "input", "tap",
		strconv.Itoa(x), strconv.Itoa(y))
	return err
}

// Swipe performs a swipe action
func (c *ADBClient) Swipe(serial string, x1, y1, x2, y2 int, duration int) error {
	args := []string{
		"shell", "input", "swipe",
		strconv.Itoa(x1), strconv.Itoa(y1),
		strconv.Itoa(x2), strconv.Itoa(y2),
	}
	if duration > 0 {
		args = append(args, strconv.Itoa(duration))
	}
	_, err := c.runWithSerial(serial, args...)
	return err
}

// InputText inputs text
func (c *ADBClient) InputText(serial string, text string) error {
	// Escape special characters
	text = strings.ReplaceAll(text, " ", "%s")
	_, err := c.runWithSerial(serial, "shell", "input", "text", text)
	return err
}

// PressKey presses a key
func (c *ADBClient) PressKey(serial string, keyCode int) error {
	_, err := c.runWithSerial(serial, "shell", "input", "keyevent",
		strconv.Itoa(keyCode))
	return err
}

// LongPress performs a long press
func (c *ADBClient) LongPress(serial string, x, y int, duration int) error {
	return c.Swipe(serial, x, y, x, y, duration)
}

// Screenshot takes a screenshot
func (c *ADBClient) Screenshot(serial string) ([]byte, error) {
	// Take screenshot and save to device
	_, err := c.runWithSerial(serial, "shell", "screencap", "-p", "/data/local/tmp/screenshot.png")
	if err != nil {
		return nil, err
	}

	// Pull screenshot from device
	output, err := c.runWithSerial(serial, "exec-out", "cat", "/data/local/tmp/screenshot.png")
	if err != nil {
		return nil, err
	}

	// Clean up
	c.runWithSerial(serial, "shell", "rm", "/data/local/tmp/screenshot.png")

	return []byte(output), nil
}

// InstallApp installs an APK
func (c *ADBClient) InstallApp(serial string, apkPath string) error {
	_, err := c.runWithSerial(serial, "install", "-r", apkPath)
	return err
}

// UninstallApp uninstalls an app
func (c *ADBClient) UninstallApp(serial string, packageName string) error {
	_, err := c.runWithSerial(serial, "uninstall", packageName)
	return err
}

// LaunchApp launches an app
func (c *ADBClient) LaunchApp(serial string, packageName string, activity string) error {
	var component string
	if activity != "" {
		component = fmt.Sprintf("%s/%s", packageName, activity)
	} else {
		component = packageName
	}
	_, err := c.runWithSerial(serial, "shell", "am", "start", "-n", component)
	return err
}

// StopApp stops an app
func (c *ADBClient) StopApp(serial string, packageName string) error {
	_, err := c.runWithSerial(serial, "shell", "am", "force-stop", packageName)
	return err
}

// ClearAppData clears app data
func (c *ADBClient) ClearAppData(serial string, packageName string) error {
	_, err := c.runWithSerial(serial, "shell", "pm", "clear", packageName)
	return err
}

// GrantPermission grants a permission
func (c *ADBClient) GrantPermission(serial string, packageName string, permission string) error {
	_, err := c.runWithSerial(serial, "shell", "pm", "grant", packageName, permission)
	return err
}

// RevokePermission revokes a permission
func (c *ADBClient) RevokePermission(serial string, packageName string, permission string) error {
	_, err := c.runWithSerial(serial, "shell", "pm", "revoke", packageName, permission)
	return err
}

// GetScreenSize gets the screen size
func (c *ADBClient) GetScreenSize(serial string) (width, height int, err error) {
	output, err := c.runWithSerial(serial, "shell", "wm", "size")
	if err != nil {
		return 0, 0, err
	}

	// Parse output: "Physical size: 1080x1920"
	parts := strings.Split(output, " ")
	if len(parts) < 3 {
		return 0, 0, fmt.Errorf("unexpected output format: %s", output)
	}

	size := strings.TrimSpace(parts[len(parts)-1])
	dims := strings.Split(size, "x")
	if len(dims) != 2 {
		return 0, 0, fmt.Errorf("unexpected size format: %s", size)
	}

	width, err = strconv.Atoi(dims[0])
	if err != nil {
		return 0, 0, err
	}

	height, err = strconv.Atoi(dims[1])
	if err != nil {
		return 0, 0, err
	}

	return width, height, nil
}

// IsAppInstalled checks if an app is installed
func (c *ADBClient) IsAppInstalled(serial string, packageName string) (bool, error) {
	output, err := c.runWithSerial(serial, "shell", "pm", "list", "packages", packageName)
	if err != nil {
		return false, err
	}
	return strings.Contains(output, packageName), nil
}

// GetAppVersion gets the app version
func (c *ADBClient) GetAppVersion(serial string, packageName string) (string, error) {
	output, err := c.runWithSerial(serial, "shell", "dumpsys", "package", packageName, "|", "grep", "versionName")
	if err != nil {
		return "", err
	}

	// Parse version from output
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "versionName=") {
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}

	return "", fmt.Errorf("version not found")
}

// GetPermissions gets all granted permissions for an app
func (c *ADBClient) GetPermissions(serial string, packageName string) ([]string, error) {
	output, err := c.runWithSerial(serial, "shell", "dumpsys", "package", packageName)
	if err != nil {
		return nil, err
	}

	var permissions []string
	lines := strings.Split(output, "\n")
	inGranted := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "grantedPermissions:") {
			inGranted = true
			continue
		}
		if inGranted {
			if line == "" || !strings.HasPrefix(line, "android.permission.") {
				// End of granted permissions block
				if line != "" && !strings.HasPrefix(line, "android.permission.") {
					inGranted = false
				}
				continue
			}
			perm := strings.TrimSpace(line)
			if perm != "" {
				permissions = append(permissions, perm)
			}
		}
	}

	// Fallback: try pm list permissions for the package
	if len(permissions) == 0 {
		output, err = c.runWithSerial(serial, "shell", "pm", "dump", packageName, "|", "grep", "android.permission.")
		if err == nil {
			lines = strings.Split(output, "\n")
			seen := make(map[string]bool)
			for _, line := range lines {
				line = strings.TrimSpace(line)
				// Extract permission names
				if idx := strings.Index(line, "android.permission."); idx >= 0 {
					rest := line[idx:]
					// Take until space or colon
					parts := strings.Fields(rest)
					if len(parts) > 0 {
						perm := strings.TrimSuffix(parts[0], ":")
						if strings.HasPrefix(perm, "android.permission.") && !seen[perm] {
							seen[perm] = true
							permissions = append(permissions, perm)
						}
					}
				}
			}
		}
	}

	return permissions, nil
}
