# Exchange & Tariff Lookup

## English | [中文](#中文)

A practical, ready-to-use web app for **live currency conversion** and **China import tariff calculation**. Frontend (Vue 3 + Element Plus) and backend (Go + Gin) are fully separated and independently deployable.

### Features
- **Live currency conversion** — real-time rates from the European Central Bank via the free Frankfurter API (no API key needed), cached 30 minutes server-side
- **Currency swap calculator** — convert any amount between 30+ currencies with one click
- **Popular rate board** — USD/EUR/GBP/JPY against CNY at a glance
- **China import tariff calculator** — enter an HS code + CIF value + origin country to get a full tax breakdown (duty / consumption tax / VAT / total)
- **HS code directory** — searchable, filterable table of 40+ common import categories with duty/VAT/consumption-tax rates
- **Responsive UI** — works on desktop and mobile

### Tech Stack
- **Backend**: Go 1.22 + Gin, in-memory rate cache, no database required
- **Frontend**: Vue 3 + Vite + Element Plus + Axios
- **Deploy**: Docker Compose (backend + nginx frontend) or run each separately

### Project Structure
```
exchange-tariff-lookup/
├── backend/                  # Go API server
│   ├── cmd/server/main.go    # entry point
│   └── internal/
│       ├── config/           # env-based config
│       ├── data/             # HS-code tariff dataset (40+ categories)
│       ├── handler/          # HTTP handlers (rate, tariff)
│       ├── model/            # request/response DTOs
│       └── service/          # rate cache + tariff calculation engine
├── frontend/                 # Vue 3 SPA
│   ├── src/
│   │   ├── views/            # RateView / TariffView / HscodeView
│   │   ├── api/              # axios API client
│   │   └── router/
│   └── nginx.conf            # production static server + /api proxy
├── docker-compose.yml        # one-command full stack
└── README.md
```

### Quick Start

#### Option 1: Docker Compose (full stack)
```bash
docker-compose up -d --build
# Frontend:  http://localhost
# API:       http://localhost:8080
```

#### Option 2: Run separately (development)
```bash
# Terminal 1 — backend
cd backend
go run ./cmd/server          # listens on :8080

# Terminal 2 — frontend (dev server proxies /api → :8080)
cd frontend
npm install
npm run dev                  # listens on :5173
```

### API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/rates/latest?base=USD&symbols=CNY,EUR` | Latest rates (cached 30 min) |
| GET | `/api/v1/rates/convert?from=USD&to=CNY&amount=100` | Currency conversion |
| GET | `/api/v1/rates/currencies` | Supported currency list |
| GET | `/api/v1/rates/history?base=USD&symbols=CNY&start=YYYY-MM-DD&end=YYYY-MM-DD` | Historical time series |
| GET | `/api/v1/tariff/hscodes?q=咖啡` | Search HS codes |
| GET | `/api/v1/tariff/categories` | HS categories |
| POST | `/api/v1/tariff/calculate` | Calculate import taxes |

**Tariff calculate request:**
```json
{ "hscode": "8517.13.00", "duty_value": 10000, "origin_country": "US" }
```

### Tariff Calculation Formula
Based on the official China Customs composite-tax method:

```
duty            = CIF × dutyRate
consumptionTax  = (CIF + duty) / (1 − ctRate) × ctRate     (0 if ctRate = 0)
VAT             = (CIF + duty + consumptionTax) × vatRate
totalTax        = duty + consumptionTax + VAT
```

### Data Sources
- **Exchange rates**: [Frankfurter API](https://www.frankfurter.dev/) — free, no key, European Central Bank reference rates
- **Tariff rates**: compiled from China Customs publicly published Most-Favored-Nation (MFN) schedules. **For reference only — actual duties are determined by China Customs at declaration.**

### Configuration (environment variables)
| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Backend listen port |
| `FRANKFURTER_BASE` | `https://api.frankfurter.dev/v1` | Upstream rate API base URL |
| `CACHE_TTL_MINUTES` | `30` | Rate cache time-to-live |
| `ALLOWED_ORIGINS` | `*` | CORS allowed origin(s) |

### License
MIT — see [LICENSE](LICENSE).

---

<a id="中文"></a>
# 汇率与关税查询

一个真正能用的 **实时汇率换算** + **中国进口关税计算** 网站。前端（Vue 3 + Element Plus）与后端（Go + Gin）完全分离，可独立部署。

### 功能特性
- **实时汇率换算** — 数据来自欧洲央行（经免费 Frankfurter API，无需 key），后端缓存 30 分钟
- **货币换算器** — 一键换算 30+ 货币之间任意金额
- **常用汇率看板** — 美元/欧元/英镑/日元 对人民币一目了然
- **进口关税计算器** — 输入 HS 编码 + CIF 完税价格 + 原产国，输出完整税费明细（关税/消费税/增值税/综合税）
- **HS 编码目录** — 40+ 常见进口品类的可搜索、可筛选表格，含关税/增值税/消费税率
- **响应式界面** — 桌面与移动端通用

### 技术栈
- **后端**：Go 1.22 + Gin，内存汇率缓存，无需数据库
- **前端**：Vue 3 + Vite + Element Plus + Axios
- **部署**：Docker Compose（后端 + nginx 前端）或分别运行

### 快速开始

#### 方式一：Docker Compose（一键全栈）
```bash
docker-compose up -d --build
# 前端：http://localhost
# API：http://localhost:8080
```

#### 方式二：分别运行（开发模式）
```bash
# 终端 1 — 后端
cd backend
go run ./cmd/server          # 监听 :8080

# 终端 2 — 前端（dev 服务器自动代理 /api → :8080）
cd frontend
npm install
npm run dev                  # 监听 :5173
```

API 端点详见上方英文版的表格。

### 关税计算公式
基于中国海关官方综合税计算方法：

```
关税     = CIF完税价格 × 关税税率
消费税   = (CIF + 关税) ÷ (1 − 消费税税率) × 消费税税率   （税率为0时取0）
增值税   = (CIF + 关税 + 消费税) × 增值税税率
综合税   = 关税 + 消费税 + 增值税
```

### 数据来源
- **汇率**：[Frankfurter API](https://www.frankfurter.dev/) — 免费、无需 key、欧洲央行参考汇率
- **关税税率**：基于中国海关公开的最惠国税率整理。**仅供参考，实际进口税率以海关核定及最新政策为准。**

### 配置（环境变量）
| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 后端监听端口 |
| `FRANKFURTER_BASE` | `https://api.frankfurter.dev/v1` | 上游汇率 API 地址 |
| `CACHE_TTL_MINUTES` | `30` | 汇率缓存时长（分钟） |
| `ALLOWED_ORIGINS` | `*` | CORS 允许的来源 |

### 开源许可
MIT — 详见 [LICENSE](LICENSE)。
