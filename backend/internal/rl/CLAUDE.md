# 强化学习模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Stable-Baselines3**: `../../references/stable-baselines3/`
  - 核心文件: `stable_baselines3/common/base_class.py` - RL 算法基类
  - 核心文件: `stable_baselines3/ppo/ppo.py` - PPO 算法实现
  - 核心文件: `stable_baselines3/common/policies.py` - 策略网络
  - 用途: RL 算法实现、策略训练、模型评估

- **Ray RLlib**: `../../references/ray/rllib/`
  - 核心文件: `ray/rllib/algorithms/algorithm.py` - 分布式训练
  - 核心文件: `ray/rllib/policy/policy.py` - 策略管理
  - 核心文件: `ray/rllib/env/multi_agent_env.py` - 多智能体环境
  - 用途: 分布式 RL 训练、多智能体协作、大规模并行

- **OpenAI Gymnasium**: `../../references/gymnasium/`
  - 核心文件: `gymnasium/core.py` - 环境接口
  - 核心文件: `gymnasium/spaces/` - 状态动作空间
  - 用途: 环境定义、状态空间、动作空间

### 架构对比

**Stable-Baselines3 架构**:
```
Stable-Baselines3:
├── Algorithms (算法)
│   ├── PPO, A2C, SAC, TD3
│   ├── On-Policy / Off-Policy
│   └── Model-Free RL
├── Policies (策略)
│   ├── MlpPolicy (全连接)
│   ├── CnnPolicy (卷积)
│   └── MultiInputPolicy (多输入)
└── Training (训练)
    ├── Vectorized Envs (向量化环境)
    ├── Callbacks (回调)
    └── Evaluation (评估)
```

**Ray RLlib 架构**:
```
Ray RLlib:
├── Distributed Training (分布式训练)
│   ├── Parallel Rollouts (并行采样)
│   ├── GPU Acceleration (GPU 加速)
│   └── Multi-Node Training (多节点)
├── Multi-Agent (多智能体)
│   ├── Centralized Training (中心化训练)
│   ├── Decentralized Execution (去中心化执行)
│   └── Communication (通信)
└── Scalability (可扩展性)
    ├── Auto-Scaling (自动扩展)
    └── Resource Management (资源管理)
```

**GAAS RL 适配**:
```
GAAS RL:
├── Agent Management - 参考 Stable-Baselines3
│   ├── PPO, DQN 算法
│   ├── 策略网络定义
│   ├── 训练循环
│   └── 模型保存/加载
├── Distributed Training - 参考 Ray RLlib
│   ├── K8s Pod 分布式训练
│   ├── GPU 资源调度
│   ├── 多租户隔离
│   └── 训练任务队列
├── Environment - 参考 Gymnasium
│   ├── 工具选择环境
│   ├── 状态空间定义
│   ├── 动作空间定义
│   └── 奖励函数设计
└── Inference Service - 扩展
    ├── 多租户推理服务
    ├── 模型版本管理
    ├── A/B 测试
    └── 性能监控
```

### 代码示例

参考 `stable_baselines3/ppo/ppo.py:100-180`:
```python
# 我们的 RL Agent 实现（参考 Stable-Baselines3）
class RLAgent:
    def __init__(self, policy_type: str, env_config: dict):
        self.policy_type = policy_type
        self.env = self._create_env(env_config)
        self.model = self._create_model()

    def _create_model(self):
        """创建 RL 模型（参考 Stable-Baselines3）"""
        if self.policy_type == "ppo":
            from stable_baselines3 import PPO
            return PPO(
                "MlpPolicy",
                self.env,
                learning_rate=3e-4,
                n_steps=2048,
                batch_size=64,
                n_epochs=10,
                gamma=0.99,
                gae_lambda=0.95,
                clip_range=0.2,
                verbose=1
            )
        elif self.policy_type == "dqn":
            from stable_baselines3 import DQN
            return DQN(
                "MlpPolicy",
                self.env,
                learning_rate=1e-4,
                buffer_size=100000,
                batch_size=32,
                gamma=0.99,
                exploration_fraction=0.1,
                verbose=1
            )
        else:
            raise ValueError(f"Unsupported policy type: {self.policy_type}")

    def train(self, total_timesteps: int, callback=None):
        """训练模型（参考 Stable-Baselines3 训练循环）"""
        self.model.learn(
            total_timesteps=total_timesteps,
            callback=callback,
            log_interval=10,
            tb_log_name=f"rl_{self.policy_type}",
            reset_num_timesteps=False
        )

    def predict(self, observation, deterministic=True):
        """推理预测（参考 Stable-Baselines3 推理）"""
        action, _states = self.model.predict(
            observation,
            deterministic=deterministic
        )
        return action

    def save(self, path: str):
        """保存模型"""
        self.model.save(path)

    def load(self, path: str):
        """加载模型"""
        if self.policy_type == "ppo":
            from stable_baselines3 import PPO
            self.model = PPO.load(path, env=self.env)
        elif self.policy_type == "dqn":
            from stable_baselines3 import DQN
            self.model = DQN.load(path, env=self.env)
```

参考 `ray/rllib/algorithms/algorithm.py:200-300`:
```python
# 分布式训练服务（参考 Ray RLlib）
import ray
from ray import tune
from ray.rllib.algorithms.ppo import PPOConfig

class DistributedTrainingService:
    def __init__(self, num_workers: int = 4, num_gpus: int = 1):
        """初始化分布式训练（参考 Ray RLlib）"""
        if not ray.is_initialized():
            ray.init(
                num_cpus=num_workers * 2,
                num_gpus=num_gpus,
                include_dashboard=True
            )

        self.num_workers = num_workers
        self.num_gpus = num_gpus

    def train_distributed(self, config: dict):
        """分布式训练（参考 Ray RLlib）"""
        # 配置 PPO 算法
        ppo_config = (
            PPOConfig()
            .environment(env=config["env_name"])
            .framework("torch")
            .rollouts(
                num_rollout_workers=self.num_workers,
                num_envs_per_worker=1,
                rollout_fragment_length=200
            )
            .training(
                train_batch_size=4000,
                sgd_minibatch_size=128,
                num_sgd_iter=30,
                lr=3e-4,
                gamma=0.99,
                lambda_=0.95,
                clip_param=0.2
            )
            .resources(
                num_gpus=self.num_gpus,
                num_cpus_per_worker=1
            )
            .debugging(log_level="INFO")
        )

        # 启动训练
        tuner = tune.Tuner(
            "PPO",
            param_space=ppo_config.to_dict(),
            run_config=tune.RunConfig(
                stop={"training_iteration": config.get("max_iterations", 1000)},
                checkpoint_config=tune.CheckpointConfig(
                    checkpoint_frequency=10,
                    checkpoint_at_end=True
                )
            )
        )

        results = tuner.fit()
        return results.get_best_result()

    def shutdown(self):
        """关闭 Ray"""
        ray.shutdown()
```

参考 `gymnasium/core.py:50-150`:
```python
# 自定义环境（参考 Gymnasium）
import gymnasium as gym
from gymnasium import spaces
import numpy as np

class ToolSelectionEnv(gym.Env):
    """工具选择环境（参考 Gymnasium Env 接口）"""

    metadata = {"render_modes": ["human"], "render_fps": 30}

    def __init__(self, config: dict):
        super().__init__()

        # 定义状态空间（参考 Gymnasium Spaces）
        self.observation_space = spaces.Dict({
            "task_type": spaces.Box(low=0, high=1, shape=(10,), dtype=np.float32),
            "task_complexity": spaces.Box(low=0, high=1, shape=(1,), dtype=np.float32),
            "context_length": spaces.Box(low=0, high=1, shape=(1,), dtype=np.float32),
            "tool_history": spaces.Box(low=0, high=1, shape=(7,), dtype=np.float32),
            "user_preference": spaces.Box(low=0, high=1, shape=(7,), dtype=np.float32),
        })

        # 定义动作空间（7种工具）
        self.action_space = spaces.Discrete(7)

        self.tools = [
            "claude_cli", "gemini_cli", "openai_cli",
            "opencoder_cli", "rag_retrieval", "mcp_tool",
            "direct_response"
        ]

        self.config = config
        self.state = None
        self.steps = 0

    def reset(self, seed=None, options=None):
        """重置环境（参考 Gymnasium reset 接口）"""
        super().reset(seed=seed)

        # 初始化状态
        self.state = {
            "task_type": self.observation_space["task_type"].sample(),
            "task_complexity": self.observation_space["task_complexity"].sample(),
            "context_length": self.observation_space["context_length"].sample(),
            "tool_history": np.zeros(7, dtype=np.float32),
            "user_preference": self.observation_space["user_preference"].sample(),
        }
        self.steps = 0

        return self.state, {}

    def step(self, action):
        """执行动作（参考 Gymnasium step 接口）"""
        # 选择工具
        selected_tool = self.tools[action]

        # 模拟工具执行
        success = np.random.random() > 0.2  # 80% 成功率
        duration = np.random.uniform(0.5, 5.0)  # 响应时间
        tokens_used = np.random.randint(100, 5000)  # Token 使用

        # 计算奖励
        reward = self._compute_reward(success, duration, tokens_used)

        # 更新状态
        self.state["tool_history"][action] += 1
        self.steps += 1

        # 检查是否终止
        terminated = self.steps >= self.config.get("max_steps", 100)
        truncated = False

        return self.state, reward, terminated, truncated, {
            "tool": selected_tool,
            "success": success,
            "duration": duration,
            "tokens_used": tokens_used
        }

    def _compute_reward(self, success, duration, tokens_used):
        """奖励函数（自定义逻辑）"""
        reward = 0.0

        # 成功奖励
        if success:
            reward += 1.0
        else:
            reward -= 0.5

        # 效率奖励（响应时间）
        time_reward = max(0, 1.0 - duration / 10.0)
        reward += 0.3 * time_reward

        # 成本惩罚（Token 使用）
        cost_penalty = tokens_used / 10000.0
        reward -= 0.2 * cost_penalty

        return reward

    def render(self):
        """渲染环境"""
        if self.render_mode == "human":
            print(f"Step: {self.steps}, State: {self.state}")

    def close(self):
        """关闭环境"""
        pass
```

### 核心创新

**相比 Stable-Baselines3 和 Ray RLlib 的扩展**:
1. **工具选择优化**: 专门针对 CLI 工具选择场景设计的 RL 环境
2. **多租户推理**: 每个用户独立的 RL 推理服务，K8s Pod 隔离
3. **在线学习**: 支持实时反馈和增量更新，持续优化策略
4. **Go 服务层**: 使用 Go 实现高性能推理服务，Python 仅用于训练
5. **A/B 测试**: 支持多策略并行测试，自动选择最优策略
6. **成本优化**: 奖励函数考虑 Token 成本，优化资源使用
7. **用户偏好学习**: 学习用户的工具使用习惯，个性化推荐

## 模块职责

强化学习模块负责：
1. RL 推理服务
2. 策略训练和优化
3. 工具选择优化
4. 反馈学习

## 目录结构

```
rl/
├── inference/          # RL 推理
│   ├── client.go      # 推理客户端
│   ├── server.go      # 推理服务
│   └── cache.go       # 推理缓存
├── training/           # 策略训练
│   ├── trainer.go     # 训练器
│   ├── dataset.go     # 数据集管理
│   └── checkpoint.go  # 检查点管理
├── policy/             # 策略管理
│   ├── policy.go      # 策略接口
│   ├── dqn.go         # DQN 策略
│   ├── ppo.go         # PPO 策略
│   └── bandit.go      # Multi-Armed Bandit
└── feedback/           # 反馈处理
    ├── collector.go   # 反馈收集
    ├── processor.go   # 反馈处理
    └── reward.go      # 奖励计算
```

## RL 推理系统

### 1. 推理客户端
```go
// RL 推理客户端
type RLClient struct {
    endpoint string
    client   *http.Client
    cache    *RLCache
}

// 推断最佳工具
func (c *RLClient) InferBestTool(ctx context.Context, task *Task) (string, float64, error) {
    // 1. 检查缓存
    if cached := c.cache.Get(task.Hash()); cached != nil {
        return cached.Tool, cached.Score, nil
    }

    // 2. 构建状态向量
    state := c.buildStateVector(task)

    // 3. 调用推理服务
    resp, err := c.infer(ctx, state)
    if err != nil {
        return "", 0, err
    }

    // 4. 缓存结果
    c.cache.Set(task.Hash(), resp)

    return resp.Tool, resp.Score, nil
}

// 获取所有工具评分
func (c *RLClient) GetToolScores(ctx context.Context, task *Task) (map[string]float64, error) {
    state := c.buildStateVector(task)
    return c.inferAll(ctx, state)
}

// 更新策略
func (c *RLClient) UpdatePolicy(ctx context.Context, feedback *Feedback) error {
    return c.sendFeedback(ctx, feedback)
}
```

### 2. 状态表示
```go
// 任务状态向量
type StateVector struct {
    TaskType      []float32 // One-hot 编码
    TaskComplexity float32  // 任务复杂度
    ContextLength  float32  // 上下文长度
    ToolHistory    []float32 // 历史工具使用
    UserPreference []float32 // 用户偏好
    TimeOfDay      float32  // 时间特征
}

// 构建状态向量
func (c *RLClient) buildStateVector(task *Task) *StateVector {
    return &StateVector{
        TaskType:      encodeTaskType(task.Type),
        TaskComplexity: estimateComplexity(task),
        ContextLength:  float32(len(task.Context)),
        ToolHistory:    c.getToolHistory(task.UserID),
        UserPreference: c.getUserPreference(task.UserID),
        TimeOfDay:      float32(time.Now().Hour()) / 24.0,
    }
}
```

### 3. 动作空间
```go
// 工具动作
type ToolAction struct {
    Tool       string  // 工具名称
    Confidence float64 // 置信度
    Reason     string  // 选择原因
}

// 动作空间
var ActionSpace = []string{
    "claude_cli",
    "gemini_cli",
    "openai_cli",
    "opencoder_cli",
    "rag_retrieval",
    "mcp_tool",
    "direct_response",
}
```

## 策略训练

### 1. DQN 策略
```go
// DQN 配置
type DQNConfig struct {
    StateSize     int
    ActionSize    int
    HiddenSize    int
    LearningRate  float64
    Gamma         float64 // 折扣因子
    Epsilon       float64 // 探索率
    EpsilonDecay  float64
    EpsilonMin    float64
    BatchSize     int
    MemorySize    int
    TargetUpdate  int
}

// DQN 训练器
type DQNTrainer struct {
    config      DQNConfig
    qNetwork    *QNetwork
    targetNet   *QNetwork
    memory      *ReplayMemory
    optimizer   *Optimizer
}

// 训练步骤
func (t *DQNTrainer) TrainStep(batch *Batch) (float64, error) {
    // 1. 计算当前 Q 值
    currentQ := t.qNetwork.Forward(batch.States)

    // 2. 计算目标 Q 值
    nextQ := t.targetNet.Forward(batch.NextStates)
    targetQ := batch.Rewards + t.config.Gamma * maxQ(nextQ) * (1 - batch.Dones)

    // 3. 计算损失
    loss := mse(currentQ, targetQ)

    // 4. 反向传播
    t.optimizer.ZeroGrad()
    loss.Backward()
    t.optimizer.Step()

    return loss.Item(), nil
}
```

### 2. Multi-Armed Bandit
```go
// UCB Bandit
type UCBBandit struct {
    arms    []string
    counts  map[string]int
    values  map[string]float64
    c       float64 // 探索参数
}

// 选择动作
func (b *UCBBandit) Select() string {
    totalCount := 0
    for _, c := range b.counts {
        totalCount += c
    }

    bestArm := ""
    bestUCB := -math.MaxFloat64

    for _, arm := range b.arms {
        if b.counts[arm] == 0 {
            return arm // 未探索的优先
        }

        ucb := b.values[arm] + b.c*math.Sqrt(math.Log(float64(totalCount))/float64(b.counts[arm]))
        if ucb > bestUCB {
            bestUCB = ucb
            bestArm = arm
        }
    }

    return bestArm
}

// 更新
func (b *UCBBandit) Update(arm string, reward float64) {
    b.counts[arm]++
    n := float64(b.counts[arm])
    b.values[arm] = b.values[arm] + (reward-b.values[arm])/n
}
```

## 奖励设计

```go
// 奖励函数
type RewardFunction interface {
    Calculate(action *Action, result *Result) float64
}

// 复合奖励
type CompositeReward struct {
    weights map[string]float64
}

func (r *CompositeReward) Calculate(action *Action, result *Result) float64 {
    reward := 0.0

    // 1. 成功奖励
    if result.Success {
        reward += r.weights["success"] * 1.0
    } else {
        reward += r.weights["failure"] * -0.5
    }

    // 2. 效率奖励 (响应时间)
    timeReward := math.Max(0, 1.0-result.Duration.Seconds()/10.0)
    reward += r.weights["efficiency"] * timeReward

    // 3. 质量奖励 (用户反馈)
    if result.UserRating > 0 {
        reward += r.weights["quality"] * (result.UserRating - 3) / 2.0
    }

    // 4. 成本奖励 (Token 使用)
    costPenalty := float64(result.TokensUsed) / 10000.0
    reward -= r.weights["cost"] * costPenalty

    return reward
}
```

## RL Pod 部署

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rl-inference-service
  namespace: gaas
spec:
  replicas: 3
  selector:
    matchLabels:
      app: rl-inference
  template:
    metadata:
      labels:
        app: rl-inference
    spec:
      containers:
        - name: rl-inference
          image: gaas/rl-inference:latest
          resources:
            requests:
              memory: "4Gi"
              cpu: "2"
              nvidia.com/gpu: "1"
            limits:
              memory: "8Gi"
              cpu: "4"
              nvidia.com/gpu: "1"
          env:
            - name: MODEL_PATH
              value: "/models/policy.pt"
            - name: REDIS_URL
              value: "redis://redis:6379"
          ports:
            - containerPort: 8080
          volumeMounts:
            - name: models
              mountPath: /models
      volumes:
        - name: models
          persistentVolumeClaim:
            claimName: rl-models-pvc
```

## 开发要点

1. **推理性能**
   - 模型量化
   - 批量推理
   - 结果缓存

2. **训练稳定性**
   - 经验回放
   - 目标网络
   - 梯度裁剪

3. **在线学习**
   - 增量更新
   - 探索-利用平衡
   - A/B 测试
