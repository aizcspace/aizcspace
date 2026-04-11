# I18n 国际化系统

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **i18next**: `../../references/i18next/`
  - 核心文件: `src/i18next.js` - 国际化核心
  - 核心文件: `src/Translator.js` - 翻译器
  - 核心文件: `src/LanguageDetector.js` - 语言检测
  - 用途: 前端国际化框架、动态语言切换

- **go-i18n**: `../../references/go-i18n/`
  - 核心文件: `v2/i18n/bundle.go` - 翻译包管理
  - 核心文件: `v2/i18n/localizer.go` - 本地化器
  - 核心文件: `v2/i18n/message.go` - 消息格式化
  - 用途: Go 后端国际化、消息翻译

- **FormatJS**: `../../references/formatjs/`
  - 核心文件: `packages/intl/src/index.ts` - 国际化 API
  - 核心文件: `packages/intl-messageformat/` - 消息格式化
  - 核心文件: `packages/intl-pluralrules/` - 复数规则
  - 用途: 日期、数字、货币格式化

### 架构对比

**i18next 架构**:
```
i18next:
├── Core (核心)
│   ├── Translation Loading (翻译加载)
│   ├── Language Detection (语言检测)
│   ├── Interpolation (插值)
│   └── Pluralization (复数)
├── Plugins (插件)
│   ├── Backend (后端加载器)
│   ├── Cache (缓存)
│   ├── Language Detector (语言检测器)
│   └── Post Processor (后处理器)
├── React Integration (React 集成)
│   ├── useTranslation Hook
│   ├── Trans Component
│   └── withTranslation HOC
└── Features (特性)
    ├── Namespaces (命名空间)
    ├── Context (上下文)
    ├── Nesting (嵌套)
    └── Formatting (格式化)
```

**go-i18n 架构**:
```
go-i18n:
├── Bundle (翻译包)
│   ├── Message Loading (消息加载)
│   ├── Language Fallback (语言降级)
│   └── Format Support (格式支持)
├── Localizer (本地化器)
│   ├── Message Lookup (消息查找)
│   ├── Pluralization (复数处理)
│   ├── Template Data (模板数据)
│   └── Number/Date Format (数字日期格式化)
└── Message Files (消息文件)
    ├── JSON Format
    ├── YAML Format
    └── TOML Format
```

**GAAS I18n 适配**:
```
GAAS I18n:
├── Backend (Go) - 参考 go-i18n
│   ├── 翻译包管理
│   ├── 语言检测（Header/Cookie/Query）
│   ├── 消息格式化
│   ├── API 响应国际化
│   └── 错误消息翻译
├── Frontend (React) - 参考 i18next
│   ├── react-i18next 集成
│   ├── 动态语言切换
│   ├── 翻译文件懒加载
│   ├── 语言检测器
│   └── 本地存储缓存
├── Formatting - 参考 FormatJS
│   ├── 日期时间格式化
│   ├── 数字货币格式化
│   ├── 复数规则
│   └── 相对时间
└── Management - 扩展
    ├── 12 种语言支持
    ├── 翻译文件版本管理
    ├── 翻译质量检查
    ├── 自动翻译建议
    └── RTL 语言支持
```

### 代码示例

参考 `go-i18n/v2/i18n/bundle.go:50-150`:
```go
// 我们的国际化服务实现（参考 go-i18n）
import (
    "github.com/nicksnyder/go-i18n/v2/i18n"
    "golang.org/x/text/language"
)

type I18nService struct {
    bundle    *i18n.Bundle
    localizer map[string]*i18n.Localizer
    mu        sync.RWMutex
}

// 初始化（参考 go-i18n Bundle）
func NewI18nService(localesDir string) (*I18nService, error) {
    // 创建 Bundle
    bundle := i18n.NewBundle(language.English)
    bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

    // 加载所有翻译文件
    supportedLangs := []string{
        "zh-CN", "zh-TW", "en-US", "ja-JP", "ko-KR",
        "es-ES", "fr-FR", "de-DE", "ru-RU", "pt-BR",
        "ar-SA", "hi-IN",
    }

    for _, lang := range supportedLangs {
        filename := filepath.Join(localesDir, lang+".json")
        if _, err := os.Stat(filename); err == nil {
            bundle.LoadMessageFile(filename)
        }
    }

    service := &I18nService{
        bundle:    bundle,
        localizer: make(map[string]*i18n.Localizer),
    }

    // 预创建 Localizer
    for _, lang := range supportedLangs {
        service.localizer[lang] = i18n.NewLocalizer(bundle, lang)
    }

    return service, nil
}

// 翻译（参考 go-i18n Localizer）
func (s *I18nService) Translate(locale, key string, templateData map[string]interface{}) string {
    s.mu.RLock()
    localizer, ok := s.localizer[locale]
    s.mu.RUnlock()

    if !ok {
        // 降级到英语
        localizer = s.localizer["en-US"]
    }

    // 使用 go-i18n 的消息格式化
    msg, err := localizer.Localize(&i18n.LocalizeConfig{
        MessageID:    key,
        TemplateData: templateData,
    })

    if err != nil {
        // 返回 key 作为降级
        return key
    }

    return msg
}

// 翻译复数形式（参考 go-i18n Pluralization）
func (s *I18nService) TranslatePlural(locale, key string, count int, templateData map[string]interface{}) string {
    s.mu.RLock()
    localizer, ok := s.localizer[locale]
    s.mu.RUnlock()

    if !ok {
        localizer = s.localizer["en-US"]
    }

    if templateData == nil {
        templateData = make(map[string]interface{})
    }
    templateData["Count"] = count

    msg, err := localizer.Localize(&i18n.LocalizeConfig{
        MessageID:    key,
        TemplateData: templateData,
        PluralCount:  count,
    })

    if err != nil {
        return key
    }

    return msg
}

// 语言检测器（参考 i18next Language Detector）
type LanguageDetector struct {
    supportedLangs map[string]bool
}

func NewLanguageDetector() *LanguageDetector {
    supported := map[string]bool{
        "zh-CN": true, "zh-TW": true, "en-US": true,
        "ja-JP": true, "ko-KR": true, "es-ES": true,
        "fr-FR": true, "de-DE": true, "ru-RU": true,
        "pt-BR": true, "ar-SA": true, "hi-IN": true,
    }
    return &LanguageDetector{supportedLangs: supported}
}

// 从请求检测语言（参考 i18next-browser-languagedetector）
func (d *LanguageDetector) DetectFromRequest(r *http.Request) string {
    // 1. 从 URL 参数检测
    if lang := r.URL.Query().Get("lang"); lang != "" {
        if d.supportedLangs[lang] {
            return lang
        }
    }

    // 2. 从 Cookie 检测
    if cookie, err := r.Cookie("i18next"); err == nil {
        if d.supportedLangs[cookie.Value] {
            return cookie.Value
        }
    }

    // 3. 从 Accept-Language 头检测
    acceptLang := r.Header.Get("Accept-Language")
    if acceptLang != "" {
        tags, _, _ := language.ParseAcceptLanguage(acceptLang)
        for _, tag := range tags {
            lang := tag.String()
            // 尝试完整匹配
            if d.supportedLangs[lang] {
                return lang
            }
            // 尝试基础语言匹配
            base, _ := tag.Base()
            baseLang := base.String()
            for supported := range d.supportedLangs {
                if strings.HasPrefix(supported, baseLang) {
                    return supported
                }
            }
        }
    }

    // 4. 默认语言
    return "en-US"
}

// Gin 中间件（参考 i18next middleware）
func I18nMiddleware(i18nService *I18nService) gin.HandlerFunc {
    detector := NewLanguageDetector()

    return func(c *gin.Context) {
        // 检测语言
        locale := detector.DetectFromRequest(c.Request)

        // 设置到上下文
        c.Set("locale", locale)

        // 添加翻译函数
        c.Set("t", func(key string, data ...map[string]interface{}) string {
            var templateData map[string]interface{}
            if len(data) > 0 {
                templateData = data[0]
            }
            return i18nService.Translate(locale, key, templateData)
        })

        // 添加复数翻译函数
        c.Set("tn", func(key string, count int, data ...map[string]interface{}) string {
            var templateData map[string]interface{}
            if len(data) > 0 {
                templateData = data[0]
            }
            return i18nService.TranslatePlural(locale, key, count, templateData)
        })

        c.Next()
    }
}
```

参考 `i18next/src/i18next.js:200-300`:
```typescript
// 前端国际化配置（参考 i18next）
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import Backend from 'i18next-http-backend';

// 初始化 i18next（参考 i18next 配置）
i18n
  .use(Backend) // 懒加载翻译文件
  .use(LanguageDetector) // 自动检测语言
  .use(initReactI18next) // React 集成
  .init({
    // 降级语言
    fallbackLng: 'en-US',

    // 支持的语言
    supportedLngs: [
      'zh-CN', 'zh-TW', 'en-US', 'ja-JP', 'ko-KR',
      'es-ES', 'fr-FR', 'de-DE', 'ru-RU', 'pt-BR',
      'ar-SA', 'hi-IN',
    ],

    // 后端加载配置
    backend: {
      loadPath: '/locales/{{lng}}.json',
      requestOptions: {
        cache: 'no-cache',
      },
    },

    // 语言检测配置（参考 i18next-browser-languagedetector）
    detection: {
      order: ['querystring', 'cookie', 'localStorage', 'navigator', 'htmlTag'],
      caches: ['localStorage', 'cookie'],
      lookupQuerystring: 'lang',
      lookupCookie: 'i18next',
      lookupLocalStorage: 'i18nextLng',
    },

    // 插值配置
    interpolation: {
      escapeValue: false, // React 已经转义
      formatSeparator: ',',
    },

    // 复数规则
    pluralSeparator: '_',

    // 命名空间
    ns: ['common', 'auth', 'miner', 'token', 'workflow'],
    defaultNS: 'common',

    // 调试模式
    debug: process.env.NODE_ENV === 'development',

    // React 配置
    react: {
      useSuspense: true,
      bindI18n: 'languageChanged loaded',
      bindI18nStore: 'added removed',
    },
  });

export default i18n;
```

参考 `formatjs/packages/intl/src/index.ts:100-200`:
```typescript
// 日期时间格式化（参考 FormatJS）
import { IntlProvider, FormattedDate, FormattedTime, FormattedNumber, FormattedRelativeTime } from 'react-intl';

// 格式化配置
const messages = {
  'zh-CN': require('./locales/zh-CN.json'),
  'en-US': require('./locales/en-US.json'),
};

export function AppWithIntl({ children }: { children: React.ReactNode }) {
  const [locale, setLocale] = useState('en-US');

  return (
    <IntlProvider locale={locale} messages={messages[locale]}>
      {children}
    </IntlProvider>
  );
}

// 使用示例
export function DateTimeExample() {
  return (
    <div>
      {/* 日期格式化 */}
      <FormattedDate value={new Date()} year="numeric" month="long" day="2-digit" />

      {/* 时间格式化 */}
      <FormattedTime value={new Date()} />

      {/* 数字格式化 */}
      <FormattedNumber value={1234.56} style="currency" currency="USD" />

      {/* 相对时间 */}
      <FormattedRelativeTime value={-1} unit="day" />
    </div>
  );
}
```

### 核心创新

**相比 i18next 和 go-i18n 的扩展**:
1. **12 种语言支持**: 覆盖全球主要市场，包括 RTL 语言（阿拉伯语）
2. **前后端统一**: 前端 i18next + 后端 go-i18n，保持一致的翻译 key
3. **智能降级**: 多层降级策略（完整语言 → 基础语言 → 英语 → key）
4. **性能优化**: 翻译文件懒加载、本地缓存、CDN 分发
5. **格式化增强**: 集成 FormatJS，支持日期、数字、货币、相对时间格式化
6. **翻译管理**: 版本控制、质量检查、自动翻译建议
7. **区块链国际化**: 代币名称、交易类型等区块链术语的多语言支持

## 模块职责

I18n 模块负责 GAAS 平台的多语言支持：
1. 多语言翻译管理
2. 语言自动检测
3. 动态语言切换
4. 翻译文件管理
5. 支持的语言：中文、英文、日文、韩文、西班牙文、法文、德文、俄文

## 支持的语言

```
┌─────────────────────────────────────────────────────────────┐
│                    支持的语言列表                            │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  • zh-CN - 简体中文（默认）                                 │
│  • zh-TW - 繁体中文                                         │
│  • en-US - 英语（美国）                                     │
│  • ja-JP - 日语                                             │
│  • ko-KR - 韩语                                             │
│  • es-ES - 西班牙语                                         │
│  • fr-FR - 法语                                             │
│  • de-DE - 德语                                             │
│  • ru-RU - 俄语                                             │
│  • pt-BR - 葡萄牙语（巴西）                                 │
│  • ar-SA - 阿拉伯语                                         │
│  • hi-IN - 印地语                                           │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 后端实现

### 目录结构

```
i18n/
├── i18n.go              # 国际化服务
├── detector.go          # 语言检测
├── translator.go        # 翻译器
├── loader.go            # 翻译文件加载
└── locales/             # 翻译文件
    ├── zh-CN.json      # 简体中文
    ├── en-US.json      # 英语
    ├── ja-JP.json      # 日语
    ├── ko-KR.json      # 韩语
    ├── es-ES.json      # 西班牙语
    ├── fr-FR.json      # 法语
    ├── de-DE.json      # 德语
    └── ru-RU.json      # 俄语
```

### 核心实现

```go
// 国际化服务
type I18nService struct {
    translations map[string]map[string]string
    fallback     string
    mu           sync.RWMutex
}

// 初始化
func NewI18nService(localesDir string) (*I18nService, error) {
    service := &I18nService{
        translations: make(map[string]map[string]string),
        fallback:     "en-US",
    }

    // 加载所有翻译文件
    files, err := os.ReadDir(localesDir)
    if err != nil {
        return nil, err
    }

    for _, file := range files {
        if !strings.HasSuffix(file.Name(), ".json") {
            continue
        }

        locale := strings.TrimSuffix(file.Name(), ".json")
        data, err := os.ReadFile(filepath.Join(localesDir, file.Name()))
        if err != nil {
            continue
        }

        var translations map[string]string
        if err := json.Unmarshal(data, &translations); err != nil {
            continue
        }

        service.translations[locale] = translations
    }

    return service, nil
}

// 翻译
func (s *I18nService) Translate(locale, key string, args ...interface{}) string {
    s.mu.RLock()
    defer s.mu.RUnlock()

    // 尝试获取指定语言的翻译
    if translations, ok := s.translations[locale]; ok {
        if text, ok := translations[key]; ok {
            return s.format(text, args...)
        }
    }

    // 降级到默认语言
    if translations, ok := s.translations[s.fallback]; ok {
        if text, ok := translations[key]; ok {
            return s.format(text, args...)
        }
    }

    // 返回 key 本身
    return key
}

// 格式化
func (s *I18nService) format(text string, args ...interface{}) string {
    if len(args) == 0 {
        return text
    }
    return fmt.Sprintf(text, args...)
}

// 语言检测
type LanguageDetector struct{}

// 从请求头检测语言
func (d *LanguageDetector) DetectFromRequest(r *http.Request) string {
    // 1. 从 URL 参数检测
    if lang := r.URL.Query().Get("lang"); lang != "" {
        return lang
    }

    // 2. 从 Cookie 检测
    if cookie, err := r.Cookie("lang"); err == nil {
        return cookie.Value
    }

    // 3. 从 Accept-Language 头检测
    acceptLang := r.Header.Get("Accept-Language")
    if acceptLang != "" {
        langs := parseAcceptLanguage(acceptLang)
        if len(langs) > 0 {
            return langs[0]
        }
    }

    // 4. 默认语言
    return "en-US"
}

// 解析 Accept-Language 头
func parseAcceptLanguage(header string) []string {
    var langs []string
    parts := strings.Split(header, ",")

    for _, part := range parts {
        lang := strings.TrimSpace(strings.Split(part, ";")[0])
        if lang != "" {
            langs = append(langs, lang)
        }
    }

    return langs
}

// Gin 中间件
func I18nMiddleware(i18nService *I18nService) gin.HandlerFunc {
    detector := &LanguageDetector{}

    return func(c *gin.Context) {
        // 检测语言
        locale := detector.DetectFromRequest(c.Request)

        // 设置到上下文
        c.Set("locale", locale)

        // 添加翻译函数
        c.Set("t", func(key string, args ...interface{}) string {
            return i18nService.Translate(locale, key, args...)
        })

        c.Next()
    }
}

// 辅助函数
func T(c *gin.Context, key string, args ...interface{}) string {
    if t, exists := c.Get("t"); exists {
        if fn, ok := t.(func(string, ...interface{}) string); ok {
            return fn(key, args...)
        }
    }
    return key
}
```

### 翻译文件示例

```json
// locales/en-US.json
{
  "common.welcome": "Welcome to GAAS Platform",
  "common.login": "Login",
  "common.logout": "Logout",
  "common.register": "Register",
  "common.submit": "Submit",
  "common.cancel": "Cancel",
  "common.confirm": "Confirm",
  "common.delete": "Delete",
  "common.edit": "Edit",
  "common.save": "Save",
  "common.search": "Search",
  "common.loading": "Loading...",
  "common.error": "Error",
  "common.success": "Success",

  "auth.email": "Email",
  "auth.password": "Password",
  "auth.login_success": "Login successful",
  "auth.login_failed": "Login failed",
  "auth.invalid_credentials": "Invalid email or password",

  "miner.title": "Miner Center",
  "miner.deploy_model": "Deploy Model",
  "miner.earnings": "Earnings",
  "miner.reputation": "Reputation",
  "miner.withdraw": "Withdraw",

  "token.aizc": "AIZC Token",
  "token.ait": "AIT Token",
  "token.balance": "Balance",
  "token.transfer": "Transfer",
  "token.stake": "Stake",

  "error.not_found": "Resource not found",
  "error.unauthorized": "Unauthorized",
  "error.forbidden": "Forbidden",
  "error.internal_server": "Internal server error"
}
```

```json
// locales/zh-CN.json
{
  "common.welcome": "欢迎来到 GAAS 平台",
  "common.login": "登录",
  "common.logout": "退出",
  "common.register": "注册",
  "common.submit": "提交",
  "common.cancel": "取消",
  "common.confirm": "确认",
  "common.delete": "删除",
  "common.edit": "编辑",
  "common.save": "保存",
  "common.search": "搜索",
  "common.loading": "加载中...",
  "common.error": "错误",
  "common.success": "成功",

  "auth.email": "邮箱",
  "auth.password": "密码",
  "auth.login_success": "登录成功",
  "auth.login_failed": "登录失败",
  "auth.invalid_credentials": "邮箱或密码错误",

  "miner.title": "矿工中心",
  "miner.deploy_model": "部署模型",
  "miner.earnings": "收益",
  "miner.reputation": "声誉",
  "miner.withdraw": "提现",

  "token.aizc": "AIZC 代币",
  "token.ait": "AIT 代币",
  "token.balance": "余额",
  "token.transfer": "转账",
  "token.stake": "质押",

  "error.not_found": "资源未找到",
  "error.unauthorized": "未授权",
  "error.forbidden": "禁止访问",
  "error.internal_server": "服务器内部错误"
}
```

## 前端实现

### 使用 react-i18next

```typescript
// i18n/config.ts
import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import LanguageDetector from 'i18next-browser-languagedetector';
import Backend from 'i18next-http-backend';

i18n
  .use(Backend)
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    fallbackLng: 'en-US',
    supportedLngs: [
      'zh-CN',
      'zh-TW',
      'en-US',
      'ja-JP',
      'ko-KR',
      'es-ES',
      'fr-FR',
      'de-DE',
      'ru-RU',
    ],

    backend: {
      loadPath: '/locales/{{lng}}.json',
    },

    detection: {
      order: ['querystring', 'cookie', 'localStorage', 'navigator'],
      caches: ['localStorage', 'cookie'],
    },

    interpolation: {
      escapeValue: false,
    },
  });

export default i18n;
```

### 语言切换组件

```typescript
// components/LanguageSwitcher.tsx
import { useTranslation } from 'react-i18next';

const languages = [
  { code: 'zh-CN', name: '简体中文', flag: '🇨🇳' },
  { code: 'zh-TW', name: '繁體中文', flag: '🇹🇼' },
  { code: 'en-US', name: 'English', flag: '🇺🇸' },
  { code: 'ja-JP', name: '日本語', flag: '🇯🇵' },
  { code: 'ko-KR', name: '한국어', flag: '🇰🇷' },
  { code: 'es-ES', name: 'Español', flag: '🇪🇸' },
  { code: 'fr-FR', name: 'Français', flag: '🇫🇷' },
  { code: 'de-DE', name: 'Deutsch', flag: '🇩🇪' },
  { code: 'ru-RU', name: 'Русский', flag: '🇷🇺' },
];

export function LanguageSwitcher() {
  const { i18n } = useTranslation();

  const changeLanguage = (lng: string) => {
    i18n.changeLanguage(lng);
  };

  return (
    <Select value={i18n.language} onValueChange={changeLanguage}>
      <SelectTrigger className="w-[180px]">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {languages.map((lang) => (
          <SelectItem key={lang.code} value={lang.code}>
            <span className="mr-2">{lang.flag}</span>
            {lang.name}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
```

### 使用示例

```typescript
// 在组件中使用
import { useTranslation } from 'react-i18next';

export function LoginPage() {
  const { t } = useTranslation();

  return (
    <div>
      <h1>{t('common.welcome')}</h1>
      <Button>{t('common.login')}</Button>
    </div>
  );
}

// 带参数的翻译
t('user.greeting', { name: 'John' })
// en: "Hello, John!"
// zh: "你好，John！"

// 复数形式
t('item.count', { count: 5 })
// en: "5 items"
// zh: "5 个项目"
```

## API 响应国际化

```go
// 错误响应
type ErrorResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

// 返回国际化错误
func RespondError(c *gin.Context, code string, details ...interface{}) {
    locale := c.GetString("locale")
    message := i18nService.Translate(locale, "error."+code, details...)

    c.JSON(http.StatusBadRequest, ErrorResponse{
        Code:    code,
        Message: message,
    })
}

// 使用示例
RespondError(c, "invalid_credentials")
// en: "Invalid email or password"
// zh: "邮箱或密码错误"
```

## 开发要点

1. **翻译文件管理**
   - 使用 JSON 格式
   - 按模块组织 key
   - 保持一致的命名
   - 定期同步更新

2. **性能优化**
   - 翻译文件缓存
   - 按需加载
   - CDN 分发
   - 压缩传输

3. **翻译质量**
   - 专业翻译服务
   - 本地化审核
   - 上下文准确
   - 文化适配

4. **测试**
   - 所有语言覆盖
   - UI 布局测试
   - 文本长度测试
   - RTL 语言支持
