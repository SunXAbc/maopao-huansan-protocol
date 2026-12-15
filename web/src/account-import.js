const validLogin = (s) =>
  /^[a-zA-Z0-9_@.+\u3400-\u9fff-]{1,64}$/.test(s) && new TextEncoder().encode(s).length <= 128
const validPassword = (s) => s.length > 0 && s.length <= 127 && !/[\u0000-\u001f\u007f-\u009f]/.test(s)

export function parseAccounts(text, existing = []) {
  const seen = new Set(existing.map((a) => a.Login.toLowerCase()))
  return text
    .replace(/^\uFEFF/, '')
    .split(/\r?\n/)
    .flatMap((raw, index) => {
      if (!raw.trim()) return []
      const match = /^(.*?)---(-?)(.*)$/.exec(raw)
      const Login = (match ? match[1] : raw).trim()
      const Password = match?.[3] || ''
      if (
        ['账号', '冒泡账号', 'login'].includes(Login.toLowerCase()) &&
        (!match || ['密码', 'password'].includes(Password.trim().toLowerCase()))
      )
        return []
      const reason = !match
        ? '格式有误，请使用 账号---密码'
        : !validLogin(Login)
          ? '格式有误，请检查账号名'
          : !validPassword(Password)
            ? '格式有误，密码须为 1–127 个字符，不能含控制字符'
            : seen.has(Login.toLowerCase())
              ? '账号重复，跳过此行'
              : ''
      if (!reason) seen.add(Login.toLowerCase())
      return [{ Login, Password, line: index + 1, reason }]
    })
}
