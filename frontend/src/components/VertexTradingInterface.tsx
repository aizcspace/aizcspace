import React from 'react';
import { useVertexData } from '../hooks/useVertex';

export const VertexTradingInterface: React.FC = () => {
  const vertexData = useVertexData();
  const { wallet, marketData, positions, balances, lbaProjects } = vertexData;
  // const [selectedSymbol, setSelectedSymbol] = useState<string>('ETH-USD');

  const handleConnectWallet = async () => {
    try {
      await wallet.connect();
    } catch (error) {
      console.error('Failed to connect wallet:', error);
    }
  };

  const handleDisconnectWallet = async () => {
    try {
      await wallet.disconnect();
    } catch (error) {
      console.error('Failed to disconnect wallet:', error);
    }
  };

  const handleSwitchToArbitrum = async () => {
    try {
      await wallet.switchNetwork(42161); // Arbitrum
    } catch (error) {
      console.error('Failed to switch network:', error);
    }
  };

  const handleParticipateInLBA = async (projectId: string, amount: number) => {
    try {
      await lbaProjects.participate(projectId, amount);
      alert('Successfully participated in LBA project!');
    } catch (error) {
      console.error('Failed to participate in LBA:', error);
      alert('Failed to participate in LBA project');
    }
  };

  return (
    <div className="vertex-trading-interface">
      <div className="header">
        <h1>VERTEX Trading Interface</h1>
        
        {/* 钱包连接状态 */}
        <div className="wallet-section">
          {wallet.isConnected ? (
            <div className="wallet-connected">
              <p>Connected: {wallet.connection?.address}</p>
              <p>Network: {wallet.connection?.network}</p>
              <p>Balance: {wallet.connection?.balance}</p>
              <button onClick={handleSwitchToArbitrum}>
                Switch to Arbitrum
              </button>
              <button onClick={handleDisconnectWallet}>
                Disconnect
              </button>
            </div>
          ) : (
            <button onClick={handleConnectWallet}>
              Connect Wallet
            </button>
          )}
        </div>
      </div>

      {/* 市场数据 */}
      <div className="market-data-section">
        <h2>Market Data</h2>
        {marketData.loading ? (
          <p>Loading market data...</p>
        ) : marketData.error ? (
          <p>Error: {marketData.error}</p>
        ) : (
          <div className="market-data-grid">
            {marketData.marketData?.map((data: any) => (
              <div key={data.symbol} className="market-data-item">
                <h3>{data.symbol}</h3>
                <p>Price: ${data.price}</p>
                <p>Change 24h: {data.change24h}%</p>
                <p>Volume: ${data.volume24h}</p>
                <p>Market Cap: ${data.marketCap}</p>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* 用户持仓 */}
      {wallet.isConnected && (
        <div className="positions-section">
          <h2>Your Positions</h2>
          {positions.loading ? (
            <p>Loading positions...</p>
          ) : positions.error ? (
            <p>Error: {positions.error}</p>
          ) : (
            <div className="positions-grid">
              {positions.positions?.map((position: any) => (
                <div key={position.symbol} className="position-item">
                  <h3>{position.symbol}</h3>
                  <p>Side: {position.side}</p>
                  <p>Size: {position.size}</p>
                  <p>Entry Price: ${position.entryPrice}</p>
                  <p>Mark Price: ${position.markPrice}</p>
                  <p>PnL: ${position.pnl} ({position.pnlPercentage}%)</p>
                  <p>Leverage: {position.leverage}x</p>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* 钱包余额 */}
      {wallet.isConnected && (
        <div className="balances-section">
          <h2>Wallet Balances</h2>
          {balances.loading ? (
            <p>Loading balances...</p>
          ) : balances.error ? (
            <p>Error: {balances.error}</p>
          ) : (
            <div className="balances-grid">
              {balances.balances?.map((balance: any) => (
                <div key={balance.token} className="balance-item">
                  <h3>{balance.token}</h3>
                  <p>Balance: {balance.balance}</p>
                  <p>Available: {balance.availableBalance}</p>
                  <p>Locked: {balance.lockedBalance}</p>
                  <p>USD Value: ${balance.usdValue}</p>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* LBA 项目 */}
      <div className="lba-section">
        <h2>Liquidity Bootstrap Auctions</h2>
        {lbaProjects.loading ? (
          <p>Loading LBA projects...</p>
        ) : lbaProjects.error ? (
          <p>Error: {lbaProjects.error}</p>
        ) : (
          <div className="lba-projects-grid">
            {lbaProjects.projects.map((project) => (
              <div key={project.id} className="lba-project-item">
                <h3>{project.name} ({project.symbol})</h3>
                <p>Status: {project.status}</p>
                <p>Target Raise: ${project.targetRaise}</p>
                <p>Current Raise: ${project.currentRaise}</p>
                <p>Participants: {project.participants}</p>
                <p>Price: ${project.price}</p>
                <p>Price Change: {project.priceChange}%</p>
                {project.logoUrl && (
                  <img src={project.logoUrl} alt={project.name} width="50" height="50" />
                )}
                {wallet.isConnected && project.status === 'live' && (
                  <button 
                    onClick={() => handleParticipateInLBA(project.id, 100)}
                    className="participate-button"
                  >
                    Participate (100 USDC)
                  </button>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

export default VertexTradingInterface;




