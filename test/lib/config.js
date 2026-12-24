// 压测公共配置，全部可用环境变量覆盖。
export const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/+$/, '')
export const USERNAME = __ENV.USERNAME || 'admin'
export const PASSWORD = __ENV.PASSWORD || 'admin'
// 服务单详情压测目标，未设置时跳过详情请求。
export const SERVICE_BILL_ID = Number(__ENV.SERVICE_BILL_ID || 0)
// 报销单详情压测目标，未设置时跳过详情请求。
export const REIMBURSE_ID = Number(__ENV.REIMBURSE_ID || 0)
