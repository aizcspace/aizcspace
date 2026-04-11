// HARVESTER API集成服务
export interface VMConfig {
  name: string;
  cpu: number;
  memory: number; // in GB
  disk: number; // in GB
  image: string;
  network: string;
  tokenCost: number; // 代币成本
}

export interface K8SClusterConfig {
  name: string;
  masterVMs: VMConfig[];
  workerVMs: VMConfig[];
  storage: VolumeConfig[];
  networking: NetworkConfig;
  addons: string[];
  tokenCost: number; // 代币成本
}

export interface VolumeConfig {
  name: string;
  size: number; // in GB
  type: 'ssd' | 'hdd';
  tokenCost: number; // 代币成本
}

export interface NetworkConfig {
  name: string;
  cni: string;
  serviceCIDR: string;
  podCIDR: string;
  tokenCost: number; // 代币成本
}

export interface TokenPricing {
  vm: {
    cpu: number; // 代币/CPU核心/小时
    memory: number; // 代币/GB/小时
    disk: number; // 代币/GB/小时
  };
  storage: {
    ssd: number; // 代币/GB/小时
    hdd: number; // 代币/GB/小时
  };
  network: {
    bandwidth: number; // 代币/Mbps/小时
  };
  k8s: {
    cluster: number; // 代币/集群/小时
    node: number; // 代币/节点/小时
  };
}

export interface TokenUsage {
  id: string;
  operation: string;
  resourceType: 'vm' | 'cluster' | 'storage' | 'network';
  resourceId: string;
  tokenCost: number;
  timestamp: Date;
  status: 'pending' | 'completed' | 'failed';
}

export interface VM {
  id: string;
  name: string;
  status: 'running' | 'stopped' | 'creating' | 'error';
  cpu: number;
  memory: number;
  disk: number;
  image: string;
  network: string;
  tokenCost: number;
  createdAt: Date;
  lastModified: Date;
}

export interface K8SCluster {
  id: string;
  name: string;
  status: 'creating' | 'running' | 'stopped' | 'error' | 'updating';
  masterVMs: VM[];
  workerVMs: VM[];
  storage: VolumeConfig[];
  networking: NetworkConfig;
  addons: string[];
  tokenCost: number;
  createdAt: Date;
  lastModified: Date;
}

export interface Volume {
  id: string;
  name: string;
  size: number;
  type: 'ssd' | 'hdd';
  status: 'available' | 'attached' | 'error';
  tokenCost: number;
  createdAt: Date;
}

export interface Network {
  id: string;
  name: string;
  cni: string;
  serviceCIDR: string;
  podCIDR: string;
  status: 'active' | 'inactive' | 'error';
  tokenCost: number;
  createdAt: Date;
}

export interface Image {
  id: string;
  name: string;
  size: number;
  status: 'available' | 'uploading' | 'error';
  createdAt: Date;
}

export class HarvesterAPI {
  private baseUrl: string;
  private apiKey: string;
  private tokenBalance: number = 0;

  constructor(baseUrl: string, apiKey: string) {
    this.baseUrl = baseUrl;
    this.apiKey = apiKey;
  }

  // 获取代币余额
  async getTokenBalance(): Promise<number> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/tokens/balance`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch token balance');
      }
      
      const data = await response.json();
      this.tokenBalance = data.balance;
      return data.balance;
    } catch (error) {
      console.error('Error fetching token balance:', error);
      return 0;
    }
  }

  // 扣除代币
  async deductTokens(amount: number, operation: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/tokens/deduct`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({
          amount,
          operation,
          timestamp: new Date().toISOString()
        })
      });
      
      if (!response.ok) {
        throw new Error('Failed to deduct tokens');
      }
      
      const data = await response.json();
      this.tokenBalance = data.newBalance;
      return data.success;
    } catch (error) {
      console.error('Error deducting tokens:', error);
      return false;
    }
  }

  // 获取代币使用记录
  async getTokenUsage(period: string): Promise<TokenUsage[]> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/tokens/usage?period=${period}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch token usage');
      }
      
      const data = await response.json();
      return data.usage;
    } catch (error) {
      console.error('Error fetching token usage:', error);
      return [];
    }
  }

  // 获取代币定价
  async getTokenPricing(): Promise<TokenPricing> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/tokens/pricing`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch token pricing');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching token pricing:', error);
      return {
        vm: { cpu: 10, memory: 5, disk: 2 },
        storage: { ssd: 3, hdd: 1 },
        network: { bandwidth: 0.5 },
        k8s: { cluster: 50, node: 20 }
      };
    }
  }

  // 创建虚拟机
  async createVM(vmConfig: VMConfig): Promise<VM> {
    try {
      // 检查代币余额
      if (this.tokenBalance < vmConfig.tokenCost) {
        throw new Error('Insufficient token balance');
      }

      const response = await fetch(`${this.baseUrl}/api/v1/vms`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(vmConfig)
      });
      
      if (!response.ok) {
        throw new Error('Failed to create VM');
      }
      
      const vm = await response.json();
      
      // 扣除代币
      await this.deductTokens(vmConfig.tokenCost, `create-vm-${vm.id}`);
      
      return vm;
    } catch (error) {
      console.error('Error creating VM:', error);
      throw error;
    }
  }

  // 获取虚拟机
  async getVM(vmId: string): Promise<VM> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch VM');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching VM:', error);
      throw error;
    }
  }

  // 更新虚拟机
  async updateVM(vmId: string, config: VMConfig): Promise<VM> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}`, {
        method: 'PUT',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(config)
      });
      
      if (!response.ok) {
        throw new Error('Failed to update VM');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error updating VM:', error);
      throw error;
    }
  }

  // 删除虚拟机
  async deleteVM(vmId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error deleting VM:', error);
      return false;
    }
  }

  // 启动虚拟机
  async startVM(vmId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}/start`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error starting VM:', error);
      return false;
    }
  }

  // 停止虚拟机
  async stopVM(vmId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}/stop`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error stopping VM:', error);
      return false;
    }
  }

  // 重启虚拟机
  async restartVM(vmId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/vms/${vmId}/restart`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error restarting VM:', error);
      return false;
    }
  }

  // 创建K8S集群
  async createK8SCluster(clusterConfig: K8SClusterConfig): Promise<K8SCluster> {
    try {
      // 检查代币余额
      if (this.tokenBalance < clusterConfig.tokenCost) {
        throw new Error('Insufficient token balance');
      }

      const response = await fetch(`${this.baseUrl}/api/v1/k8s/clusters`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(clusterConfig)
      });
      
      if (!response.ok) {
        throw new Error('Failed to create K8S cluster');
      }
      
      const cluster = await response.json();
      
      // 扣除代币
      await this.deductTokens(clusterConfig.tokenCost, `create-cluster-${cluster.id}`);
      
      return cluster;
    } catch (error) {
      console.error('Error creating K8S cluster:', error);
      throw error;
    }
  }

  // 获取K8S集群
  async getK8SCluster(clusterId: string): Promise<K8SCluster> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/k8s/clusters/${clusterId}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch K8S cluster');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching K8S cluster:', error);
      throw error;
    }
  }

  // 更新K8S集群
  async updateK8SCluster(clusterId: string, config: K8SClusterConfig): Promise<K8SCluster> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/k8s/clusters/${clusterId}`, {
        method: 'PUT',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(config)
      });
      
      if (!response.ok) {
        throw new Error('Failed to update K8S cluster');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error updating K8S cluster:', error);
      throw error;
    }
  }

  // 删除K8S集群
  async deleteK8SCluster(clusterId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/k8s/clusters/${clusterId}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error deleting K8S cluster:', error);
      return false;
    }
  }

  // 创建存储卷
  async createVolume(volumeConfig: VolumeConfig): Promise<Volume> {
    try {
      // 检查代币余额
      if (this.tokenBalance < volumeConfig.tokenCost) {
        throw new Error('Insufficient token balance');
      }

      const response = await fetch(`${this.baseUrl}/api/v1/volumes`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(volumeConfig)
      });
      
      if (!response.ok) {
        throw new Error('Failed to create volume');
      }
      
      const volume = await response.json();
      
      // 扣除代币
      await this.deductTokens(volumeConfig.tokenCost, `create-volume-${volume.id}`);
      
      return volume;
    } catch (error) {
      console.error('Error creating volume:', error);
      throw error;
    }
  }

  // 获取存储卷
  async getVolume(volumeId: string): Promise<Volume> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/volumes/${volumeId}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch volume');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching volume:', error);
      throw error;
    }
  }

  // 删除存储卷
  async deleteVolume(volumeId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/volumes/${volumeId}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error deleting volume:', error);
      return false;
    }
  }

  // 创建网络
  async createNetwork(networkConfig: NetworkConfig): Promise<Network> {
    try {
      // 检查代币余额
      if (this.tokenBalance < networkConfig.tokenCost) {
        throw new Error('Insufficient token balance');
      }

      const response = await fetch(`${this.baseUrl}/api/v1/networks`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(networkConfig)
      });
      
      if (!response.ok) {
        throw new Error('Failed to create network');
      }
      
      const network = await response.json();
      
      // 扣除代币
      await this.deductTokens(networkConfig.tokenCost, `create-network-${network.id}`);
      
      return network;
    } catch (error) {
      console.error('Error creating network:', error);
      throw error;
    }
  }

  // 获取网络
  async getNetwork(networkId: string): Promise<Network> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/networks/${networkId}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch network');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching network:', error);
      throw error;
    }
  }

  // 删除网络
  async deleteNetwork(networkId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/networks/${networkId}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error deleting network:', error);
      return false;
    }
  }

  // 上传镜像
  async uploadImage(imageFile: File): Promise<Image> {
    try {
      const formData = new FormData();
      formData.append('image', imageFile);
      
      const response = await fetch(`${this.baseUrl}/api/v1/images/upload`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`
        },
        body: formData
      });
      
      if (!response.ok) {
        throw new Error('Failed to upload image');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error uploading image:', error);
      throw error;
    }
  }

  // 获取镜像
  async getImage(imageId: string): Promise<Image> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/images/${imageId}`, {
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      if (!response.ok) {
        throw new Error('Failed to fetch image');
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error fetching image:', error);
      throw error;
    }
  }

  // 删除镜像
  async deleteImage(imageId: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/api/v1/images/${imageId}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${this.apiKey}`,
          'Content-Type': 'application/json'
        }
      });
      
      return response.ok;
    } catch (error) {
      console.error('Error deleting image:', error);
      return false;
    }
  }
}

// 创建HARVESTER API实例
export const harvesterAPI = new HarvesterAPI(
  import.meta.env.VITE_HARVESTER_API_URL || 'https://harvester-api.example.com',
  import.meta.env.VITE_HARVESTER_API_KEY || ''
);
