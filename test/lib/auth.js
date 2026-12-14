import http from 'k6/http'
import { BASE_URL, USERNAME, PASSWORD } from './config.js'

// 后端只认 X-Auth-Token cookie，且 Set-Cookie 带 Secure；
// 脚本从登录响应中取出 token 后手动回填，避免 http 环境下 cookie jar 丢弃。
export function authHeaders(token) {
  return { Cookie: `X-Auth-Token=${token}` }
}

export function login() {
  const res = http.post(
    `${BASE_URL}/api/user/token`,
    JSON.stringify({ username: USERNAME, password: PASSWORD }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { name: 'POST /api/user/token' },
    },
  )
  const cookies = res.cookies['X-Auth-Token']
  if (res.status !== 200 || !cookies || cookies.length === 0) {
    return null
  }
  return cookies[0].value
}

// setup() 中调用，所有 VU 共享同一个 token，避免 bcrypt 登录开销干扰目标接口。
export function setupToken() {
  const token = login()
  if (!token) {
    throw new Error('登录失败，请检查 BASE_URL / USERNAME / PASSWORD')
  }
  return token
}
