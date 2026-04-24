#!/usr/bin/env python3
"""
端到端测试脚本 - 联邦学习 + C2M 广告引擎
End-to-End Testing Script for Federated Learning + C2M Advertising Engine
"""

import asyncio
import json
import sys
import time
from datetime import datetime
from typing import Dict, List, Optional
import httpx

# Configuration
BASE_URL = "http://localhost:8051"
API_VERSION = "/api/v1"
TIMEOUT = 30.0

# Test Results
results: List[Dict] = []


def log(message: str, level: str = "INFO"):
    """Log message with timestamp"""
    timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    print(f"[{timestamp}] [{level}] {message}")


def record_result(test_name: str, passed: bool, details: Optional[str] = None):
    """Record test result"""
    results.append({
        "test": test_name,
        "passed": passed,
        "details": details,
        "timestamp": datetime.now().isoformat(),
    })
    status = "PASS" if passed else "FAIL"
    log(f"{test_name}: {status}", status)
    if details and not passed:
        log(f"  Details: {details}", "ERROR")


async def test_health_check():
    """Test API health check"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(f"{BASE_URL}/health")
            if response.status_code == 200:
                record_result("Health Check", True)
                return True
            else:
                record_result("Health Check", False, f"Status: {response.status_code}")
                return False
    except Exception as e:
        record_result("Health Check", False, str(e))
        return False


async def test_federated_models():
    """Test federated learning models endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/federated/models"
            )
            if response.status_code == 200:
                data = response.json()
                if "models" in data:
                    record_result(
                        "Federated Models API",
                        True,
                        f"Found {len(data['models'])} models"
                    )
                    return True
                else:
                    record_result("Federated Models API", False, "Missing 'models' field")
                    return False
            else:
                record_result(
                    "Federated Models API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Federated Models API", False, str(e))
        return False


async def test_federated_training_jobs():
    """Test federated training jobs endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/federated/jobs"
            )
            if response.status_code == 200:
                data = response.json()
                if "jobs" in data:
                    record_result(
                        "Federated Training Jobs API",
                        True,
                        f"Found {len(data['jobs'])} jobs"
                    )
                    return True
                else:
                    record_result(
                        "Federated Training Jobs API",
                        False,
                        "Missing 'jobs' field"
                    )
                    return False
            else:
                record_result(
                    "Federated Training Jobs API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Federated Training Jobs API", False, str(e))
        return False


async def test_ad_recommendations():
    """Test ad recommendations endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            payload = {
                "user_id": "test-user-001",
                "context": "ecommerce_workbench",
                "limit": 5
            }
            response = await client.post(
                f"{BASE_URL}{API_VERSION}/ecommerce/ads/recommendations",
                json=payload
            )
            if response.status_code == 200:
                data = response.json()
                if "recommendations" in data:
                    record_result(
                        "Ad Recommendations API",
                        True,
                        f"Got {len(data['recommendations'])} recommendations"
                    )
                    return True
                else:
                    record_result(
                        "Ad Recommendations API",
                        False,
                        "Missing 'recommendations' field"
                    )
                    return False
            else:
                record_result(
                    "Ad Recommendations API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Ad Recommendations API", False, str(e))
        return False


async def test_demand_signals():
    """Test demand signals endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/c2m/demand-signals",
                params={"user_id": "test-user-001"}
            )
            if response.status_code == 200:
                data = response.json()
                if "signals" in data:
                    record_result(
                        "C2M Demand Signals API",
                        True,
                        f"Found {len(data['signals'])} signals"
                    )
                    return True
                else:
                    record_result(
                        "C2M Demand Signals API",
                        False,
                        "Missing 'signals' field"
                    )
                    return False
            else:
                record_result(
                    "C2M Demand Signals API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("C2M Demand Signals API", False, str(e))
        return False


async def test_c2m_matches():
    """Test C2M matches endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/c2m/matches",
                params={"user_id": "test-user-001"}
            )
            if response.status_code == 200:
                data = response.json()
                if "matches" in data:
                    record_result(
                        "C2M Matches API",
                        True,
                        f"Found {len(data['matches'])} matches"
                    )
                    return True
                else:
                    record_result(
                        "C2M Matches API",
                        False,
                        "Missing 'matches' field"
                    )
                    return False
            else:
                record_result(
                    "C2M Matches API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("C2M Matches API", False, str(e))
        return False


async def test_memory_sync():
    """Test memory sync endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            payload = {
                "source": "e2e_test",
                "memories": [
                    {
                        "id": f"test-mem-{int(time.time())}",
                        "content": "Test memory for e2e testing",
                        "timestamp": datetime.now().isoformat(),
                        "metadata": {"test": True}
                    }
                ],
                "privacy_level": "differential_privacy"
            }
            response = await client.post(
                f"{BASE_URL}{API_VERSION}/ecommerce/memory/sync",
                json=payload
            )
            if response.status_code in [200, 201, 202]:
                data = response.json()
                if "sync_id" in data:
                    record_result(
                        "Memory Sync API",
                        True,
                        f"Sync ID: {data['sync_id']}"
                    )
                    return True
                else:
                    record_result(
                        "Memory Sync API",
                        False,
                        "Missing 'sync_id' field"
                    )
                    return False
            else:
                record_result(
                    "Memory Sync API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Memory Sync API", False, str(e))
        return False


async def test_memory_sync_history():
    """Test memory sync history endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/memory/sync/history"
            )
            if response.status_code == 200:
                data = response.json()
                if "history" in data:
                    record_result(
                        "Memory Sync History API",
                        True,
                        f"Found {len(data['history'])} history entries"
                    )
                    return True
                else:
                    record_result(
                        "Memory Sync History API",
                        False,
                        "Missing 'history' field"
                    )
                    return False
            else:
                record_result(
                    "Memory Sync History API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Memory Sync History API", False, str(e))
        return False


async def test_ad_campaigns():
    """Test ad campaigns endpoint"""
    try:
        async with httpx.AsyncClient(timeout=TIMEOUT) as client:
            response = await client.get(
                f"{BASE_URL}{API_VERSION}/ecommerce/ads/campaigns"
            )
            if response.status_code == 200:
                data = response.json()
                if "campaigns" in data:
                    record_result(
                        "Ad Campaigns API",
                        True,
                        f"Found {len(data['campaigns'])} campaigns"
                    )
                    return True
                else:
                    record_result(
                        "Ad Campaigns API",
                        False,
                        "Missing 'campaigns' field"
                    )
                    return False
            else:
                record_result(
                    "Ad Campaigns API",
                    False,
                    f"Status: {response.status_code}"
                )
                return False
    except Exception as e:
        record_result("Ad Campaigns API", False, str(e))
        return False


async def run_all_tests():
    """Run all e2e tests"""
    log("=" * 60)
    log("Starting End-to-End Tests")
    log("=" * 60)

    start_time = time.time()

    # Run tests
    await test_health_check()
    await test_federated_models()
    await test_federated_training_jobs()
    await test_ad_recommendations()
    await test_demand_signals()
    await test_c2m_matches()
    await test_memory_sync()
    await test_memory_sync_history()
    await test_ad_campaigns()

    elapsed = time.time() - start_time

    # Summary
    log("=" * 60)
    log("Test Summary")
    log("=" * 60)

    passed = sum(1 for r in results if r["passed"])
    failed = sum(1 for r in results if not r["passed"])
    total = len(results)

    log(f"Total: {total}")
    log(f"Passed: {passed}")
    log(f"Failed: {failed}")
    log(f"Time: {elapsed:.2f}s")
    log(f"Success Rate: {passed/total*100:.1f}%")

    # Save results
    report = {
        "timestamp": datetime.now().isoformat(),
        "summary": {
            "total": total,
            "passed": passed,
            "failed": failed,
            "success_rate": passed/total*100 if total > 0 else 0,
            "elapsed_seconds": elapsed
        },
        "results": results
    }

    with open("e2e_test_report.json", "w") as f:
        json.dump(report, f, indent=2)

    log("Report saved to: e2e_test_report.json")

    return failed == 0


if __name__ == "__main__":
    success = asyncio.run(run_all_tests())
    sys.exit(0 if success else 1)
