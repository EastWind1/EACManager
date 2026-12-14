// 公司列表：GET /api/company，分页参数走 query string
import http from 'k6/http'
import { check, sleep } from 'k6'
import { BASE_URL } from './lib/config.js'
import { authHeaders, setupToken } from './lib/auth.js'

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    'http_req_duration{name:GET /api/company}': ['p(95)<500'],
  },
}

export function setup() {
  return { token: setupToken() }
}

export default function (data) {
  const pageSize = 25
  const res = http.get(`${BASE_URL}/api/company?pageIndex=0&pageSize=${pageSize}`, {
    headers: authHeaders(data.token),
    tags: { name: 'GET /api/company' },
  })

  check(res, {
    '公司列表查询成功': (r) => r.status === 200,
    '返回分页结构': (r) => {
      try {
        const body = r.json()
        return Array.isArray(body.data.items) && body.data.items.length <= pageSize
      } catch {
        return false
      }
    },
  })

  sleep(1)
}
