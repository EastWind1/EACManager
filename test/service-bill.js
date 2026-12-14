// 服务单查询相关接口：列表查询、详情、负责人候选
import http from 'k6/http'
import { check, sleep } from 'k6'
import { BASE_URL, SERVICE_BILL_ID } from './lib/config.js'
import { authHeaders, setupToken } from './lib/auth.js'

export const options = {
  vus: 10,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    'http_req_duration{name:POST /api/serviceBill/query}': ['p(95)<800'],
    'http_req_duration{name:GET /api/serviceBill/assignees}': ['p(95)<500'],
    'http_req_duration{name:GET /api/serviceBill/{id}}': ['p(95)<500'],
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
    `${BASE_URL}/api/serviceBill/query`,
    JSON.stringify({
      pageIndex: 0,
      pageSize,
      sorts: [{ field: 'orderDate', direction: 'desc' }],
    }),
    { headers, tags: { name: 'POST /api/serviceBill/query' } },
  )
  check(queryRes, {
    '列表查询成功': (r) => r.status === 200,
    '列表返回分页结构': (r) => {
      try {
        const body = r.json()
        return Array.isArray(body.data.items) && body.data.items.length <= pageSize
      } catch {
        return false
      }
    },
  })

  const assigneeRes = http.get(`${BASE_URL}/api/serviceBill/assignees`, {
    headers: authHeaders(data.token),
    tags: { name: 'GET /api/serviceBill/assignees' },
  })
  check(assigneeRes, { '负责人候选查询成功': (r) => r.status === 200 })

  // 详情需要真实单据 id，通过 SERVICE_BILL_ID 指定
  if (SERVICE_BILL_ID > 0) {
    const detailRes = http.get(`${BASE_URL}/api/serviceBill/${SERVICE_BILL_ID}`, {
      headers: authHeaders(data.token),
      tags: { name: 'GET /api/serviceBill/{id}' },
    })
    check(detailRes, { '详情查询成功': (r) => r.status === 200 })
  }

  sleep(1)
}
