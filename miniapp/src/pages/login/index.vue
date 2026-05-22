<template>
  <view class="container">
    <view class="hero">
      <view class="logo">📖</view>
      <view class="app-name">Young Book</view>
      <view class="app-desc">达人接单发笔记平台</view>
    </view>

    <view class="role-section">
      <view class="section-title">我的身份</view>
      <view class="role-list">
        <view class="role-item" :class="{ active: role === 'blogger' }" @tap="role = 'blogger'">
          <view class="role-emoji">✍️</view>
          <view class="role-name">我是博主</view>
          <view class="role-desc">浏览商单，接单赚钱</view>
        </view>
        <view class="role-item" :class="{ active: role === 'merchant' }" @tap="role = 'merchant'">
          <view class="role-emoji">🏪</view>
          <view class="role-name">我是商家</view>
          <view class="role-desc">发布商单，寻找达人</view>
        </view>
      </view>
    </view>

    <view class="btn-wrap">
      <button class="login-btn" :disabled="loading" @tap="handleLogin">
        {{ loading ? '登录中...' : '微信一键登录' }}
      </button>
      <view class="agreement">登录即代表同意 <text class="link">《用户协议》</text> 和 <text class="link">《隐私政策》</text></view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { api } from '../../utils/request'

const role = ref('blogger')
const loading = ref(false)

async function getLoginCode() {
  // #ifdef MP-WEIXIN
  const loginRes = await new Promise<any>((resolve, reject) => {
    uni.login({ provider: 'weixin', success: resolve, fail: reject })
  })
  return loginRes.code as string
  // #endif

  // #ifndef MP-WEIXIN
  return 'h5-debug-code'
  // #endif
}

async function handleLogin() {
  loading.value = true
  try {
    const code = await getLoginCode()
    const res: any = await api.login({ code, role: role.value })
    if (res.data?.token) {
      uni.setStorageSync('token', res.data.token)
      uni.setStorageSync('role', role.value)
      uni.reLaunch({ url: '/pages/index/index' })
      return
    }
    throw new Error('missing token')
  } catch (e) {
    uni.showToast({ title: '登录失败，请重试', icon: 'none' })
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.container { min-height: 100vh; background: linear-gradient(160deg, #667eea 0%, #764ba2 60%, #f5f7fa 60%); display: flex; flex-direction: column; padding: 0 40rpx 60rpx; }
.hero { padding: 120rpx 0 60rpx; text-align: center; }
.logo { font-size: 100rpx; }
.app-name { font-size: 52rpx; font-weight: 800; color: #fff; margin: 16rpx 0 10rpx; }
.app-desc { font-size: 28rpx; color: rgba(255,255,255,0.85); }
.role-section { background: #fff; border-radius: 24rpx; padding: 36rpx 32rpx; margin-bottom: 32rpx; box-shadow: 0 8rpx 40rpx rgba(0,0,0,0.12); }
.section-title { font-size: 28rpx; color: #909399; margin-bottom: 24rpx; }
.role-list { display: flex; gap: 20rpx; }
.role-item { flex: 1; border: 3rpx solid #e4e7ed; border-radius: 16rpx; padding: 28rpx 20rpx; text-align: center; transition: all 0.2s; }
.role-item.active { border-color: #764ba2; background: #f3f0ff; }
.role-emoji { font-size: 52rpx; margin-bottom: 12rpx; }
.role-name { font-size: 30rpx; font-weight: 700; color: #303133; margin-bottom: 6rpx; }
.role-desc { font-size: 22rpx; color: #909399; }
.role-item.active .role-name { color: #764ba2; }
.btn-wrap { margin-top: auto; }
.login-btn { width: 100%; height: 96rpx; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; font-size: 34rpx; font-weight: 700; border-radius: 48rpx; border: none; letter-spacing: 2rpx; }
.login-btn::after { border: none; }
.agreement { text-align: center; font-size: 22rpx; color: #909399; margin-top: 20rpx; }
.link { color: #764ba2; }
</style>
