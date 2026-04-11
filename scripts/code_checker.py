#!/usr/bin/env python3
"""
GAAS Platform - 代码实现检查脚本
检查前端和后端代码是否实现了业务逻辑文档中定义的功能
"""

import os
import json
import re
import subprocess
from datetime import datetime
from pathlib import Path
from typing import Dict, List, Tuple, Optional

class GAASCodeChecker:
    """GAAS 代码实现检查器"""
    
    def __init__(self, project_root: str = "/home/anzhe/gaas-platform"):
        self.project_root = Path(project_root)
        self.backend_dir = self.project_root / "backend"
        self.frontend_dir = self.project_root / "frontend"
        self.check_results = {
            "timestamp": datetime.now().isoformat(),
            "backend": {},
            "frontend": {},
            "issues": [],
            "summary": {}
        }
    
    def log(self, message: str, level: str = "INFO"):
        """打印日志"""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] [{level}] {message}")
    
    def check_backend_module(self, module_name: str, module_path: str, required_files: List[str]) -> Dict:
        """检查后端模块实现"""
        result = {
            "name": module_name,
            "path": module_path,
            "exists": False,
            "required_files_found": [],
            "required_files_missing": [],
            "api_handlers": [],
            "models": [],
            "services": [],
            "completeness": 0.0,
            "issues": []
        }
        
        full_path = self.backend_dir / "internal" / module_path
        
        # 检查模块目录是否存在
        if not full_path.exists():
            result["issues"].append(f"模块目录不存在: {full_path}")
            return result
        
        result["exists"] = True
        
        # 检查必需文件
        for file_pattern in required_files:
            found = list(full_path.rglob(file_pattern))
            if found:
                result["required_files_found"].append(str(found[0].relative_to(self.project_root)))
            else:
                result["required_files_missing"].append(file_pattern)
        
        # 扫描 Go 文件
        go_files = list(full_path.rglob("*.go"))
        
        for go_file in go_files:
            content = go_file.read_text(encoding='utf-8', errors='ignore')
            
            # 检查 API handlers
            if 'handler' in go_file.name.lower() or 'Handler' in content:
                if 'func' in content and ('gin.Context' in content or 'http.ResponseWriter' in content):
                    result["api_handlers"].append(go_file.name)
            
            # 检查 Models
            if 'type' in content and 'struct' in content:
                if re.search(r'type\s+\w+\s+struct', content):
                    result["models"].append(go_file.name)
            
            # 检查 Services
            if 'service' in go_file.name.lower() or 'Service' in content:
                result["services"].append(go_file.name)
        
        # 计算完成度
        total_required = len(required_files)
        found_required = len(result["required_files_found"])
        result["completeness"] = (found_required / total_required * 100) if total_required > 0 else 0
        
        return result
    
    def check_frontend_module(self, module_name: str, module_path: str, required_components: List[str]) -> Dict:
        """检查前端模块实现"""
        result = {
            "name": module_name,
            "path": module_path,
            "exists": False,
            "components_found": [],
            "components_missing": [],
            "has_api": False,
            "has_store": False,
            "has_types": False,
            "completeness": 0.0,
            "issues": []
        }
        
        full_path = self.frontend_dir / "src" / "features" / module_path
        
        # 检查模块目录是否存在
        if not full_path.exists():
            result["issues"].append(f"模块目录不存在: {full_path}")
            return result
        
        result["exists"] = True
        
        # 扫描 TSX/TS 文件
        ts_files = list(full_path.rglob("*.tsx")) + list(full_path.rglob("*.ts"))
        
        for ts_file in ts_files:
            file_name = ts_file.name
            result["components_found"].append(file_name)
            
            content = ts_file.read_text(encoding='utf-8', errors='ignore')
            
            # 检查 API 调用
            if 'api' in file_name.lower() or 'axios' in content or 'fetch' in content:
                result["has_api"] = True
            
            # 检查状态管理
            if 'store' in file_name.lower() or 'zustand' in content or 'create(' in content:
                result["has_store"] = True
            
            # 检查类型定义
            if 'type' in file_name.lower() or 'interface' in content:
                result["has_types"] = True
        
        # 检查缺失的组件
        for component in required_components:
            if not any(component.lower() in f.lower() for f in result["components_found"]):
                result["components_missing"].append(component)
        
        # 计算完成度
        total_components = len(required_components)
        found_components = total_components - len(result["components_missing"])
        result["completeness"] = (found_components / total_components * 100) if total_components > 0 else 50
        
        return result
    
    def check_backend_modules(self) -> Dict:
        """检查所有后端模块"""
        self.log("开始检查后端模块...")
        
        backend_modules = [
            ("API", "api", ["*.go", "handler*.go", "middleware*.go"]),
            ("Auth", "auth", ["*.go", "handler.go", "service.go", "jwt.go"]),
            ("Workspace", "workspace", ["*.go", "handler.go", "service.go", "model.go"]),
            ("Workflow", "workflow", ["*.go", "engine.go", "handler.go"]),
            ("Miner v2", "miner/v2", ["*.go", "handler.go", "service.go", "staking.go"]),
            ("Billing", "billing", ["*.go", "handler.go", "charge.go"]),
            ("Token", "token", ["*.go", "aizc.go", "ait.go"]),
            ("RAG", "rag", ["*.go", "handler.go", "retrieval.go"]),
            ("Marketplace", "marketplace", ["*.go", "handler.go", "resource.go"]),
            ("ModelMarket", "modelmarket", ["*.go", "handler.go"]),
            ("DEX", "dex", ["*.go", "handler.go", "vertex.go"]),
            ("Agent", "agent", ["*.go", "handler.go", "evolution.go"]),
            ("Hub", "hub", ["*.go", "handler.go", "skill.go", "memory.go"]),
            ("Video", "video", ["*.go", "handler.go"]),
            ("VPhone", "vphone", ["*.go", "handler.go", "service.go"]),
            ("Ecommerce", "ecommerce", ["*.go", "handler.go", "sync.go"]),
            ("Marketing", "marketing", ["*.go", "handler.go"]),
            ("Launchpad", "launchpad", ["*.go", "handler.go"]),
            ("Talent", "talent", ["*.go", "handler.go"]),
            ("Investment", "investment", ["*.go", "handler.go"]),
            ("Financial", "financial", ["*.go", "handler.go"]),
            ("Oracle", "oracle", ["*.go", "handler.go"]),
            ("Community", "community", ["*.go", "handler.go"]),
            ("Forum", "forum", ["*.go", "handler.go"]),
            ("Knowledge", "knowledge", ["*.go", "handler.go"]),
            ("Matching", "matching", ["*.go", "handler.go", "intent.go"]),
            ("FlowEngine", "flowengine", ["*.go", "handler.go"]),
            ("RL", "rl", ["*.go", "handler.go"]),
            ("Federated", "federated", ["*.go", "handler.go"]),
            ("Harvester", "harvester", ["*.go", "handler.go"]),
            ("AD", "ad", ["*.go", "handler.go"]),
            ("Wallet", "wallet", ["*.go", "handler.go", "aptos.go"]),
            ("KYC", "kyc", ["*.go", "handler.go"]),
            ("Admin", "admin", ["*.go", "handler.go"]),
            ("AIZC", "aizc", ["*.go", "handler.go"]),
            ("Gateway", "gateway", ["*.go", "bifrost.go", "deerflow.go"]),
        ]
        
        results = {}
        for name, path, required in backend_modules:
            result = self.check_backend_module(name, path, required)
            results[name] = result
            status = "✅" if result["completeness"] >= 80 else "⚠️" if result["completeness"] >= 50 else "❌"
            self.log(f"{status} {name}: {result['completeness']:.1f}% 完成度")
        
        return results
    
    def check_frontend_modules(self) -> Dict:
        """检查所有前端模块"""
        self.log("开始检查前端模块...")
        
        frontend_modules = [
            ("Auth", "auth", ["Login.tsx", "Register.tsx", "AuthProvider.tsx"]),
            ("Workspace", "workspace", ["WorkspaceList.tsx", "WorkspaceCreate.tsx", "WorkspaceSettings.tsx"]),
            ("Workflow", "workflow", ["WorkflowEditor.tsx", "WorkflowList.tsx", "NodeTypes.tsx"]),
            ("Console", "console", ["Dashboard.tsx", "Sidebar.tsx", "Layout.tsx"]),
            ("Marketplace", "marketplace", ["MarketplacePage.tsx", "ResourceCard.tsx", "Search.tsx"]),
            ("ModelMarket", "modelmarket", ["ModelList.tsx", "ModelDetail.tsx"]),
            ("Token Economy", "token-economy", ["TokenDashboard.tsx", "Staking.tsx", "Mining.tsx"]),
            ("Wallet", "wallet", ["WalletConnect.tsx", "TransactionHistory.tsx"]),
            ("DEX", "dex", ["TradingPanel.tsx", "OrderBook.tsx", "Chart.tsx"]),
            ("Investment", "investment", ["Portfolio.tsx", "InvestmentList.tsx"]),
            ("Chat", "chat", ["ChatInterface.tsx", "MessageList.tsx"]),
            ("RAG", "rag", ["KnowledgeBase.tsx", "DocumentUpload.tsx", "Search.tsx"]),
            ("MCP", "mcp", ["MCPConfig.tsx", "ServerList.tsx"]),
            ("Skill", "skill", ["SkillList.tsx", "SkillEditor.tsx"]),
            ("Video", "video", ["VideoPlayer.tsx", "VideoUpload.tsx"]),
            ("Ecommerce", "ecommerce", ["ProductList.tsx", "Cart.tsx", "Checkout.tsx"]),
            ("Marketing", "marketing", ["CampaignList.tsx", "Analytics.tsx"]),
            ("Community", "community", ["ForumList.tsx", "TopicView.tsx"]),
            ("Settings", "settings", ["Profile.tsx", "Preferences.tsx"]),
            ("AI Models", "ai-models", ["ModelList.tsx", "ModelConfig.tsx"]),
            ("AI Agents", "ai-agents", ["AgentList.tsx", "AgentConfig.tsx"]),
            ("Launchpad", "launchpad", ["ProjectList.tsx", "ProjectDetail.tsx"]),
            ("Notifications", "notifications", ["NotificationList.tsx", "Settings.tsx"]),
            ("Analytics", "analytics", ["Dashboard.tsx", "Reports.tsx"]),
        ]
        
        results = {}
        for name, path, required in frontend_modules:
            result = self.check_frontend_module(name, path, required)
            results[name] = result
            status = "✅" if result["completeness"] >= 80 else "⚠️" if result["completeness"] >= 50 else "❌"
            self.log(f"{status} {name}: {result['completeness']:.1f}% 完成度")
        
        return results
    
    def check_api_consistency(self) -> List[Dict]:
        """检查前后端 API 一致性"""
        self.log("检查 API 一致性...")
        
        issues = []
        
        # 扫描后端 API 路由
        backend_routes = set()
        api_dir = self.backend_dir / "internal" / "api"
        if api_dir.exists():
            for go_file in api_dir.rglob("*.go"):
                content = go_file.read_text(encoding='utf-8', errors='ignore')
                # 提取路由定义
                routes = re.findall(r'\.(GET|POST|PUT|DELETE|PATCH)\s*\(\s*["\']([^"\']+)', content)
                for method, path in routes:
                    backend_routes.add(f"{method}:{path}")
        
        # 扫描前端 API 调用
        frontend_calls = set()
        services_dir = self.frontend_dir / "src" / "services"
        if services_dir.exists():
            for ts_file in services_dir.rglob("*.ts"):
                content = ts_file.read_text(encoding='utf-8', errors='ignore')
                # 提取 API 调用
                calls = re.findall(r'["\'](/api/[^"\']+)["\']', content)
                for call in calls:
                    frontend_calls.add(call)
        
        # 检查一致性
        self.log(f"发现 {len(backend_routes)} 个后端路由")
        self.log(f"发现 {len(frontend_calls)} 个前端 API 调用")
        
        return issues
    
    def check_build_status(self) -> Dict:
        """检查构建状态"""
        self.log("检查构建状态...")
        
        result = {
            "backend_build": False,
            "frontend_build": False,
            "backend_errors": [],
            "frontend_errors": []
        }
        
        # 检查后端的构建
        try:
            os.chdir(self.backend_dir)
            build_result = subprocess.run(
                ["go", "build", "./cmd/server"],
                capture_output=True,
                text=True,
                timeout=120
            )
            result["backend_build"] = build_result.returncode == 0
            if build_result.returncode != 0:
                result["backend_errors"] = build_result.stderr.split("\n")[:10]
        except Exception as e:
            result["backend_errors"].append(str(e))
        
        # 检查前端构建
        try:
            os.chdir(self.frontend_dir)
            build_result = subprocess.run(
                ["npm", "run", "build"],
                capture_output=True,
                text=True,
                timeout=180
            )
            result["frontend_build"] = build_result.returncode == 0
            if build_result.returncode != 0:
                result["frontend_errors"] = build_result.stderr.split("\n")[:10]
        except Exception as e:
            result["frontend_errors"].append(str(e))
        
        return result
    
    def run_all_checks(self) -> Dict:
        """运行所有检查"""
        self.log("=" * 60)
        self.log("GAAS Platform 代码实现检查")
        self.log("=" * 60)
        
        # 检查后端模块
        self.check_results["backend"] = self.check_backend_modules()
        
        # 检查前端模块
        self.check_results["frontend"] = self.check_frontend_modules()
        
        # 检查 API 一致性
        self.check_results["api_consistency"] = self.check_api_consistency()
        
        # 检查构建状态
        self.check_results["build"] = self.check_build_status()
        
        # 生成汇总
        self.generate_summary()
        
        return self.check_results
    
    def generate_summary(self):
        """生成检查汇总"""
        backend_results = self.check_results["backend"]
        frontend_results = self.check_results["frontend"]
        
        backend_complete = sum(1 for r in backend_results.values() if r.get("completeness", 0) >= 80)
        backend_total = len(backend_results)
        
        frontend_complete = sum(1 for r in frontend_results.values() if r.get("completeness", 0) >= 80)
        frontend_total = len(frontend_results)
        
        self.check_results["summary"] = {
            "backend": {
                "total_modules": backend_total,
                "complete_modules": backend_complete,
                "completion_rate": (backend_complete / backend_total * 100) if backend_total > 0 else 0
            },
            "frontend": {
                "total_modules": frontend_total,
                "complete_modules": frontend_complete,
                "completion_rate": (frontend_complete / frontend_total * 100) if frontend_total > 0 else 0
            },
            "build_status": self.check_results.get("build", {})
        }
        
        self.log("=" * 60)
        self.log("检查汇总")
        self.log("=" * 60)
        self.log(f"后端模块: {backend_complete}/{backend_total} 完成 ({self.check_results['summary']['backend']['completion_rate']:.1f}%)")
        self.log(f"前端模块: {frontend_complete}/{frontend_total} 完成 ({self.check_results['summary']['frontend']['completion_rate']:.1f}%)")
        
        build_status = self.check_results.get("build", {})
        backend_build = "✅" if build_status.get("backend_build") else "❌"
        frontend_build = "✅" if build_status.get("frontend_build") else "❌"
        self.log(f"后端构建: {backend_build}")
        self.log(f"前端构建: {frontend_build}")
    
    def save_report(self, output_path: str = None):
        """保存检查报告"""
        if output_path is None:
            output_path = self.project_root / "reports" / f"code_check_{datetime.now().strftime('%Y%m%d_%H%M%S')}.json"
        
        output_path = Path(output_path)
        output_path.parent.mkdir(parents=True, exist_ok=True)
        
        with open(output_path, 'w', encoding='utf-8') as f:
            json.dump(self.check_results, f, indent=2, ensure_ascii=False)
        
        self.log(f"报告已保存: {output_path}")
        return output_path
    
    def generate_markdown_report(self, output_path: str = None) -> str:
        """生成 Markdown 格式报告"""
        if output_path is None:
            output_path = self.project_root / "reports" / f"code_check_{datetime.now().strftime('%Y%m%d_%H%M%S')}.md"
        
        output_path = Path(output_path)
        output_path.parent.mkdir(parents=True, exist_ok=True)
        
        lines = [
            "# GAAS Platform - 代码实现检查报告",
            "",
            f"**检查时间**: {self.check_results['timestamp']}",
            "",
            "## 📊 汇总",
            "",
        ]
        
        summary = self.check_results.get("summary", {})
        backend_summary = summary.get("backend", {})
        frontend_summary = summary.get("frontend", {})
        build_status = summary.get("build_status", {})
        
        lines.extend([
            "| 类别 | 总数 | 完成 | 完成率 |",
            "|------|------|------|--------|",
            f"| 后端模块 | {backend_summary.get('total_modules', 0)} | {backend_summary.get('complete_modules', 0)} | {backend_summary.get('completion_rate', 0):.1f}% |",
            f"| 前端模块 | {frontend_summary.get('total_modules', 0)} | {frontend_summary.get('complete_modules', 0)} | {frontend_summary.get('completion_rate', 0):.1f}% |",
            "",
            "### 构建状态",
            "",
            f"- 后端构建: {'✅ 成功' if build_status.get('backend_build') else '❌ 失败'}",
            f"- 前端构建: {'✅ 成功' if build_status.get('frontend_build') else '❌ 失败'}",
            "",
            "## 🔧 后端模块详情",
            "",
            "| 模块 | 状态 | 完成度 | 问题 |",
            "|------|------|--------|------|",
        ])
        
        for name, result in self.check_results.get("backend", {}).items():
            status = "✅" if result.get("completeness", 0) >= 80 else "⚠️" if result.get("completeness", 0) >= 50 else "❌"
            issues = len(result.get("issues", []))
            lines.append(f"| {name} | {status} | {result.get('completeness', 0):.1f}% | {issues} 个问题 |")
        
        lines.extend([
            "",
            "## 🎨 前端模块详情",
            "",
            "| 模块 | 状态 | 完成度 | 问题 |",
            "|------|------|--------|------|",
        ])
        
        for name, result in self.check_results.get("frontend", {}).items():
            status = "✅" if result.get("completeness", 0) >= 80 else "⚠️" if result.get("completeness", 0) >= 50 else "❌"
            issues = len(result.get("issues", []))
            lines.append(f"| {name} | {status} | {result.get('completeness', 0):.1f}% | {issues} 个问题 |")
        
        lines.extend([
            "",
            "## ❌ 需要关注的问题",
            "",
        ])
        
        # 收集所有问题
        all_issues = []
        for name, result in self.check_results.get("backend", {}).items():
            for issue in result.get("issues", []):
                all_issues.append(f"**后端 - {name}**: {issue}")
        
        for name, result in self.check_results.get("frontend", {}).items():
            for issue in result.get("issues", []):
                all_issues.append(f"**前端 - {name}**: {issue}")
        
        if all_issues:
            for issue in all_issues[:20]:  # 最多显示20个问题
                lines.append(f"- {issue}")
        else:
            lines.append("暂无发现严重问题 🎉")
        
        lines.extend([
            "",
            "---",
            "*报告由 GAAS Code Checker 自动生成*",
        ])
        
        content = "\n".join(lines)
        output_path.write_text(content, encoding='utf-8')
        
        self.log(f"Markdown 报告已保存: {output_path}")
        return str(output_path)


def main():
    """主函数"""
    checker = GAASCodeChecker()
    
    # 运行所有检查
    results = checker.run_all_checks()
    
    # 保存 JSON 报告
    json_report = checker.save_report()
    
    # 生成 Markdown 报告
    md_report = checker.generate_markdown_report()
    
    print("\n" + "=" * 60)
    print("检查完成!")
    print(f"JSON 报告: {json_report}")
    print(f"Markdown 报告: {md_report}")
    print("=" * 60)


if __name__ == "__main__":
    main()
