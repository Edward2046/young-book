<template>
  <view class="container">
    <view class="user-header">
      <view class="avatar-wrap">
        <image class="avatar" :src="userInfo.avatar || '/static/default-avatar.png'" mode="aspectFill" />
      </view>
      <view class="user-info">
        <view class="nickname">{{ userInfo.nickname || '未设置昵称' }}</view>
        <view class="role-tag">{{ userInfo.role === 'merchant' ? '🏪 商家' : '✍️ 博主' }}</view>
      </view>
    </view>

    <view v-if="userInfo.role === 'blogger'" class="verify-card" @tap="goVerifyStatus">
      <view class="verify-left">
        <view class="verify-icon">{{ verifyIcon }}</view>
        <view>
          <view class="verify-title">实名认证</view>
          <view class="verify-sub">{{ verifySubtitle }}</view>
        </view>
      </view>
      <view class="verify-arrow">›</view>
    </view>

    <view class="menu-card">
      <view v-if="userInfo.role === 'blogger'" class="menu-item" @tap="goVerify">
        <text class="menu-icon">📋</text>
        <text class="menu-label">实名认证提交</text>
        <text class="menu-arrow">›</text>
      </view>
      <view v-if="userInfo.role === 'blogger'" class="menu-item" @tap="goVerifyStatus">
        <text class="menu-icon">🛡️</text>
        <text class="menu-label">认证状态</text>
        <text class="menu-arrow">›</text>
      </view>
      <view v-if="userInfo.role === 'blogger'" class="menu-item" @tap="goProfile">
        <text class="menu-icon">🌟</text>
        <text class="menu-label">博主资料</text>
        <text class="menu-arrow">›</text>
      </view>
      <view v-if="userInfo.role === 'blogger'" class="menu-item" @tap="goApplications">
        <text class="menu-icon">📝</text>
        <text class="menu-label">我的接单</text>
        <text class="menu-arrow">›</text>
      </view>
      <view v-if="userInfo.role === 'merchant'" class="menu-item" @tap="goPostOrder">
        <text class="menu-icon">📋</text>
        <text class="menu-label">发布商单</text>
        <text class="menu-arrow">›</text>
      </view>
      <view v-if="userInfo.role === 'merchant'" class="menu-item" @tap="goMerchantOrders">
        <text class="menu-icon">📦</text>
        <text class="menu-label">我的商单</text>
        <text class="menu-arrow">›</text>
      </view>
      <view class="menu-item" @tap="handleLogout">
        <text class="menu-icon">🚪</text>
        <text class="menu-label">退出登录</text>
        <text class="menu-arrow">›</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/request'

const userInfo = ref<any>({ role: uni.getStorageSync('role') || 'blogger' })
const bloggerProfile = ref<any>(null)

const verifyIcon = computed(() => {
  const s = bloggerProfile.value?.verify_status
  if (s === 'approved') return '✅'
  if (s === 'pending') return '⏳'
  if (s === 'rejected') return '❌'
  return '📋'
})

const verifySubtitle = computed(() => {
  const s = bloggerProfile.value?.verify_status
  if (s === 'approved') return '已认证，可接单'
  if (s === 'pending') return '审核中...'
  if (s === 'rejected') return '已拒绝，点击查看详情'
  return '未认证，点击去认证'
})

async function loadData() {
  try {
    const res: any = await api.getUserProfile()
    userInfo.value = { ...(res.data || {}), role: res.data?.role || userInfo.value.role || 'blogger' }
    if (userInfo.value.role === 'blogger') {
      const bRes: any = await api.getBloggerProfile()
      bloggerProfile.value = bRes.data || null
    } else {
      bloggerProfile.value = null
    }
  } catch {}
}

function goVerify() { uni.navigateTo({ url: '/pages/blogger/verify' }) }
function goVerifyStatus() { uni.navigateTo({ url: '/pages/blogger/verify-status' }) }
function goProfile() { uni.navigateTo({ url: '/pages/blogger/profile' }) }
function goApplications() { uni.navigateTo({ url: '/pages/blogger/applications' }) }
function goPostOrder() { uni.navigateTo({ url: '/pages/merchant/post' }) }
function goMerchantOrders() { uni.navigateTo({ url: '/pages/merchant/orders' }) }

function handleLogout() {
  uni.showModal({
    title: '提示',
    content: '确认退出登录？',
    success: (res) => {
      if (res.confirm) {
        uni.removeStorageSync('token')
        uni.removeStorageSync('role')
        uni.reLaunch({ url: '/pages/login/index' })
      }
    },
  })
}

onShow(loadData)
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; }
.user-header { background: linear-gradient(135deg, #667eea, #764ba2); padding: 60rpx 32rpx 40rpx; display: flex; align-items: center; gap: 28rpx; }
.avatar { width: 120rpx; height: 120rpx; border-radius: 50%; border: 4rpx solid rgba(255,255,255,0.5); }
.nickname { font-size: 36rpx; font-weight: 700; color: #fff; margin-bottom: 10rpx; }
.role-tag { font-size: 24rpx; color: rgba(255,255,255,0.85); background: rgba(255,255,255,0.2); padding: 4rpx 16rpx; border-radius: 20rpx; display: inline-block; }
.verify-card { margin: 24rpx; background: #fff; border-radius: 20rpx; padding: 28rpx 32rpx; display: flex; align-items: center; justify-content: space-between; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.verify-left { display: flex; align-items: center; gap: 20rpx; }
.verify-icon { font-size: 48rpx; }
.verify-title { font-size: 30rpx; font-weight: 600; color: #303133; }
.verify-sub { font-size: 24rpx; color: #909399; margin-top: 4rpx; }
.verify-arrow { font-size: 40rpx; color: #c0c4cc; }
.menu-card { margin: 0 24rpx; background: #fff; border-radius: 20rpx; overflow: hidden; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.menu-item { display: flex; align-items: center; padding: 32rpx; border-bottom: 1rpx solid #f5f7fa; gap: 20rpx; }
.menu-item:last-child { border-bottom: none; }
.menu-icon { font-size: 36rpx; }
.menu-label { flex: 1; font-size: 30rpx; color: #303133; }
.menu-arrow { font-size: 36rpx; color: #c0c4cc; }
</style>
