package wallet

import (
	"gaas-platform/backend/internal/wallet/api"
	"gaas-platform/backend/internal/wallet/chain"
	"gaas-platform/backend/internal/wallet/crypto"
	"gaas-platform/backend/internal/wallet/repository"
	"gaas-platform/backend/internal/wallet/service"

	"gorm.io/gorm"
)

// Module 钱包模块
type Module struct {
	db           *gorm.DB
	walletSvc    *service.WalletService
	transferSvc  *service.TransferService
	subwalletSvc *service.SubWalletService
	vault        *crypto.Vault
	chainClient  *chain.AptosClient
	handlers     *api.Handler
}

// Config 模块配置
type Config struct {
	PlatformFeePercent int64  // 平台抽成比例，默认10
	MasterKey          []byte // 平台主密钥
	AptosNodeURL       string // Aptos节点URL
}

// NewModule 创建钱包模块
func NewModule(db *gorm.DB, cfg *Config) (*Module, error) {
	if cfg == nil {
		cfg = &Config{
			PlatformFeePercent: 10,
			AptosNodeURL:      "https://api.mainnet.aptoslabs.com",
		}
	}

	// 初始化加密金库
	vault := crypto.NewVault(cfg.MasterKey)

	// 初始化链客户端
	aptosClient := chain.NewAptosClient(cfg.AptosNodeURL)

	// 初始化仓储层
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTxRepository(db)
	cache := repository.NewCache()

	// 初始化服务层
	walletSvc := service.NewWalletService(walletRepo, vault, aptosClient, cache)
	transferSvc := service.NewTransferService(txRepo, walletRepo, vault, aptosClient, cfg.PlatformFeePercent)
	subwalletSvc := service.NewSubWalletService(walletRepo, vault, aptosClient)

	// 设置交易仓储引用
	walletSvc.SetTxRepo(txRepo)

	// 初始化API层
	handler := api.NewHandler(walletSvc, transferSvc, subwalletSvc)

	return &Module{
		db:           db,
		walletSvc:    walletSvc,
		transferSvc:  transferSvc,
		subwalletSvc: subwalletSvc,
		vault:        vault,
		chainClient:  aptosClient,
		handlers:     handler,
	}, nil
}

// Handler 返回API处理器
func (m *Module) Handler() *api.Handler {
	return m.handlers
}

// WalletService 返回钱包服务
func (m *Module) WalletService() *service.WalletService {
	return m.walletSvc
}

// TransferService 返回转账服务
func (m *Module) TransferService() *service.TransferService {
	return m.transferSvc
}
