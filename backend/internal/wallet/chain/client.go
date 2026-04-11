package chain

import (
	"gaas-platform/backend/internal/wallet/chain/aptospk"
)

// AptosClient Aptos链客户端
type AptosClient = aptospk.AptosClient

// NewAptosClient 创建Aptos客户端
func NewAptosClient(nodeURL string) *AptosClient {
	return aptospk.NewAptosClient(nodeURL)
}
