package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/container"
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

	fmt.Println("=== Listing Azure Blob Storage Containers ===\n")

	// List all containers
	pager := client.NewListContainersPager(nil)
	containerCount := 0
	totalBlobCount := 0

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("Failed to list containers: %v", err)
		}

		for _, containerItem := range page.ContainerItems {
			containerCount++
			containerName := *containerItem.Name

			fmt.Printf("📁 Container: %s\n", containerName)

			// Get container properties
			containerClient := client.ServiceClient().NewContainerClient(containerName)
			props, err := containerClient.GetProperties(ctx, nil)
			if err != nil {
				fmt.Printf("   ⚠️  Could not get properties: %v\n", err)
			} else {
				if props.LastModified != nil {
					fmt.Printf("   Last Modified: %s\n", props.LastModified.Format("2006-01-02 15:04:05"))
				}
			}

			// List blobs in this container
			blobCount := 0
			totalSize := int64(0)

			blobPager := containerClient.NewListBlobsFlatPager(&container.ListBlobsFlatOptions{})

			for blobPager.More() {
				blobPage, err := blobPager.NextPage(ctx)
				if err != nil {
					fmt.Printf("   ⚠️  Could not list blobs: %v\n", err)
					break
				}

				for _, blob := range blobPage.Segment.BlobItems {
					blobCount++
					totalBlobCount++

					size := int64(0)
					if blob.Properties.ContentLength != nil {
						size = *blob.Properties.ContentLength
						totalSize += size
					}

					// Format size
					sizeStr := formatSize(size)

					// Get file extension for icon
					icon := getFileIcon(*blob.Name)

					fmt.Printf("   %s %s (%s)\n", icon, *blob.Name, sizeStr)

					if blob.Properties.LastModified != nil {
						fmt.Printf("      Modified: %s\n", blob.Properties.LastModified.Format("2006-01-02 15:04:05"))
					}
				}
			}

			if blobCount == 0 {
				fmt.Printf("   └─ (empty)\n")
			} else {
				fmt.Printf("   Total: %d blob(s), %s\n", blobCount, formatSize(totalSize))
			}

			fmt.Println()
		}
	}

	// Summary
	fmt.Println("=== Summary ===")
	fmt.Printf("Total Containers: %d\n", containerCount)
	fmt.Printf("Total Blobs: %d\n", totalBlobCount)

	if containerCount == 0 {
		fmt.Println("\n⚠️  No containers found. Run 'go run scripts/setup_azurite.go' to set up initial containers.")
	}
}

// formatSize converts bytes to human-readable format
func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// getFileIcon returns an emoji icon based on file extension
func getFileIcon(filename string) string {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".xml"):
		return "📄"
	case strings.HasSuffix(lower, ".pdf"):
		return "📕"
	case strings.HasSuffix(lower, ".p12"):
		return "🔐"
	case strings.HasSuffix(lower, ".json"):
		return "📋"
	case strings.HasSuffix(lower, ".txt"):
		return "📝"
	default:
		return "📎"
	}
}
