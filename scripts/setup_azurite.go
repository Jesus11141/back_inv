package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

func main() {
	// Azurite default connection string
	connectionString := "DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:10000/devstoreaccount1;"

	// Allow override via environment variable
	if envConnStr := os.Getenv("AZURE_STORAGE_CONNECTION_STRING"); envConnStr != "" {
		connectionString = envConnStr
	}

	// Create a client
	client, err := azblob.NewClientFromConnectionString(connectionString, nil)
	if err != nil {
		log.Fatalf("Failed to create Azure Blob client: %v", err)
	}

	ctx := context.Background()

	// Step 1: Create containers
	fmt.Println("=== Creating Containers ===")
	containers := []string{
		"documents",
		"signeddocuments",
		"approveddocuments",
		"signatures",
	}

	containersCreated := 0
	containersSkipped := 0

	for _, containerName := range containers {
		fmt.Printf("Checking container: %s...", containerName)

		_, err := client.CreateContainer(ctx, containerName, &azblob.CreateContainerOptions{
			Access: to.Ptr(azblob.PublicAccessTypeBlob),
		})

		if err != nil {
			if isContainerAlreadyExists(err) {
				fmt.Printf(" already exists, skipping\n")
				containersSkipped++
				continue
			}
			log.Fatalf("\nFailed to create container %s: %v", containerName, err)
		}

		fmt.Printf(" created successfully\n")
		containersCreated++
	}

	// Step 2: Upload test files
	fmt.Println("\n=== Uploading Test Files ===")
	filesToUpload := []struct {
		sourcePath    string
		containerName string
		blobName      string
		description   string
	}{
		{
			sourcePath:    "test_stubs/test001.xml",
			containerName: "myfacturas",
			blobName:      "test001.xml",
			description:   "Unsigned XML document",
		},
		{
			sourcePath:    "test_stubs/signed-test-002.xml",
			containerName: "myfacturas",
			blobName:      "signed-test-002.xml",
			description:   "Signed XML document",
		},
		{
			sourcePath:    "test_stubs/keyStore.p12",
			containerName: "myfacturas",
			blobName:      "keyStore.p12",
			description:   "PKCS12 signature file",
		},
	}

	uploadedCount := 0
	skippedCount := 0

	for _, file := range filesToUpload {
		fmt.Printf("Uploading %s to %s/%s...", file.description, file.containerName, file.blobName)

		// Read file content
		content, err := os.ReadFile(file.sourcePath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf(" file not found, skipping\n")
				skippedCount++
				continue
			}
			fmt.Printf(" error reading file: %v, skipping\n", err)
			skippedCount++
			continue
		}

		// Upload to blob storage
		blobClient := client.ServiceClient().NewContainerClient(file.containerName).NewBlockBlobClient(file.blobName)

		_, err = blobClient.UploadBuffer(ctx, content, &azblob.UploadBufferOptions{})
		if err != nil {
			fmt.Printf(" error uploading: %v, skipping\n", err)
			skippedCount++
			continue
		}

		fmt.Printf(" uploaded successfully (%d bytes)\n", len(content))
		uploadedCount++
	}

	// Summary
	fmt.Println("\n=== Setup Complete ===")
	fmt.Printf("Containers:\n")
	fmt.Printf("  - Created: %d\n", containersCreated)
	fmt.Printf("  - Already existed: %d\n", containersSkipped)
	fmt.Printf("  - Total: %d\n", len(containers))
	fmt.Printf("\nFiles:\n")
	fmt.Printf("  - Uploaded: %d\n", uploadedCount)
	if skippedCount > 0 {
		fmt.Printf("  - Skipped: %d\n", skippedCount)
	}
	fmt.Printf("  - Total: %d\n", len(filesToUpload))

	fmt.Println("\n📦 Container structure:")
	for _, container := range containers {
		fmt.Printf("  📁 %s/\n", container)
		for _, file := range filesToUpload {
			if file.containerName == container {
				if _, err := os.Stat(file.sourcePath); err == nil {
					fmt.Printf("     └─ %s\n", file.blobName)
				}
			}
		}
	}

	fmt.Println("\n✅ Azurite setup completed successfully!")
}

// isContainerAlreadyExists checks if the error indicates the container already exists
func isContainerAlreadyExists(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return strings.Contains(errMsg, "ContainerAlreadyExists") ||
		strings.Contains(errMsg, "The specified container already exists")
}
