<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// 人机验证：Google reCAPTCHA v2 或 Cloudflare Turnstile。验证结果一次有效，使用后需调用 reset 重新验证。
const props = defineProps<{ siteKey: string; type?: string }>()
const token = defineModel<string>({ required: true })
const { locale } = useI18n()
const box = ref<HTMLElement | null>(null)
const turnstile = props.type === 'turnstile'
let widget: number | string | null = null

interface Widget {
  render: (el: HTMLElement, opt: Record<string, unknown>) => number | string
  reset: (id?: number | string) => void
}
declare global {
  interface Window {
    grecaptcha?: Widget
    turnstile?: Widget
    __gvCaptchaReady?: () => void
  }
}

const api = () => (turnstile ? window.turnstile : window.grecaptcha)

let loading: Promise<void> | null = null
function loadScript(): Promise<void> {
  if (api()?.render) return Promise.resolve()
  if (loading) return loading
  loading = new Promise((resolve) => {
    window.__gvCaptchaReady = () => resolve()
    const s = document.createElement('script')
    s.src = turnstile
      ? 'https://challenges.cloudflare.com/turnstile/v0/api.js?onload=__gvCaptchaReady&render=explicit'
      : `https://www.recaptcha.net/recaptcha/api.js?onload=__gvCaptchaReady&render=explicit&hl=${encodeURIComponent(locale.value)}`
    s.async = true
    document.head.appendChild(s)
  })
  return loading
}

onMounted(async () => {
  await loadScript()
  const w = api()
  if (!box.value || !w) return
  const opt: Record<string, unknown> = {
    sitekey: props.siteKey,
    callback: (v: string) => (token.value = v),
    'expired-callback': () => (token.value = ''),
  }
  if (turnstile) {
    opt['error-callback'] = () => (token.value = '')
    opt.language = locale.value.toLowerCase()
  }
  widget = w.render(box.value, opt)
})

function reset() {
  token.value = ''
  if (widget !== null) api()?.reset(widget)
}
defineExpose({ reset })
</script>

<template>
  <div ref="box" :class="turnstile ? 'min-h-[65px]' : 'min-h-[78px]'" />
</template>
