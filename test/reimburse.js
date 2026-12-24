// 报销单查询相关接口：列表查询、详情（可选）与统计
import http from 'k6/http'
import { check, sleep } from 'k6'
import { BASE_URL, REIMBURSE_ID } from './lib/config.js'
import { authHeaders, setupToken } from './lib/auth.js'

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    'http_req_duration{name:POST /api/reimburse/query}': ['p(95)<800'],
    'http_req_duration{name:GET /api/reimburse/{id}}': ['p(95)<500'],
    'http_req_duration{name:GET /api/reimburse/countByState}': ['p(95)<500'],
    'http_req_duration{name:GET /api/reimburse/totalAmountGroupByMonth}': ['p(95)<500'],
  },
}

export function setup() {
  return { token: setupToken() }
}

export default function (data) {
  const headers = {
    ...authHeaders(data.token),
    'Content-Type': 'application/json',
  }

  const pageSize = 20
  const queryRes = http.post(
    `${BASE_URL}/api/reimburse/query`,
    JSON.stringify({
      pageIndex: 0,
      pageSize,
      sorts: [{ field: 'reimburseDate', direction: 'desc' }],
    }),
    { headers, tags: { name: 'POST /api/reimburse/query' } },
  )
  check(queryRes, {
    '报销单查询成功': (r) => r.status === 200,
    '报销单返回分页结构': (r) => {
      try {
        const body = r.json()
        return Array.isArray(body.data.items) && body.data.items.length <= pageSize
      } catch {
        return false
      }
    },
  })

  if (REIMBURSE_ID > 0) {
    const detailRes = http.get(`${BASE_URL}/api/reimburse/${REIMBURSE_ID}`, {
      headers: authHeaders(data.token),
      tags: { name: 'GET /api/reimburse/{id}' },
    })
    check(detailRes, { '报销单详情成功': (r) => r.status === 200 })
  }

  const countRes = http.get(`${BASE_URL}/api/reimburse/countByState`, {
    headers: authHeaders(data.token),
    tags: { name: 'GET /api/reimburse/countByState' },
  })
  check(countRes, { '报销单状态统计成功': (r) => r.status === 200 })

  const amountRes = http.get(`${BASE_URL}/api/reimburse/totalAmountGroupByMonth`, {
    headers: authHeaders(data.token),
    tags: { name: 'GET /api/reimburse/totalAmountGroupByMonth' },
  })
  check(amountRes, {
    '报销单金额统计成功': (r) => r.status === 200 && Array.isArray(r.json().data),
  })

  sleep(1)
}
