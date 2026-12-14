// 登录接口：POST /api/user/token（密码校验走 bcrypt，属于 CPU 密集型接口）
import http from 'k6/http'
import { check, sleep } from 'k6'
import { BASE_URL, USERNAME, PASSWORD } from './lib/config.js'

export const options = {
  vus: 5,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    'http_req_duration{name:POST /api/user/token}': ['p(95)<1500'],
  },
}

export default function () {
  const res = http.post(
    `${BASE_URL}/api/user/token`,
    JSON.stringify({ username: USERNAME, password: PASSWORD }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'POST /api/user/token' },
    },
  )

  check(res, {
    '登录成功': (r) => r.status === 200,
    '返回 token cookie': (r) => Boolean(r.cookies['X-Auth-Token']?.length),
  })

  sleep(1)
}
