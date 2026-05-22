import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { login as loginApi } from '../api/auth'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const isLoggedIn = computed(() => Boolean(token.value))

  async function doLogin(username, password) {
    const res = await loginApi({ username, password })
    const nextToken = res.data?.token || res.token || ''

    if (!nextToken) {
      throw new Error('Token missing')
    }

    token.value = nextToken
    localStorage.setItem('token', nextToken)
  }

  function logout() {
    token.value = ''
    localStorage.removeItem('token')
  }

  return { token, isLoggedIn, doLogin, logout }
})
