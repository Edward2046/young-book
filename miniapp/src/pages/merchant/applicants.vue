<template>
  <view class="container">
    <view class="order-card">
      <view class="order-title">{{ order.title || '商单申请' }}</view>
      <view class="order-meta">
        <text>{{ categoryLabel(order.category) }}</text>
        <text>¥{{ formatBudget(order.budget) }}</text>
        <text>{{ formatDate(order.deadline) }}</text>
      </view>
    </view>

    <view v-if="applications.length">
      <view v-for="item in applications" :key="item.id" class="app-card">
        <view class="app-header">
          <view class="user-box">
            <image class="avatar" :src="bloggerAvatar(item)" mode="aspectFill" />
            <view>
              <view class="nickname">{{ bloggerName(item) }}</view>
              <view class="apply-time">申请时间：{{ formatDateTime(item.created_at) }}</view>
            </view>
          </view>
          <text class="status-badge" :style="{ background: appStatusColor(item.status) }">{{ appStatusLabel(item.status) }}</text>
        </view>

        <view class="message-box">
          <view class="message-label">申请留言</view>
          <view class="message-text">{{ item.message || '申请人未填写留言' }}</view>
        </view>

        <view v-if="item.status === 'confirmed'" class="profile-box">
          <view class="profile-title">博主资料</view>
          <view class="profile-grid">
            <view class="profile-item"><text class="profile-label">平台</text><text class="profile-value">{{ profileValue(item, 'platform') }}</text></view>
            <view class="profile-item"><text class="profile-label">粉丝</text><text class="profile-value">{{ profileValue(item, 'followers_count') }}</text></view>
            <view class="profile-item"><text class="profile-label">城市</text><text class="profile-value">{{ profileValue(item, 'city') }}</text></view>
            <view class="profile-item"><text class="profile-label">标签</text><text class="profile-value">{{ profileValue(item, 'tags') }}</text></view>
          </view>
        </view>

        <button v-if="item.status === 'pending'" class="confirm-btn" :disabled="confirmingId === item.id" @tap="handleConfirm(item.id)">
          {{ confirmingId === item.id ? '确认中...' : '确认接单' }}
        </button>
      </view>
    </view>

    <view v-else class="empty-card">
      <view class="empty-icon">🙋</view>
      <view class="empty-title">暂无申请</view>
      <view class="empty-desc">达人申请后会展示在这里</view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { api, type OrderApplicationItem } from '../../utils/request'

const orderId = ref(0)
const confirmingId = ref(0)
const hasShownOnce = ref(false)
const applications = ref<OrderApplicationItem[]>([])
const order = reactive<Record<string, any>>({
  title: '',
  category: '',
  budget: 0,
  deadline: '',
})

const categoryMap: Record<string, string> = {
  restaurant: '餐饮',
  hotel: '住宿',
  beauty: '美妆',
  entertainment: '娱乐',
  other: '其他',
}

function normalizeOrder(payload: any) {
  return payload?.data || payload || {}
}

function normalizeList(payload: any): OrderApplicationItem[] {
  const source = payload?.data ?? payload
  if (Array.isArray(source)) return source
  return source?.list || source?.items || source?.records || []
}

function categoryLabel(value?: string) {
  return categoryMap[value || ''] || '其他'
}

function formatBudget(value?: number) {
  const amount = Number(value || 0)
  return Number.isInteger(amount) ? String(amount) : amount.toFixed(2)
}

function formatDate(value?: string) {
  return value ? `${value}`.slice(0, 10) : '待定'
}

function formatDateTime(value?: string) {
  return value ? `${value}`.replace('T', ' ').slice(0, 16) : '--'
}

function bloggerName(item: Record<string, any>) {
  return item.blogger?.nickname || item.nickname || `博主 #${item.blogger_id || '--'}`
}

function bloggerAvatar(item: Record<string, any>) {
  return item.blogger?.avatar || item.avatar || '/static/default-avatar.png'
}

function appStatusLabel(value?: string) {
  return {
    pending: '待确认',
    confirmed: '已确认',
    rejected: '已拒绝',
  }[value || ''] || '未知状态'
}

function appStatusColor(value?: string) {
  return {
    pending: '#e6a23c',
    confirmed: '#67c23a',
    rejected: '#f56c6c',
  }[value || ''] || '#909399'
}

function profileValue(item: Record<string, any>, key: string) {
  const source = item.blogger_profile || item.blogger || {}
  const value = source[key]
  return value || '未填写'
}

async function loadData() {
  if (!orderId.value) return
  try {
    const [orderRes, applicationsRes] = await Promise.all([
      api.getOrder(orderId.value),
      api.listOrderApplications(orderId.value),
    ])
    Object.assign(order, normalizeOrder(orderRes))
    applications.value = normalizeList(applicationsRes)
  } catch {
    uni.showToast({ title: '加载失败', icon: 'none' })
  }
}

async function handleConfirm(appId: number) {
  confirmingId.value = appId
  try {
    await api.confirmApplication(appId)
    uni.showToast({ title: '确认成功', icon: 'success' })
    loadData()
  } catch {
    uni.showToast({ title: '确认失败', icon: 'none' })
  } finally {
    confirmingId.value = 0
  }
}

onLoad((options) => {
  orderId.value = Number(options?.order_id || 0)
  loadData()
})

onShow(() => {
  if (!orderId.value) return
  if (!hasShownOnce.value) {
    hasShownOnce.value = true
    return
  }
  loadData()
})
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx; }
.order-card, .app-card, .empty-card { background: #fff; border-radius: 20rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.order-card { padding: 28rpx; margin-bottom: 20rpx; }
.order-title { font-size: 32rpx; font-weight: 700; color: #303133; }
.order-meta { display: flex; flex-wrap: wrap; gap: 16rpx; color: #909399; font-size: 24rpx; margin-top: 14rpx; }
.app-card { padding: 28rpx; margin-bottom: 20rpx; }
.app-header { display: flex; justify-content: space-between; gap: 16rpx; }
.user-box { display: flex; gap: 16rpx; align-items: center; flex: 1; }
.avatar { width: 88rpx; height: 88rpx; border-radius: 50%; background: #f5f7fa; }
.nickname { font-size: 30rpx; font-weight: 700; color: #303133; }
.apply-time { font-size: 22rpx; color: #909399; margin-top: 8rpx; }
.status-badge { color: #fff; font-size: 22rpx; padding: 8rpx 18rpx; border-radius: 24rpx; height: fit-content; }
.message-box, .profile-box { margin-top: 20rpx; padding: 22rpx; border-radius: 16rpx; background: #f8f8fc; }
.message-label, .profile-title { font-size: 24rpx; color: #764ba2; font-weight: 700; margin-bottom: 10rpx; }
.message-text { font-size: 26rpx; color: #606266; line-height: 1.7; }
.profile-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16rpx; }
.profile-item { background: #fff; border-radius: 14rpx; padding: 16rpx; }
.profile-label { display: block; font-size: 22rpx; color: #909399; }
.profile-value { display: block; margin-top: 6rpx; font-size: 26rpx; color: #303133; word-break: break-all; }
.confirm-btn { width: 100%; height: 84rpx; line-height: 84rpx; border-radius: 42rpx; border: none; margin-top: 24rpx; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; font-size: 28rpx; }
.confirm-btn::after { border: none; }
.empty-card { padding: 80rpx 32rpx; text-align: center; }
.empty-icon { font-size: 88rpx; }
.empty-title { font-size: 32rpx; color: #303133; font-weight: 700; margin-top: 18rpx; }
.empty-desc { font-size: 24rpx; color: #909399; margin-top: 8rpx; }
</style>
