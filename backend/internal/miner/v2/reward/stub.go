package reward

// StubTokenService is a no-op token service for development and testing.
type StubTokenService struct {
	balances map[string]int64
}

// NewStubTokenService creates a new stub token service.
func NewStubTokenService() *StubTokenService {
	return &StubTokenService{balances: make(map[string]int64)}
}

// MintTo records a mint operation in memory.
func (s *StubTokenService) MintTo(minerID string, amount int64) error {
	s.balances[minerID] += amount
	return nil
}

// Transfer is a no-op transfer.
func (s *StubTokenService) Transfer(from, to string, amount int64) error {
	if s.balances[from] < amount {
		return ErrInsufficientBalance
	}
	s.balances[from] -= amount
	s.balances[to] += amount
	return nil
}

// BalanceOf returns the recorded balance.
func (s *StubTokenService) BalanceOf(minerID string) (int64, error) {
	return s.balances[minerID], nil
}

// StubOracleService is a no-op oracle that returns a fixed default price.
type StubOracleService struct {
	defaultPrice float64
}

// NewStubOracleService creates a new stub oracle service.
func NewStubOracleService() *StubOracleService {
	return &StubOracleService{defaultPrice: 10.0}
}

// GetPrice returns the default price for any model.
func (s *StubOracleService) GetPrice(model string) (float64, error) {
	return s.defaultPrice, nil
}
