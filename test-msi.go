# Windows MSI Extraction Test Code
# Copy this code to a file named `test-msi.go` on your Windows machine

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// TestMsiExtraction extracts a Windows MSI file to the specified destination directory
func TestMsiExtraction(msiPath, destDir string) error {
	// Check if we're on Windows
	if runtime.GOOS != "windows" {
		return fmt.Errorf("MSI extraction is only supported on Windows")
	}

	// Check if msiexec command is available
	if _, err := exec.LookPath("msiexec"); err != nil {
		return fmt.Errorf("msiexec command not found: %w", err)
	}

	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Use msiexec to extract the MSI file
	// /a for administrative install (extract without installing)
	// /qn for quiet mode with no UI
	cmd := exec.Command("msiexec", "/a", msiPath, "/qn", "TARGETDIR="+destDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("msiexec extraction failed: %w, output: %s", err, string(output))
	}

	return nil
}

func main() {
	fmt.Println("🔧 Windows MSI Extraction Test")
	fmt.Println("================================")
	
	// Check if we're on Windows
	if runtime.GOOS != "windows" {
		fmt.Printf("❌ This test is designed for Windows. Current OS: %s\n", runtime.GOOS)
		os.Exit(1)
	}
	
	fmt.Printf("✅ Running on Windows (%s)\n", runtime.GOOS)
	
	// Check if msiexec is available
	if _, err := exec.LookPath("msiexec"); err != nil {
		fmt.Println("❌ msiexec command not found. This is required for MSI extraction.")
		os.Exit(1)
	}
	fmt.Println("✅ msiexec command found")
	
	// Check command line arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run test-msi.go <msi-file> <extract-dir>")
		fmt.Println("Example: go run test-msi.go AWSCLIV2-2.28.11.msi ./extracted")
		os.Exit(1)
	}
	
	msiPath := os.Args[1]
	extractDir := os.Args[2]
	
	// Check if MSI file exists
	if _, err := os.Stat(msiPath); err != nil {
		fmt.Printf("❌ MSI file not found: %s\n", msiPath)
		os.Exit(1)
	}
	fmt.Printf("✅ MSI file found: %s\n", msiPath)
	
	// Extract the MSI
	fmt.Printf("🔄 Extracting MSI to: %s\n", extractDir)
	if err := TestMsiExtraction(msiPath, extractDir); err != nil {
		fmt.Printf("❌ MSI extraction failed: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("✅ MSI extraction completed successfully!")
	
	// List extracted contents
	fmt.Println("\n📁 Extracted contents:")
	listExtractedContents(extractDir, 0)
	
	// Look for AWS CLI executables
	fmt.Println("\n🔍 Looking for AWS CLI executables...")
	searchForAWSExecutables(extractDir)
}

func listExtractedContents(dir string, depth int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("⚠️  Warning: Could not read directory: %v\n", err)
		return
	}
	
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}
	
	for _, entry := range entries {
		info := "📄"
		if entry.IsDir() {
			info = "📁"
		}
		fmt.Printf("%s%s %s\n", indent, info, entry.Name())
		
		// Only go 2 levels deep to avoid overwhelming output
		if entry.IsDir() && depth < 2 {
			listExtractedContents(filepath.Join(dir, entry.Name()), depth+1)
		}
	}
}

func searchForAWSExecutables(dir string) {
	// Common locations for AWS CLI executables
	possiblePaths := []string{
		filepath.Join(dir, "Amazon", "AWSCLIV2", "aws.exe"),
		filepath.Join(dir, "AWSCLIV2", "aws.exe"),
		filepath.Join(dir, "aws.exe"),
	}
	
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			fmt.Printf("✅ Found AWS CLI executable: %s\n", path)
			
			// Try to get version
			cmd := exec.Command(path, "--version")
			if output, err := cmd.Output(); err == nil {
				fmt.Printf("📋 Version: %s", string(output))
			} else {
				fmt.Printf("⚠️  Could not get version: %v\n", err)
			}
			return
		}
	}
	
	fmt.Println("❌ AWS CLI executable not found in expected locations")
}

# ========================================
# INSTRUCTIONS FOR WINDOWS MACHINE:
# ========================================
#
# 1. Download the AWS CLI MSI:
#    curl -O "https://awscli.amazonaws.com/AWSCLIV2-2.28.11.msi"
#    or use PowerShell:
#    Invoke-WebRequest -Uri "https://awscli.amazonaws.com/AWSCLIV2-2.28.11.msi" -OutFile "AWSCLIV2-2.28.11.msi"
#
# 2. Copy the code above to a file named `test-msi.go`
#
# 3. Run the test:
#    go run test-msi.go AWSCLIV2-2.28.11.msi ./extracted
#
# 4. Check the extracted contents and look for AWS CLI executables
#
# This will test our MSI extraction logic without requiring the full codebase!
