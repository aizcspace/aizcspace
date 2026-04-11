# GAAS Platform Console - MCP Browser Automated Test Report

## Test Overview

| Property | Value |
|----------|-------|
| **Test URL** | https://www.aizcspace.com |
| **Test Date** | 2026-04-07 |
| **Test User** | huhuimike1985@gmail.com |
| **Authentication** | SUCCESS ✅ |

---

## Executive Summary

| Status | Count |
|--------|-------|
| ✅ PASS | 0 |
| ⚠️ WARNING | 4 |
| ❌ FAIL | 5 |
| **Total** | **9** |

**Note:** All pages loaded successfully but many API endpoints returned 404 errors. The pages are functional but data loading is impaired due to backend API issues.

---

## Detailed Page Results

### 1. Auth Login Page (/auth/login)
- **Status:** ⚠️ WARNING
- **Load Time:** 5,942 ms
- **Content Length:** 219 chars
- **UI Elements:** 2 inputs, 5 buttons
- **Console Errors:** 1
- **API Errors:** 1
- **Screenshot:** `/tmp/gaas-test-auth-login-page.png`

**Issues Found:**
- 404 error for vite.svg (static asset missing)

**Notes:** Login form loads correctly with email/password inputs and Google/GitHub/MetaMask OAuth options.

---

### 2. Dashboard (/console/dashboard)
- **Status:** ❌ FAIL
- **Load Time:** 3,767 ms
- **Content Length:** 1,260 chars
- **UI Elements:** 2 inputs, 60 buttons, 24 headings
- **Console Errors:** 9
- **API Errors:** 7
- **Screenshot:** `/tmp/gaas-test-dashboard.png`

**API Errors (404):**
- `https://gateway.aizcspace.com/v2/user/header`
- `https://www.aizcspace.com/api/v2/projects?page=1&limit=5`
- `https://gateway.aizcspace.com/v2/workflows?params=[object Object]`
- `https://gateway.aizcspace.com/v2/knowledge/documents?params=[object Object]`

**Console Errors:**
- API request failed errors
- Workflow fetch failures

**Notes:** Dashboard loads with project cards showing various AI/Financial/Video/E-commerce/Marketing projects. UI is functional but data is not loading due to API failures.

---

### 3. Workflows (/console/workflows)
- **Status:** ⚠️ WARNING
- **Load Time:** 3,662 ms
- **Content Length:** 527 chars
- **UI Elements:** 2 inputs, 51 buttons, 4 headings
- **Console Errors:** 5
- **API Errors:** 3
- **Screenshot:** `/tmp/gaas-test-workflows.png`

**API Errors (404):**
- `https://gateway.aizcspace.com/v2/workflows/runs?params=[object Object]`
- `https://gateway.aizcspace.com/v2/workflows/releases?page=1&limit=100&status=published`
- `https://gateway.aizcspace.com/v2/admin/workflows/releases?page=1&limit=100&status=published`

**Console Errors:**
- [workflows.ts] listWorkflowReleases: JSHandle@object
- [WorkflowsHomePage] Failed to fetch workflows: JSHandle@object

**Notes:** Workflow management page loads with tabs for "Workflow Guide", "Workflow Market", "Platform System", "My", "Favorites", "All". Shows empty state "暂无工作流" (No workflows yet).

---

### 4. Knowledge Base (/console/knowledge)
- **Status:** ❌ FAIL
- **Load Time:** 4,224 ms
- **Content Length:** 311 chars
- **UI Elements:** 2 inputs, 48 buttons, 4 headings
- **Console Errors:** 7
- **API Errors:** 2
- **Screenshot:** `/tmp/gaas-test-knowledge-base.png`

**API Errors (404):**
- `https://www.aizcspace.com/api/v2/knowledges`
- `https://www.aizcspace.com/api/v2/knowledge/namespaces`

**Console Errors:**
- [KnowledgePage] API failed, using mock data: JSHandle@error
- [knowledge.ts] listNamespaces: JSHandle@object
- [KnowledgeList] Failed to fetch namespaces: JSHandle@object

**Notes:** Knowledge base page loads with stats showing: 4 knowledge bases, 524 documents, 761.9 MB storage. Shows empty state "暂无知识库" with "创建知识库" button.

---

### 5. AI Model Market (/console/ai-model-market)
- **Status:** ❌ FAIL
- **Load Time:** 3,760 ms
- **Content Length:** 417 chars
- **UI Elements:** 2 inputs, 58 buttons, 2 headings
- **Console Errors:** 9
- **API Errors:** 2
- **Screenshot:** `/tmp/gaas-test-ai-model-market.png`

**API Errors (404):**
- `https://gateway.aizcspace.com/v2/oracle/prices`
- `https://gateway.aizcspace.com/v2/ai-models/stats/summary`

**Console Errors:**
- Access to fetch at 'https://gateway.aizcspace.com/api/v1/models?page_size=1000' from origin blocked (CORS/ERR_FAILED)
- [AI Models] Error fetching models from backend: JSHandle@error
- [Oracle API] Error fetching prices: JSHandle@error

**Notes:** AI Model Market page loads with tabs: Model List, Price Comparison, Candlestick Chart, Oracle. Shows model categories (Large Language Models, Text Embedding, Image Generation, etc.) but "找到 0 个模型" (Found 0 models).

---

### 6. Projects (/console/projects)
- **Status:** ❌ FAIL
- **Load Time:** 3,715 ms
- **Content Length:** 452 chars
- **UI Elements:** 2 inputs, 53 buttons, 4 headings
- **Console Errors:** 7
- **API Errors:** 3
- **Screenshot:** `/tmp/gaas-test-projects.png`

**API Errors (404):**
- `https://www.aizcspace.com/api/v2/projects?page=1&limit=200` (x3)

**Console Errors:**
- load projects failed JSHandle@error

**Notes:** Projects page loads showing "AI自动化开发流程" workflow. Stats show 0 for total projects, running, in review, and tokens issued. Empty state "还没有项目" with project creation workflow.

---

### 7. Billing (/console/billing)
- **Status:** ❌ FAIL
- **Load Time:** 3,669 ms
- **Content Length:** 423 chars
- **UI Elements:** 1 input, 51 buttons, 5 headings
- **Console Errors:** 12
- **API Errors:** 6
- **Screenshot:** `/tmp/gaas-test-billing.png`

**API Errors (404):**
- `https://www.aizcspace.com/api/v2/user/billing` (x2)
- `https://www.aizcspace.com/api/v2/user/usage` (x2)
- `https://www.aizcspace.com/api/v2/user/invoices` (x2)

**Console Errors:**
- Multiple API request failures

**Notes:** Billing page loads with tabs: Consumption Overview, Bill Details, AI Token, Cloud Resources, Invoice Management. Shows consumption stats: Monthly $0, AI Token $0, Cloud Resources $0, AIT Balance 12,580 AIT (~$6,290). Chart placeholders visible but no data.

---

### 8. Wallet (/console/wallet)
- **Status:** ⚠️ WARNING
- **Load Time:** 3,590 ms
- **Content Length:** 224 chars
- **UI Elements:** 1 input, 46 buttons, 2 headings
- **Console Errors:** 4
- **API Errors:** 2
- **Screenshot:** `/tmp/gaas-test-wallet.png`

**API Errors (404):**
- `https://www.aizcspace.com/api/v2/user/wallets` (x2)

**Console Errors:**
- Wallet API fetch errors

**Notes:** Wallet page loads showing "钱包" (Wallet) heading. Total asset value shows $0.00 (+2.5%). Shows 0 wallets across 3 chains. Tabs: Wallet, Transaction History. Empty wallet cards visible.

---

### 9. Personal Settings (/console/personal-settings)
- **Status:** ⚠️ WARNING
- **Load Time:** 3,692 ms
- **Content Length:** 223 chars
- **UI Elements:** 4 inputs, 49 buttons, 3 headings
- **Console Errors:** 1
- **API Errors:** 1
- **Screenshot:** `/tmp/gaas-test-personal-settings.png`

**API Errors (404):**
- `https://gateway.aizcspace.com/v2/user/profile`

**Console Errors:**
- Profile fetch error

**Notes:** Personal settings page loads with tabs: Personal Profile, Notifications, Security, Preferences. Form fields for Display Name, Username, Email, Personal Bio visible but empty.

---

## API Errors Summary

### Critical API Failures (404)

| Endpoint | Affected Pages |
|----------|---------------|
| `/v2/user/header` | Dashboard |
| `/v2/user/profile` | Personal Settings |
| `/v2/user/billing` | Billing (x2) |
| `/v2/user/usage` | Billing (x2) |
| `/v2/user/invoices` | Billing (x2) |
| `/v2/user/wallets` | Wallet (x2) |
| `/v2/projects` | Dashboard, Projects (multiple) |
| `/v2/workflows` | Dashboard, Workflows |
| `/v2/workflows/runs` | Workflows |
| `/v2/workflows/releases` | Workflows (x2) |
| `/v2/knowledges` | Knowledge Base |
| `/v2/knowledge/namespaces` | Knowledge Base (x2) |
| `/v2/knowledge/documents` | Dashboard (x2) |
| `/v2/oracle/prices` | AI Model Market |
| `/v2/ai-models/stats/summary` | AI Model Market |
| `/api/v1/models` | AI Model Market (CORS/Network error) |

### Static Asset Issues
- `/vite.svg` - 404 on login page

---

## Console Errors Summary

### Common Error Patterns
1. **API request failed** - Backend API endpoints not responding
2. **CORS/Network errors** - Cross-origin requests blocked or network issues
3. **Object serialization errors** - `[object Object]` in URL params indicating improper object serialization
4. **Fetch failures** - JavaScript fetch API errors for data loading

### Specific Error Messages
- `[workflows.ts] listWorkflowReleases: JSHandle@object`
- `[WorkflowsHomePage] Failed to fetch workflows: JSHandle@object`
- `[KnowledgePage] API failed, using mock data: JSHandle@error`
- `[knowledge.ts] listNamespaces: JSHandle@object`
- `[KnowledgeList] Failed to fetch namespaces: JSHandle@object`
- `[AI Models] Error fetching models from backend: JSHandle@error`
- `[Oracle API] Error fetching prices: JSHandle@error`
- `load projects failed JSHandle@error`

---

## Recommendations

### Critical Issues
1. **Backend API Availability** - Multiple API endpoints returning 404 errors. Verify backend services are running and routes are properly configured.

2. **API Gateway Configuration** - The `gateway.aizcspace.com` subdomain appears to have routing issues. Check Nginx/Traefik configuration.

3. **CORS Configuration** - AI Model Market experiencing CORS errors. Ensure proper CORS headers are set for cross-origin requests.

### Medium Priority
4. **Object Serialization** - URLs contain `[object Object]` instead of properly serialized query params. Fix JavaScript object serialization in API calls.

5. **Static Assets** - Missing vite.svg file. Ensure all static assets are properly built and deployed.

### UI/UX Observations
6. All pages have responsive layouts and consistent dark theme UI
7. Empty states are properly handled with user-friendly messages
8. Navigation sidebar works correctly across all pages
9. User authentication is working properly

---

## Screenshots Location

All screenshots saved to `/tmp/`:
- `/tmp/gaas-test-auth-login-page.png`
- `/tmp/gaas-test-dashboard.png`
- `/tmp/gaas-test-workflows.png`
- `/tmp/gaas-test-knowledge-base.png`
- `/tmp/gaas-test-ai-model-market.png`
- `/tmp/gaas-test-projects.png`
- `/tmp/gaas-test-billing.png`
- `/tmp/gaas-test-wallet.png`
- `/tmp/gaas-test-personal-settings.png`

---

## Conclusion

The GAAS Platform console frontend is **functionally loading** but **data-dependent features are impaired** due to widespread backend API failures. The React application renders correctly, navigation works, and the UI is consistent. However, most pages show empty states because the APIs they depend on are returning 404 errors.

**Next Steps:**
1. Verify backend API service health
2. Check API gateway routing configuration
3. Review deployment status of microservices
4. Fix CORS configuration for cross-origin requests
5. Resolve object serialization issues in API calls

---

*Report generated by MCP Browser Automated Testing*
*Test Script: gaas-test-complete.cjs*
