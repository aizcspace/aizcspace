package taobao

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/ecommerce-workbench/sync"
)

const (
	taobaoAPIURL = "https://eco.taobao.com/router/rest"
	apiVersion   = "2.0"
)

// TaobaoConnector 淘宝/天猫连接器
type TaobaoConnector struct {
	appKey     string
	appSecret  string
	sessionKey string
	httpClient *http.Client
	baseURL    string
}

// NewTaobaoConnector 创建淘宝连接器
func NewTaobaoConnector() *TaobaoConnector {
	return &TaobaoConnector{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    taobaoAPIURL,
	}
}

// Connect 建立连接
func (c *TaobaoConnector) Connect(credentials map[string]string) error {
	c.appKey = credentials["app_key"]
	c.appSecret = credentials["app_secret"]
	c.sessionKey = credentials["session_key"]
	return nil
}

// Disconnect 断开连接
func (c *TaobaoConnector) Disconnect() error {
	c.sessionKey = ""
	return nil
}

// TestConnection 测试连接
func (c *TaobaoConnector) TestConnection() bool {
	return c.appKey != "" && c.sessionKey != ""
}

// GetPlatformName 获取平台名称
func (c *TaobaoConnector) GetPlatformName() string {
	return "taobao"
}

// FetchProducts 获取出售中的商品列表
func (c *TaobaoConnector) FetchProducts(page, pageSize int) (*sync.ProductList, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 40
	}
	if pageSize > 200 {
		pageSize = 200
	}

	params := map[string]string{
		"method":       "taobao.items.onsale.get",
		"fields":       "num_iid,title,price,pic_url,num,list_time,delist_time,has_showcase,approve_status,sku",
		"page_no":      strconv.Itoa(page),
		"page_size":    strconv.Itoa(pageSize),
	}

	resp, err := c.callAPI(context.Background(), params)
	if err != nil {
		return nil, err
	}

	// Parse Taobao response structure
	var result struct {
		ItemsOnsaleGetResponse struct {
			Items struct {
				Item []taobaoItem `json:"item"`
			} `json:"items"`
			TotalResults int `json:"total_results"`
		} `json:"items_onsale_get_response"`
		ErrorResponse *taobaoError `json:"error_response"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse products response: %w", err)
	}

	if result.ErrorResponse != nil {
		return nil, fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
	}

	items := make([]*sync.Product, 0, len(result.ItemsOnsaleGetResponse.Items.Item))
	for _, item := range result.ItemsOnsaleGetResponse.Items.Item {
		items = append(items, c.toSyncProduct(item))
	}

	return &sync.ProductList{
		Items:      items,
		TotalCount: result.ItemsOnsaleGetResponse.TotalResults,
		HasMore:    len(items) >= pageSize,
	}, nil
}

// FetchProductDetail 获取商品详情
func (c *TaobaoConnector) FetchProductDetail(productID string) (*sync.Product, error) {
	params := map[string]string{
		"method": "taobao.item.get",
		"fields": "num_iid,title,price,pic_url,num,detail_url,desc,created,modified,approve_status,sku,props_name",
		"num_iid": productID,
	}

	resp, err := c.callAPI(context.Background(), params)
	if err != nil {
		return nil, err
	}

	var result struct {
		ItemGetResponse struct {
			Item taobaoItem `json:"item"`
		} `json:"item_get_response"`
		ErrorResponse *taobaoError `json:"error_response"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse product detail response: %w", err)
	}

	if result.ErrorResponse != nil {
		return nil, fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
	}

	return c.toSyncProduct(result.ItemGetResponse.Item), nil
}

// PushProduct 发布新商品
func (c *TaobaoConnector) PushProduct(product *sync.Product) error {
	// taobao.item.add requires many fields; implementing a basic version
	params := map[string]string{
		"method":       "taobao.item.add",
		"num":          "9999",
		"price":        c.centsToYuan(product.Variants[0].Price),
		"type":         "fixed",
		"stuff_status": "new",
		"title":        product.Name,
		"desc":         product.Description,
	}

	resp, err := c.callAPI(context.Background(), params)
	if err != nil {
		return err
	}

	var result struct {
		ItemAddResponse struct {
			Item struct {
				NumIid int64 `json:"num_iid"`
			} `json:"item"`
		} `json:"item_add_response"`
		ErrorResponse *taobaoError `json:"error_response"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("failed to parse push product response: %w", err)
	}

	if result.ErrorResponse != nil {
		return fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
	}

	return nil
}

// UpdateProduct 更新商品 (stub)
func (c *TaobaoConnector) UpdateProduct(productID string, product *sync.Product) error {
	return fmt.Errorf("not implemented: Taobao product update requires full item schema via taobao.item.update")
}

// DeleteProduct 删除商品 (stub)
func (c *TaobaoConnector) DeleteProduct(productID string) error {
	return fmt.Errorf("not implemented: Taobao product deletion not supported via TOP API")
}

// FetchInventory 获取SKU库存 (stub)
func (c *TaobaoConnector) FetchInventory(sku string) (*sync.Inventory, error) {
	return nil, fmt.Errorf("not implemented: Taobao inventory fetch requires num_iid mapping for SKU %s", sku)
}

// UpdateInventory 更新SKU库存
func (c *TaobaoConnector) UpdateInventory(sku string, quantity int) error {
	// Taobao inventory update requires num_iid and sku_id mapping
	// For now, return explicit error as we need product-to-SKU mapping
	return fmt.Errorf("not implemented: Taobao inventory update requires num_iid and sku_id mapping for SKU %s", sku)
}

// FetchOrders 获取已卖出的交易
func (c *TaobaoConnector) FetchOrders(status string, since time.Time) (*sync.OrderList, error) {
	params := map[string]string{
		"method":    "taobao.trades.sold.get",
		"fields":    "tid,buyer_nick,created,payment,status,receiver_name,receiver_mobile,receiver_address,receiver_city,receiver_state,receiver_district,receiver_zip,buyer_message,buyer_memo,seller_memo",
		"page_no":   "1",
		"page_size": "40",
	}

	if !since.IsZero() {
		params["start_created"] = since.Format("2006-01-02 15:04:05")
	}

	if status != "" {
		// Map generic status to Taobao status if possible
		taobaoStatus := c.mapOrderStatusToTaobao(status)
		if taobaoStatus != "" {
			params["status"] = taobaoStatus
		}
	}

	resp, err := c.callAPI(context.Background(), params)
	if err != nil {
		return nil, err
	}

	var result struct {
		TradesSoldGetResponse struct {
			Trades struct {
				Trade []taobaoTrade `json:"trade"`
			} `json:"trades"`
			TotalResults int `json:"total_results"`
		} `json:"trades_sold_get_response"`
		ErrorResponse *taobaoError `json:"error_response"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse orders response: %w", err)
	}

	if result.ErrorResponse != nil {
		return nil, fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
	}

	items := make([]*sync.Order, 0, len(result.TradesSoldGetResponse.Trades.Trade))
	for _, trade := range result.TradesSoldGetResponse.Trades.Trade {
		items = append(items, c.toSyncOrder(trade))
	}

	return &sync.OrderList{
		Items:      items,
		TotalCount: result.TradesSoldGetResponse.TotalResults,
		HasMore:    len(items) >= 40,
	}, nil
}

// FetchOrderDetail 获取订单详情
func (c *TaobaoConnector) FetchOrderDetail(orderID string) (*sync.Order, error) {
	params := map[string]string{
		"method": "taobao.trade.fullinfo.get",
		"fields": "tid,buyer_nick,created,payment,status,receiver_name,receiver_mobile,receiver_address,receiver_city,receiver_state,receiver_district,receiver_zip,buyer_message,buyer_memo,seller_memo,orders",
		"tid":    orderID,
	}

	resp, err := c.callAPI(context.Background(), params)
	if err != nil {
		return nil, err
	}

	var result struct {
		TradeFullinfoGetResponse struct {
			Trade taobaoTrade `json:"trade"`
		} `json:"trade_fullinfo_get_response"`
		ErrorResponse *taobaoError `json:"error_response"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse order detail response: %w", err)
	}

	if result.ErrorResponse != nil {
		return nil, fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
	}

	return c.toSyncOrder(result.TradeFullinfoGetResponse.Trade), nil
}

// UpdateOrderStatus 更新订单状态（发货/取消）
func (c *TaobaoConnector) UpdateOrderStatus(orderID string, status string) error {
	switch status {
	case "shipped", "delivered":
		// taobao.logistics.offline.send - 线下发货
		params := map[string]string{
			"method": "taobao.logistics.offline.send",
			"tid":    orderID,
			"is_split": "0",
		}
		resp, err := c.callAPI(context.Background(), params)
		if err != nil {
			return err
		}
		var result struct {
			LogisticsOfflineSendResponse struct {
				Shipping struct {
					IsSuccess bool `json:"is_success"`
				} `json:"shipping"`
			} `json:"logistics_offline_send_response"`
			ErrorResponse *taobaoError `json:"error_response"`
		}
		if err := json.Unmarshal(resp, &result); err != nil {
			return fmt.Errorf("failed to parse shipping response: %w", err)
		}
		if result.ErrorResponse != nil {
			return fmt.Errorf("taobao API error: %s - %s", result.ErrorResponse.Code, result.ErrorResponse.Msg)
		}
		return nil
	case "cancelled":
		return fmt.Errorf("taobao order cancellation is not supported via API for order %s", orderID)
	default:
		return fmt.Errorf("unsupported order status transition: %s", status)
	}
}

// FetchReviews 获取评价列表
func (c *TaobaoConnector) FetchReviews(productID string) (*sync.ReviewList, error) {
	return &sync.ReviewList{Items: []*sync.Review{}, HasMore: false}, nil
}

// RegisterWebhooks 注册webhook
func (c *TaobaoConnector) RegisterWebhooks() error {
	return nil
}

// HandleWebhook 处理webhook
func (c *TaobaoConnector) HandleWebhook(event []byte) error {
	return json.Unmarshal(event, &struct{}{})
}

// === Internal structures ===

type taobaoError struct {
	Code    string `json:"code"`
	Msg     string `json:"msg"`
	SubCode string `json:"sub_code,omitempty"`
	SubMsg  string `json:"sub_msg,omitempty"`
}

type taobaoItem struct {
	NumIid       int64    `json:"num_iid"`
	Title        string   `json:"title"`
	Price        string   `json:"price"`
	PicURL       string   `json:"pic_url"`
	Num          int      `json:"num"`
	DetailURL    string   `json:"detail_url"`
	Desc         string   `json:"desc"`
	Created      string   `json:"created"`
	Modified     string   `json:"modified"`
	ApproveStatus string  `json:"approve_status"`
	Skus         []taobaoSku `json:"skus,omitempty"`
	PropsName    string   `json:"props_name"`
}

type taobaoSku struct {
	SkuID    int64  `json:"sku_id"`
	OuterID  string `json:"outer_id"`
	Price    string `json:"price"`
	Quantity int    `json:"quantity"`
	PropertiesName string `json:"properties_name"`
}

type taobaoTrade struct {
	Tid              int64         `json:"tid"`
	BuyerNick        string        `json:"buyer_nick"`
	Created          string        `json:"created"`
	Payment          string        `json:"payment"`
	Status           string        `json:"status"`
	ReceiverName     string        `json:"receiver_name"`
	ReceiverMobile   string        `json:"receiver_mobile"`
	ReceiverPhone    string        `json:"receiver_phone"`
	ReceiverAddress  string        `json:"receiver_address"`
	ReceiverCity     string        `json:"receiver_city"`
	ReceiverState    string        `json:"receiver_state"`
	ReceiverDistrict string        `json:"receiver_district"`
	ReceiverZip      string        `json:"receiver_zip"`
	BuyerMessage     string        `json:"buyer_message"`
	BuyerMemo        string        `json:"buyer_memo"`
	SellerMemo       string        `json:"seller_memo"`
	Orders           []taobaoOrder `json:"orders,omitempty"`
}

type taobaoOrder struct {
	Oid       int64  `json:"oid"`
	NumIid    int64  `json:"num_iid"`
	Title     string `json:"title"`
	Price     string `json:"price"`
	Num       int    `json:"num"`
	OuterIid  string `json:"outer_iid"`
	OuterSkuID string `json:"outer_sku_id"`
	TotalFee  string `json:"total_fee"`
}

// === API Helpers ===

func (c *TaobaoConnector) callAPI(ctx context.Context, params map[string]string) ([]byte, error) {
	if c.appKey == "" {
		return nil, fmt.Errorf("taobao connector not connected: missing app_key")
	}

	// Add standard parameters
	params["app_key"] = c.appKey
	params["v"] = apiVersion
	params["format"] = "json"
	params["sign_method"] = "md5"
	params["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	if c.sessionKey != "" {
		params["session"] = c.sessionKey
	}

	// Generate signature
	sign := c.generateSign(params)
	params["sign"] = sign

	// Build request body
	data := url.Values{}
	for k, v := range params {
		data.Set(k, v)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("taobao API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("taobao API returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func (c *TaobaoConnector) generateSign(params map[string]string) string {
	// 1. Sort parameters by key (excluding sign)
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "sign" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 2. Concatenate key+value pairs
	var buf bytes.Buffer
	for _, k := range keys {
		buf.WriteString(k)
		buf.WriteString(params[k])
	}

	// 3. Wrap with app_secret: app_secret + concatenated + app_secret
	signStr := c.appSecret + buf.String() + c.appSecret

	// 4. MD5 hash and uppercase
	hash := md5.Sum([]byte(signStr))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

func (c *TaobaoConnector) centsToYuan(cents int64) string {
	yuan := float64(cents) / 100.0
	return fmt.Sprintf("%.2f", yuan)
}

func (c *TaobaoConnector) yuanToCents(yuan string) int64 {
	f, _ := strconv.ParseFloat(yuan, 64)
	return int64(f * 100)
}

func (c *TaobaoConnector) mapOrderStatusToTaobao(status string) string {
	switch status {
	case "pending":
		return "WAIT_BUYER_PAY"
	case "paid":
		return "WAIT_SELLER_SEND_GOODS"
	case "shipped":
		return "WAIT_BUYER_CONFIRM_GOODS"
	case "delivered":
		return "TRADE_FINISHED"
	case "cancelled":
		return "TRADE_CLOSED"
	default:
		return ""
	}
}

func (c *TaobaoConnector) mapTaobaoStatusToGeneral(status string) string {
	switch status {
	case "WAIT_BUYER_PAY":
		return "pending"
	case "WAIT_SELLER_SEND_GOODS":
		return "paid"
	case "WAIT_BUYER_CONFIRM_GOODS":
		return "shipped"
	case "TRADE_FINISHED", "TRADE_SUCCESS":
		return "delivered"
	case "TRADE_CLOSED", "TRADE_CLOSED_BY_TAOBAO":
		return "cancelled"
	default:
		return status
	}
}

func (c *TaobaoConnector) parseTaobaoTime(ts string) time.Time {
	t, _ := time.Parse("2006-01-02 15:04:05", ts)
	return t
}

// === Mappers ===

func (c *TaobaoConnector) toSyncProduct(item taobaoItem) *sync.Product {
	images := []string{}
	if item.PicURL != "" {
		images = append(images, item.PicURL)
	}

	variants := make([]sync.ProductVariant, 0, len(item.Skus))
	if len(item.Skus) > 0 {
		for _, sku := range item.Skus {
			variants = append(variants, sync.ProductVariant{
				ID:        strconv.FormatInt(sku.SkuID, 10),
				SKU:       sku.OuterID,
				Price:     c.yuanToCents(sku.Price),
				Inventory: sku.Quantity,
				Attributes: c.parseSkuProperties(sku.PropertiesName),
			})
		}
	} else {
		// Single SKU product
		variants = append(variants, sync.ProductVariant{
			ID:        strconv.FormatInt(item.NumIid, 10),
			SKU:       strconv.FormatInt(item.NumIid, 10),
			Price:     c.yuanToCents(item.Price),
			Inventory: item.Num,
		})
	}

	status := "active"
	if item.ApproveStatus == "instock" {
		status = "inactive"
	}

	return &sync.Product{
		ID:          strconv.FormatInt(item.NumIid, 10),
		Name:        item.Title,
		Description: item.Desc,
		Images:      images,
		Variants:    variants,
		Status:      status,
		CreatedAt:   c.parseTaobaoTime(item.Created),
		UpdatedAt:   c.parseTaobaoTime(item.Modified),
		RawData: map[string]interface{}{
			"taobao_num_iid": item.NumIid,
			"detail_url":     item.DetailURL,
			"props_name":     item.PropsName,
		},
	}
}

func (c *TaobaoConnector) parseSkuProperties(props string) map[string]string {
	attrs := make(map[string]string)
	if props == "" {
		return attrs
	}
	// Taobao properties format: "1627207:3232483:颜色分类:墨绿色;..."
	parts := strings.Split(props, ";")
	for _, part := range parts {
		segments := strings.Split(part, ":")
		if len(segments) >= 4 {
			key := segments[2]
			val := segments[3]
			attrs[key] = val
		}
	}
	return attrs
}

func (c *TaobaoConnector) toSyncOrder(trade taobaoTrade) *sync.Order {
	items := make([]sync.OrderItem, 0, len(trade.Orders))
	for _, o := range trade.Orders {
		items = append(items, sync.OrderItem{
			ProductID:  strconv.FormatInt(o.NumIid, 10),
			VariantID:  strconv.FormatInt(o.Oid, 10),
			Name:       o.Title,
			SKU:        o.OuterSkuID,
			Quantity:   o.Num,
			UnitPrice:  c.yuanToCents(o.Price),
			TotalPrice: c.yuanToCents(o.TotalFee),
		})
	}

	// If no order items parsed, create a placeholder
	if len(items) == 0 {
		items = append(items, sync.OrderItem{
			Name:     "Taobao Order",
			Quantity: 1,
		})
	}

	total := c.yuanToCents(trade.Payment)

	return &sync.Order{
		ID:              strconv.FormatInt(trade.Tid, 10),
		OrderNumber:     strconv.FormatInt(trade.Tid, 10),
		Status:          c.mapTaobaoStatusToGeneral(trade.Status),
		FinancialStatus: c.mapTaobaoStatusToGeneral(trade.Status),
		Customer: sync.OrderCustomer{
			ID:    trade.BuyerNick,
			Email: "",
			Phone: trade.ReceiverMobile,
		},
		Currency: "CNY",
		Items:    items,
		Subtotal: total,
		Total:    total,
		ShippingAddress: sync.ShippingAddress{
			FirstName:  trade.ReceiverName,
			Address1:   trade.ReceiverAddress,
			City:       trade.ReceiverCity,
			Province:   trade.ReceiverState,
			PostalCode: trade.ReceiverZip,
			Phone:      trade.ReceiverMobile,
		},
		CreatedAt: c.parseTaobaoTime(trade.Created),
	}
}
