// 统计接口：状态计数、按月金额汇总（金额统计带缓存，允许短时间不一致）
import http from 'k6/http'
import { check, sleep } from 'k6'
import { BASE_URL } from './lib/config.js'
import { authHeaders, setupToken } from './lib/auth.js'

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    'http_req_duration{name:GET /api/serviceBill/countByState}': ['p(95)<500'],
    'http_req_duration{name:GET /api/serviceBill/totalAmountGroupByMonth}': ['p(95)<500'],
  },
}

export function setup() {
  return { token: setupToken() }
}

export default function (data) {
  const headers = authHeaders(data.token)

  const countRes = http.get(`${BASE_URL}/api/serviceBill/countByState`, {
    headers,
    tags: { name: 'GET /api/serviceBill/countByState' },
  })
  check(countRes, {
    '状态计数成功': (r) => r.status === 200,
    '状态计数返回对象': (r) => {
      try {
        return typeof r.json().data === 'object'
      } catch {
        return false
      }
    },
  })

  const amountRes = http.get(`${BASE_URL}/api/serviceBill/totalAmountGroupByMonth`, {
    headers,
    tags: { name: 'GET /api/serviceBill/totalAmountGroupByMonth' },
  })
  check(amountRes, {
    '金额统计成功': (r) => r.status === 200,
    '金额统计返回数组': (r) => {
      try {
        return Array.isArray(r.json().data)
      } catch {
        return false
      }
    },
  })

  sleep(1)
}
