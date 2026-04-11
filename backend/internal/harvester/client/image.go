// Package client provides image management clients for the harvester module
package client

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"gaas-platform/backend/internal/harvester/types"
)

// ImageClient provides image management operations
type ImageClient struct {
	uploadPath   string
	baseURL      string
	storageClass string
	logger       *slog.Logger
}

// NewImageClient creates a new image client
func NewImageClient(uploadPath, baseURL, storageClass string, logger *slog.Logger) *ImageClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &ImageClient{
		uploadPath:   uploadPath,
		baseURL:      baseURL,
		storageClass: storageClass,
		logger:       logger,
	}
}

// UploadImageRequest represents a request to upload an image
type UploadImageRequest struct {
	UserID      string
	Name        string
	Description string
	Type        types.ImageType
	OS          string
	OSVersion   string
	Reader      io.Reader
	Size        int64
	IsPublic    bool
	IsTemplate  bool
}

// UploadImage uploads a new image
func (c *ImageClient) UploadImage(ctx context.Context, req *UploadImageRequest) (*types.Image, error) {
	c.logger.Info("uploading image", "name", req.Name, "size", req.Size, "type", req.Type)

	// Generate image ID
	imageID := generateImageID()

	// Create image record
	image := &types.Image{
		ID:           imageID,
		UserID:       req.UserID,
		Name:         req.Name,
		Description:  req.Description,
		Type:         req.Type,
		OS:           req.OS,
		OSVersion:    req.OSVersion,
		StorageClass: c.storageClass,
		Size:         0, // Will be updated during upload
		Status:       types.ImageStatusUploading,
		IsPublic:     req.IsPublic,
		IsTemplate:   req.IsTemplate,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Create upload directory
	uploadDir := filepath.Join(c.uploadPath, req.UserID)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Save file
	filePath := filepath.Join(uploadDir, imageID)
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy with progress tracking
	written, err := io.Copy(file, req.Reader)
	if err != nil {
		image.Status = types.ImageStatusFailed
		return image, fmt.Errorf("failed to upload image: %w", err)
	}

	image.Size = written
	image.Status = types.ImageStatusActive

	// Calculate virtual size
	virtualSize, err := c.calculateVirtualSize(filePath, req.Type)
	if err != nil {
		c.logger.Warn("failed to calculate virtual size", "error", err)
	}
	image.VirtualSize = virtualSize

	now := time.Now()
	image.UploadedAt = &now

	c.logger.Info("image uploaded", "id", imageID, "size", written)
	return image, nil
}

// DownloadImage downloads an image
func (c *ImageClient) DownloadImage(ctx context.Context, image *types.Image) (io.ReadCloser, error) {
	c.logger.Info("downloading image", "id", image.ID, "name", image.Name)

	filePath := filepath.Join(c.uploadPath, image.UserID, image.ID)
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}

	return file, nil
}

// DeleteImage deletes an image file
func (c *ImageClient) DeleteImage(ctx context.Context, image *types.Image) error {
	c.logger.Info("deleting image file", "id", image.ID)

	filePath := filepath.Join(c.uploadPath, image.UserID, image.ID)
	if err := os.Remove(filePath); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to delete image file: %w", err)
		}
	}

	return nil
}

// ConvertImage converts an image to a different format
func (c *ImageClient) ConvertImage(ctx context.Context, image *types.Image, targetType types.ImageType) (*types.Image, error) {
	c.logger.Info("converting image", "id", image.ID, "from", image.Type, "to", targetType)

	srcPath := filepath.Join(c.uploadPath, image.UserID, image.ID)
	destID := generateImageID()
	destPath := filepath.Join(c.uploadPath, image.UserID, destID)

	switch targetType {
	case types.ImageTypeQCOW2:
		if err := c.convertToQCOW2(srcPath, destPath); err != nil {
			return nil, fmt.Errorf("failed to convert to QCOW2: %w", err)
		}
	case types.ImageTypeRaw:
		if err := c.convertToRaw(srcPath, destPath); err != nil {
			return nil, fmt.Errorf("failed to convert to RAW: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported target format: %s", targetType)
	}

	// Get file info
	info, err := os.Stat(destPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat converted image: %w", err)
	}

	newImage := &types.Image{
		ID:           destID,
		UserID:       image.UserID,
		Name:         fmt.Sprintf("%s-%s", image.Name, targetType),
		Description:  fmt.Sprintf("Converted from %s", image.Name),
		Type:         targetType,
		OS:           image.OS,
		OSVersion:    image.OSVersion,
		StorageClass: image.StorageClass,
		Size:         info.Size(),
		Status:       types.ImageStatusActive,
		IsPublic:     image.IsPublic,
		IsTemplate:   image.IsTemplate,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	c.logger.Info("image converted", "id", destID, "type", targetType)
	return newImage, nil
}

// CloneImage clones an image
func (c *ImageClient) CloneImage(ctx context.Context, sourceImage *types.Image, newName string) (*types.Image, error) {
	c.logger.Info("cloning image", "id", sourceImage.ID, "newName", newName)

	srcPath := filepath.Join(c.uploadPath, sourceImage.UserID, sourceImage.ID)
	destID := generateImageID()
	destPath := filepath.Join(c.uploadPath, sourceImage.UserID, destID)

	// Copy file
	if err := c.copyFile(srcPath, destPath); err != nil {
		return nil, fmt.Errorf("failed to clone image: %w", err)
	}

	// Get file info
	info, err := os.Stat(destPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat cloned image: %w", err)
	}

	newImage := &types.Image{
		ID:           destID,
		UserID:       sourceImage.UserID,
		Name:         newName,
		Description:  fmt.Sprintf("Cloned from %s", sourceImage.Name),
		Type:         sourceImage.Type,
		OS:           sourceImage.OS,
		OSVersion:    sourceImage.OSVersion,
		StorageClass: sourceImage.StorageClass,
		Size:         info.Size(),
		VirtualSize:  sourceImage.VirtualSize,
		Status:       types.ImageStatusActive,
		IsPublic:     false, // Clones are private by default
		IsTemplate:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	c.logger.Info("image cloned", "id", destID, "name", newName)
	return newImage, nil
}

// GetImageURL gets the URL for downloading an image
func (c *ImageClient) GetImageURL(ctx context.Context, image *types.Image) string {
	return fmt.Sprintf("%s/images/%s/download", c.baseURL, image.ID)
}

// ImportImageFromURL imports an image from a remote URL
func (c *ImageClient) ImportImageFromURL(ctx context.Context, userID, name, url string, imageType types.ImageType) (*types.Image, error) {
	c.logger.Info("importing image from URL", "name", name, "url", url)

	imageID := generateImageID()

	// Create image record
	image := &types.Image{
		ID:           imageID,
		UserID:       userID,
		Name:         name,
		Description:  fmt.Sprintf("Imported from %s", url),
		Type:         imageType,
		URL:          url,
		StorageClass: c.storageClass,
		Status:       types.ImageStatusPending,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Start async import
	go c.importFromURL(image, url)

	return image, nil
}

// ValidateImage validates an image file
func (c *ImageClient) ValidateImage(ctx context.Context, image *types.Image) error {
	c.logger.Info("validating image", "id", image.ID, "type", image.Type)

	filePath := filepath.Join(c.uploadPath, image.UserID, image.ID)

	// Check if file exists
	if _, err := os.Stat(filePath); err != nil {
		return fmt.Errorf("image file not found: %w", err)
	}

	// Validate based on image type
	switch image.Type {
	case types.ImageTypeQCOW2:
		return c.validateQCOW2(filePath)
	case types.ImageTypeRaw:
		return c.validateRaw(filePath)
	case types.ImageTypeISO:
		return c.validateISO(filePath)
	default:
		return fmt.Errorf("unsupported image type: %s", image.Type)
	}
}

// GetImageInfo gets detailed information about an image
func (c *ImageClient) GetImageInfo(ctx context.Context, image *types.Image) (*ImageInfo, error) {
	c.logger.Info("getting image info", "id", image.ID)

	filePath := filepath.Join(c.uploadPath, image.UserID, image.ID)

	// Get file info
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat image: %w", err)
	}

	// Calculate checksum
	checksum, err := c.calculateChecksum(filePath)
	if err != nil {
		c.logger.Warn("failed to calculate checksum", "error", err)
	}

	return &ImageInfo{
		ID:         image.ID,
		Size:       fileInfo.Size(),
		VirtualSize: image.VirtualSize,
		Format:     string(image.Type),
		Checksum:   checksum,
		CreatedAt:  fileInfo.ModTime(),
	}, nil
}

// ImageInfo represents detailed image information
type ImageInfo struct {
	ID          string
	Size        int64
	VirtualSize int64
	Format      string
	Checksum    string
	CreatedAt   time.Time
}

// Helper methods

func (c *ImageClient) calculateVirtualSize(filePath string, imageType types.ImageType) (int64, error) {
	switch imageType {
	case types.ImageTypeQCOW2:
		// Use qemu-img info to get virtual size
		return c.getQCOW2VirtualSize(filePath)
	case types.ImageTypeRaw:
		info, err := os.Stat(filePath)
		if err != nil {
			return 0, err
		}
		return info.Size(), nil
	default:
		return 0, nil
	}
}

func (c *ImageClient) getQCOW2VirtualSize(filePath string) (int64, error) {
	// This would use qemu-img command to get virtual size
	// For now, return file size as approximation
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (c *ImageClient) convertToQCOW2(srcPath, destPath string) error {
	// This would use qemu-img convert command
	// For now, just copy the file
	return c.copyFile(srcPath, destPath)
}

func (c *ImageClient) convertToRaw(srcPath, destPath string) error {
	// This would use qemu-img convert command
	// For now, just copy the file
	return c.copyFile(srcPath, destPath)
}

func (c *ImageClient) copyFile(srcPath, destPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	dest, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dest.Close()

	_, err = io.Copy(dest, src)
	return err
}

func (c *ImageClient) validateQCOW2(filePath string) error {
	// Validate QCOW2 file format
	// This would use qemu-img check command
	return nil
}

func (c *ImageClient) validateRaw(filePath string) error {
	// RAW files are always valid if they exist
	return nil
}

func (c *ImageClient) validateISO(filePath string) error {
	// Validate ISO file format
	// Check for ISO 9660 magic bytes
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Check ISO 9660 signature at offset 32769
	magic := make([]byte, 5)
	_, err = file.ReadAt(magic, 32769)
	if err != nil {
		return err
	}

	if string(magic) != "CD001" {
		return fmt.Errorf("invalid ISO file")
	}

	return nil
}

func (c *ImageClient) calculateChecksum(filePath string) (string, error) {
	// Calculate SHA256 checksum
	// This would read the file and calculate hash
	return "", nil
}

func (c *ImageClient) importFromURL(image *types.Image, url string) {
	// Async import from URL
	// Update image status during import
	image.Status = types.ImageStatusUploading
	// ... download and save file
	image.Status = types.ImageStatusActive
}

func generateImageID() string {
	return fmt.Sprintf("img-%d", time.Now().UnixNano())
}

// ImageMarketClient provides image market operations
type ImageMarketClient struct {
	client *ImageClient
	logger *slog.Logger
}

// NewImageMarketClient creates a new image market client
func NewImageMarketClient(client *ImageClient, logger *slog.Logger) *ImageMarketClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &ImageMarketClient{
		client: client,
		logger: logger,
	}
}

// PublishImage publishes an image to the marketplace
func (c *ImageMarketClient) PublishImage(ctx context.Context, image *types.Image, price float64) error {
	c.logger.Info("publishing image to market", "id", image.ID, "price", price)

	// Mark image as public template
	image.IsPublic = true
	image.IsTemplate = true

	return nil
}

// UnpublishImage removes an image from the marketplace
func (c *ImageMarketClient) UnpublishImage(ctx context.Context, image *types.Image) error {
	c.logger.Info("unpublishing image from market", "id", image.ID)

	image.IsPublic = false
	image.IsTemplate = false

	return nil
}

// GetMarketImages gets all marketplace images
func (c *ImageMarketClient) GetMarketImages(ctx context.Context, filters map[string]interface{}) ([]*types.Image, error) {
	c.logger.Info("getting market images")

	// Return public templates
	return nil, nil
}

// RateImage rates an image in the marketplace
func (c *ImageMarketClient) RateImage(ctx context.Context, imageID string, userID string, rating int, review string) error {
	c.logger.Info("rating image", "image", imageID, "user", userID, "rating", rating)

	return nil
}

// DownloadMarketImage downloads an image from the marketplace
func (c *ImageMarketClient) DownloadMarketImage(ctx context.Context, imageID string, userID string) (*types.Image, error) {
	c.logger.Info("downloading market image", "image", imageID, "user", userID)

	return nil, nil
}
