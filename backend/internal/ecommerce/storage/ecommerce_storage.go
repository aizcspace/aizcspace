// Package storage provides e-commerce workbench storage operations
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"gaas-platform/backend/pkg/storage"
)

// EcommerceStorage handles e-commerce related file storage
// Used for: Product images, store assets, invoices, order attachments, reports
type EcommerceStorage struct {
	client *storage.Client
	bucket string
}

// NewEcommerceStorage creates a new e-commerce storage instance
func NewEcommerceStorage(client *storage.Client) *EcommerceStorage {
	return &EcommerceStorage{
		client: client,
		bucket: storage.BucketEcommerce,
	}
}

// ==================== Product Images ====================

// UploadProductImage uploads a product image
func (s *EcommerceStorage) UploadProductImage(
	ctx context.Context,
	userID, productID string,
	imageData []byte,
	filename string,
	isPrimary bool,
) (string, error) {
	subPath := fmt.Sprintf("products/%s/images", productID)

	// Prefix with "primary_" for main image
	if isPrimary {
		filename = "primary_" + filename
	}

	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "image/jpeg"
	if strings.HasSuffix(filename, ".png") {
		contentType = "image/png"
	} else if strings.HasSuffix(filename, ".webp") {
		contentType = "image/webp"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, imageData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload product image: %w", err)
	}

	return key, nil
}

// UploadProductVideo uploads a product video
func (s *EcommerceStorage) UploadProductVideo(
	ctx context.Context,
	userID, productID string,
	videoData []byte,
	filename string,
) (string, error) {
	subPath := fmt.Sprintf("products/%s/videos", productID)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "video/mp4"
	if strings.HasSuffix(filename, ".webm") {
		contentType = "video/webm"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, videoData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload product video: %w", err)
	}

	return key, nil
}

// ListProductImages lists all images for a product
func (s *EcommerceStorage) ListProductImages(ctx context.Context, userID, productID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/products/%s/images/", userID, productID)
	return s.client.List(ctx, s.bucket, prefix)
}

// DeleteProductImage deletes a product image
func (s *EcommerceStorage) DeleteProductImage(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's product image")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// ==================== Store Assets ====================

// UploadStoreLogo uploads a store logo
func (s *EcommerceStorage) UploadStoreLogo(
	ctx context.Context,
	userID, storeID string,
	logoData []byte,
	format string,
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/assets", storeID)
	filename := fmt.Sprintf("logo.%s", format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, logoData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload store logo: %w", err)
	}

	return key, nil
}

// UploadStoreBanner uploads a store banner
func (s *EcommerceStorage) UploadStoreBanner(
	ctx context.Context,
	userID, storeID string,
	bannerData []byte,
	format string,
	bannerType string, // header, promo, seasonal
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/banners", storeID)
	filename := fmt.Sprintf("%s_banner.%s", bannerType, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, bannerData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload store banner: %w", err)
	}

	return key, nil
}

// UploadStoreAsset uploads a general store asset (CSS, JS, custom HTML)
func (s *EcommerceStorage) UploadStoreAsset(
	ctx context.Context,
	userID, storeID string,
	assetData []byte,
	filename string,
	contentType string,
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/custom", storeID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, assetData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload store asset: %w", err)
	}

	return key, nil
}

// ==================== Order Attachments ====================

// UploadInvoice uploads an order invoice
func (s *EcommerceStorage) UploadInvoice(
	ctx context.Context,
	userID, orderID string,
	invoiceData []byte,
	format string, // pdf, html
) (string, error) {
	date := time.Now().Format("2006-01")
	subPath := fmt.Sprintf("orders/%s/invoices/%s", orderID, date)
	filename := fmt.Sprintf("invoice_%s.%s", orderID, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "application/pdf"
	if format == "html" {
		contentType = "text/html"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, invoiceData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload invoice: %w", err)
	}

	return key, nil
}

// UploadContract uploads an order contract
func (s *EcommerceStorage) UploadContract(
	ctx context.Context,
	userID, orderID string,
	contractData []byte,
	filename string,
) (string, error) {
	subPath := fmt.Sprintf("orders/%s/contracts", orderID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, contractData, "application/pdf"); err != nil {
		return "", fmt.Errorf("failed to upload contract: %w", err)
	}

	return key, nil
}

// UploadReturnEvidence uploads return/refund evidence
func (s *EcommerceStorage) UploadReturnEvidence(
	ctx context.Context,
	userID, orderID string,
	imageData []byte,
	filename string,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("orders/%s/returns/%s", orderID, date)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "image/jpeg"
	if strings.HasSuffix(filename, ".png") {
		contentType = "image/png"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, imageData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload return evidence: %w", err)
	}

	return key, nil
}

// ==================== Reports & Analytics ====================

// SalesReport represents a sales report
type SalesReport struct {
	ID            string                 `json:"id"`
	UserID        string                 `json:"user_id"`
	StoreID       string                 `json:"store_id,omitempty"`
	Period        string                 `json:"period"` // daily, weekly, monthly
	StartDate     time.Time              `json:"start_date"`
	EndDate       time.Time              `json:"end_date"`
	TotalSales    float64                `json:"total_sales"`
	TotalOrders   int                    `json:"total_orders"`
	AvgOrderValue float64                `json:"avg_order_value"`
	TopProducts   []ProductSummary       `json:"top_products"`
	GeneratedAt   time.Time              `json:"generated_at"`
}

// ProductSummary represents a product summary in reports
type ProductSummary struct {
	ProductID    string  `json:"product_id"`
	ProductName  string  `json:"product_name"`
	QuantitySold int     `json:"quantity_sold"`
	Revenue      float64 `json:"revenue"`
}

// UploadSalesReport uploads a sales report
func (s *EcommerceStorage) UploadSalesReport(
	ctx context.Context,
	userID string,
	report *SalesReport,
	format string, // json, pdf, csv
) (string, error) {
	date := time.Now().Format("2006-01")
	var subPath string
	if report.StoreID != "" {
		subPath = fmt.Sprintf("reports/%s/sales/%s", report.StoreID, date)
	} else {
		subPath = fmt.Sprintf("reports/global/sales/%s", date)
	}

	filename := fmt.Sprintf("sales_%s_%s.%s", report.Period, report.ID, format)
	key := storage.GenerateKey(userID, subPath, filename)

	var contentType string
	var data []byte

	switch format {
	case "json":
		contentType = "application/json"
		data, _ = json.MarshalIndent(report, "", "  ")
	case "csv":
		contentType = "text/csv"
		data = s.convertReportToCSV(report)
	default:
		contentType = "application/json"
		data, _ = json.MarshalIndent(report, "", "  ")
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload sales report: %w", err)
	}

	return key, nil
}

// UploadAnalyticsExport uploads analytics data export
func (s *EcommerceStorage) UploadAnalyticsExport(
	ctx context.Context,
	userID, storeID string,
	data []byte,
	reportType string,
	format string,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("reports/%s/analytics/%s", storeID, date)
	filename := fmt.Sprintf("%s_export.%s", reportType, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "application/json"
	if format == "csv" {
		contentType = "text/csv"
	} else if format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload analytics export: %w", err)
	}

	return key, nil
}

// ==================== Marketing Assets ====================

// UploadMarketingMaterial uploads marketing materials
func (s *EcommerceStorage) UploadMarketingMaterial(
	ctx context.Context,
	userID, storeID string,
	data []byte,
	filename string,
	campaignID string,
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/marketing/%s", storeID, campaignID)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "image/jpeg"
	if strings.HasSuffix(filename, ".png") {
		contentType = "image/png"
	} else if strings.HasSuffix(filename, ".mp4") {
		contentType = "video/mp4"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload marketing material: %w", err)
	}

	return key, nil
}

// UploadCouponImage uploads coupon/promotional images
func (s *EcommerceStorage) UploadCouponImage(
	ctx context.Context,
	userID, storeID, couponID string,
	imageData []byte,
	format string,
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/coupons", storeID)
	filename := fmt.Sprintf("coupon_%s.%s", couponID, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := fmt.Sprintf("image/%s", format)
	if format == "jpg" {
		contentType = "image/jpeg"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, imageData, contentType); err != nil {
		return "", fmt.Errorf("failed to upload coupon image: %w", err)
	}

	return key, nil
}

// ==================== Import/Export ====================

// UploadProductImport uploads a product import file
func (s *EcommerceStorage) UploadProductImport(
	ctx context.Context,
	userID, storeID string,
	data []byte,
	filename string,
	format string, // csv, json, xlsx
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("imports/%s/%s", storeID, date)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "text/csv"
	if format == "json" {
		contentType = "application/json"
	} else if format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload product import: %w", err)
	}

	return key, nil
}

// UploadProductExport uploads a product export file
func (s *EcommerceStorage) UploadProductExport(
	ctx context.Context,
	userID, storeID string,
	data []byte,
	format string,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("exports/%s/%s", storeID, date)
	filename := fmt.Sprintf("products_export_%s.%s", date, format)
	key := storage.GenerateKey(userID, subPath, filename)

	contentType := "application/json"
	if format == "csv" {
		contentType = "text/csv"
	}

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload product export: %w", err)
	}

	return key, nil
}

// ==================== Customer Service ====================

// UploadChatTranscript uploads a customer service chat transcript
func (s *EcommerceStorage) UploadChatTranscript(
	ctx context.Context,
	userID, storeID, sessionID string,
	transcript []byte,
) (string, error) {
	date := time.Now().Format("2006-01-02")
	subPath := fmt.Sprintf("stores/%s/support/%s", storeID, date)
	filename := fmt.Sprintf("chat_%s.json", sessionID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, transcript, "application/json"); err != nil {
		return "", fmt.Errorf("failed to upload chat transcript: %w", err)
	}

	return key, nil
}

// UploadSupportAttachment uploads a support ticket attachment
func (s *EcommerceStorage) UploadSupportAttachment(
	ctx context.Context,
	userID, storeID, ticketID string,
	data []byte,
	filename string,
	contentType string,
) (string, error) {
	subPath := fmt.Sprintf("stores/%s/support/tickets/%s", storeID, ticketID)
	key := storage.GenerateKey(userID, subPath, filename)

	if err := s.client.UploadBytes(ctx, s.bucket, key, data, contentType); err != nil {
		return "", fmt.Errorf("failed to upload support attachment: %w", err)
	}

	return key, nil
}

// ==================== General Operations ====================

// Download downloads a file
func (s *EcommerceStorage) Download(ctx context.Context, userID, key string) (io.ReadCloser, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to ecommerce file")
	}

	return s.client.Download(ctx, s.bucket, key)
}

// DownloadBytes downloads a file as bytes
func (s *EcommerceStorage) DownloadBytes(ctx context.Context, userID, key string) ([]byte, error) {
	if !storage.ValidateKey(key, userID) {
		return nil, fmt.Errorf("unauthorized access to ecommerce file")
	}

	return s.client.DownloadBytes(ctx, s.bucket, key)
}

// Delete deletes a file
func (s *EcommerceStorage) Delete(ctx context.Context, userID, key string) error {
	if !storage.ValidateKey(key, userID) {
		return fmt.Errorf("unauthorized: cannot delete other user's file")
	}

	return s.client.Delete(ctx, s.bucket, key)
}

// GetURL generates a presigned URL
func (s *EcommerceStorage) GetURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	return s.client.GetURL(ctx, s.bucket, key, expiry)
}

// ListStoreAssets lists all assets for a store
func (s *EcommerceStorage) ListStoreAssets(ctx context.Context, userID, storeID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/stores/%s/", userID, storeID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ListProductFiles lists all files for a product
func (s *EcommerceStorage) ListProductFiles(ctx context.Context, userID, productID string) ([]minio.ObjectInfo, error) {
	prefix := fmt.Sprintf("%s/products/%s/", userID, productID)
	return s.client.List(ctx, s.bucket, prefix)
}

// ArchiveProduct archives all product files
func (s *EcommerceStorage) ArchiveProduct(ctx context.Context, userID, productID string) error {
	prefix := fmt.Sprintf("%s/products/%s/", userID, productID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		archiveKey := fmt.Sprintf("%s/products/%s/archive/%s", userID, productID, obj.Key[len(prefix):])
		if err := s.client.Copy(ctx, s.bucket, obj.Key, s.bucket, archiveKey); err != nil {
			continue
		}
		s.client.Delete(ctx, s.bucket, obj.Key)
	}

	return nil
}

// Helper function to convert report to CSV
func (s *EcommerceStorage) convertReportToCSV(report *SalesReport) []byte {
	var lines []string
	lines = append(lines, "Product ID,Product Name,Quantity Sold,Revenue")

	for _, p := range report.TopProducts {
		line := fmt.Sprintf("%s,%s,%d,%.2f", p.ProductID, p.ProductName, p.QuantitySold, p.Revenue)
		lines = append(lines, line)
	}

	return []byte(strings.Join(lines, "\n"))
}

// GetStorageStats returns storage statistics for a user
func (s *EcommerceStorage) GetStorageStats(ctx context.Context, userID string) (*EcommerceStats, error) {
	prefix := fmt.Sprintf("%s/", userID)
	objects, err := s.client.List(ctx, s.bucket, prefix)
	if err != nil {
		return nil, err
	}

	stats := &EcommerceStats{
		TotalFiles:      0,
		TotalSize:       0,
		ProductImages:   0,
		ProductVideos:   0,
		StoreAssets:     0,
		Reports:         0,
		OrderAttachments: 0,
	}

	for _, obj := range objects {
		stats.TotalFiles++
		stats.TotalSize += obj.Size

		if strings.Contains(obj.Key, "/products/") {
			if strings.Contains(obj.Key, "/images/") {
				stats.ProductImages++
			} else if strings.Contains(obj.Key, "/videos/") {
				stats.ProductVideos++
			}
		} else if strings.Contains(obj.Key, "/stores/") {
			stats.StoreAssets++
		} else if strings.Contains(obj.Key, "/reports/") {
			stats.Reports++
		} else if strings.Contains(obj.Key, "/orders/") {
			stats.OrderAttachments++
		}
	}

	return stats, nil
}

// EcommerceStats represents e-commerce storage statistics
type EcommerceStats struct {
	TotalFiles       int   `json:"total_files"`
	TotalSize        int64 `json:"total_size"`
	ProductImages    int   `json:"product_images"`
	ProductVideos    int   `json:"product_videos"`
	StoreAssets      int   `json:"store_assets"`
	Reports          int   `json:"reports"`
	OrderAttachments int   `json:"order_attachments"`
}
