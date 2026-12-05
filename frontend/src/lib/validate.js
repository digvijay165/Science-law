// Form checks that mirror the backend rules, so users see problems before submitting.
// The backend still validates everything again – never trust the browser alone.
// Each check returns null (ok) or [english, hindi].

export const rules = {
  required: (v) => (String(v ?? '').trim() ? null : ['This field is required.', 'यह जानकारी ज़रूरी है।']),
  email: (v) => (/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(String(v).trim()) ? null : ['Enter a valid email address.', 'सही ईमेल पता लिखें।']),
  password: (v) =>
    String(v).length >= 10 && /[A-Za-z]/.test(v) && /\d/.test(v) && String(v).length <= 128
      ? null
      : ['Use at least 10 characters with a letter and a number.', 'कम से कम 10 अक्षर, जिनमें एक अक्षर और एक अंक हो।'],
  phone: (v) => (!v || /^[6-9]\d{9}$/.test(v) ? null : ['Enter a 10-digit mobile number.', '10 अंकों का मोबाइल नंबर लिखें।']),
  max: (n) => (v) => (String(v ?? '').length <= n ? null : [`Maximum ${n} characters.`, `अधिकतम ${n} अक्षर।`]),
  min: (n) => (v) => (String(v ?? '').trim().length >= n ? null : [`At least ${n} characters.`, `कम से कम ${n} अक्षर।`]),
  url: (v) => (!v || /^https?:\/\/[^\s]+$/i.test(v) ? null : ['Enter a full link starting with https://', 'https:// से शुरू होने वाला पूरा लिंक लिखें।']),
  number: (min, max) => (v) => {
    if (v === '' || v == null) return null
    const n = Number(v)
    return Number.isFinite(n) && n >= min && n <= max ? null : [`Enter a number between ${min} and ${max}.`, `${min} से ${max} के बीच संख्या लिखें।`]
  },
}

// validate({email: [rules.required, rules.email]}, values) -> { email: ['..','..'] } or {}
export function validate(schema, values) {
  const errors = {}
  for (const [field, checks] of Object.entries(schema)) {
    for (const check of checks) {
      const e = check(values[field])
      if (e) {
        errors[field] = e
        break
      }
    }
  }
  return errors
}
