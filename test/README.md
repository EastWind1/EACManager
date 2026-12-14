# 接口压力测试

- 本目录只包含后端压力测试
- 使用 `k6` 框架
- 覆盖登录、服务单查询、统计与公司列表。

## 覆盖接口

| 脚本 | 接口 |
|---|---|
| `login.js` | `POST /api/user/token` |
| `service-bill.js` | `POST /api/serviceBill/query`、`GET /api/serviceBill/assignees`、`GET /api/serviceBill/:id`（需指定单号 id） |
| `statistic.js` | `GET /api/serviceBill/countByState`、`GET /api/serviceBill/totalAmountGroupByMonth` |
| `company.js` | `GET /api/company` |

## 配置

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `BASE_URL` | `http://localhost:8080` | 后端地址，Java/Go 均为 8080 |
| `USERNAME` | `admin` | 登录账号 |
| `PASSWORD` | `admin` | 登录密码 |
| `SERVICE_BILL_ID` | 未设置 | 服务单详情压测目标，不设置时跳过详情请求 |


## 运行

```bash
# 单个脚本，使用脚本内默认负载
k6 run test/k6/service-bill.js

# 指定目标地址与登录账号
BASE_URL=https://eac.example.com USERNAME=admin PASSWORD=*** k6 run test/k6/service-bill.js

# 覆盖并发与时长
k6 run --vus 50 --duration 2m test/k6/service-bill.js

# 同时压测服务单详情（需真实单据 id）
SERVICE_BILL_ID=123 k6 run test/k6/service-bill.js
```
