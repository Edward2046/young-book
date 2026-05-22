<template>
  <view class="container">
    <view v-if="order.id" class="hero-card">
      <view class="hero-top">
        <view class="hero-title">{{ order.title }}</view>
        <text class="status-badge" :style="{ background: statusColor(order.status) }">{{ statusLabel(order.status) }}</text>
      </view>
      <view class="hero-meta">
        <text class="category-tag">{{ categoryLabel(order.category) }}</text>
        <text class="hero-city">{{ order.city || '城市待定' }}</text>
      </view>
      <view class="hero-budget">¥{{ formatBudget(order.budget) }}</view>
      <view class="hero-deadline">截止时间：{{ formatDate(order.deadline) }}</view>
    </view>

    <view class="info-card">
      <view class="section-title">商单信息</view>
      <view class="info-row"><text class="label">商家名称</text><text class="value">{{ merchantName }}</text></view>
      <view class="info-row"><text class="label">商单类型</text><text class="value">{{ categoryLabel(order.category) }}</text></view>
      <view class="info-row"><text class="label">所在城市</text><text class="value">{{ order.city || '待定' }}</text></view>
      <view class="info-row"><text class="label">详细地址</text><text class="value value-multiline">{{ order.location || '商家暂未填写' }}</text></view>
      <view class="info-row"><text class="label">笔记要求</text><text class="value value-multiline">{{ order.requirements || '暂无特殊要求' }}</text></view>
      <view class="info-row info-block">
        <text class="label">详细描述</text>
        <text class="value value-block">{{ order.description || '商家暂未补充详情' }}</text>
      </view>
    </view>

    <view class="action-bar">
      <button v-if="showApplyButton" class="primary-btn" :disabled="submitting || hasApplied" @tap="openApplyDialog">
        {{ hasApplied ? '已申请' : submitting ? '提交中...' : '立即接单' }}
      </button>
      <button v-else-if="showMerchantButton" class="primary-btn" @tap="goApplicants">查看申请</button>
      <button v-else-if="role === 'blogger' && !isApprovedBlogger" class="ghost-btn" disabled>认证通过后可接单</button>
    </view>

    <view v-if="showApplyPopup" class="dialog-mask" @tap="closeApplyDialog">
      <view class="dialog-card" @tap.stop>
        <view class="dialog-title">申请接单</view>
        <textarea v-model="applyMessage" class="dialog-textarea" maxlength="200" placeholder="简单介绍你的优势、擅长方向或合作想法" />
        <view class="dialog-actions">
          <button class="cancel-btn" @tap="closeApplyDialog">取消</button>
          <button class="confirm-btn" :disabled="submitting" @tap="submitApply">确认申请</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/request'

const role = ref(uni.getStorageSync('role') || '')
const orderId = ref(0)
const loading = ref(false)
const submitting = ref(false)
const hasShownOnce = ref(false)
const showApplyPopup = ref(false)
const hasApplied = ref(false)
const isApprovedBlogger = ref(false)
const currentUserId = ref(0)
const applyMessage = ref('')

const order = reactive<Record<string, any>>({
  id: 0,
  title: '',
  category: '',
  city: '',
  location: '',
  budget: 0,
  deadline: '',
  requirements: '',
  description: '',
  status: 'open',
})

const categoryMap: Record<string, string> = {
  restaurant: '餐饮',
  hotel: '住宿',
  beauty: '美妆',
  entertainment: '娱乐',
  other: '其他',
}

const merchantName = computed(() => order.merchant_name || order.merchant?.nickname || order.merchant?.name || '商家未公开')
const isMerchantOwner = computed(() => role.value === 'merchant' && Number(order.merchant_id || 0) === Number(currentUserId.value || 0))
const showApplyButton = computed(() => role.value === 'blogger' && isApprovedBlogger.value && order.status === 'open')
const showMerchantButton = computed(() => isMerchantOwner.value)

function normalizeOrder(payload: any) {
  return payload?.data || payload || {}
}

function normalizeApplications(payload: any): any[] {
  const source = payload?.data ?? payload
  if (Array.isArray(source)) return source
  return source?.list || source?.items || source?.records || []
}

function categoryLabel(value?: string) {
  return categoryMap[value || ''] || '其他'
}

function statusLabel(value?: string) {
  return {
    open: '招募中',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消',
  }[value || ''] || '未知状态'
}

function statusColor(value?: string) {
  return {
    open: '#67c23a',
    in_progress: '#e6a23c',
    completed: '#909399',
    cancelled: '#f56c6c',
  }[value || ''] || '#909399'
}

function formatBudget(value?: number) {
  const amount = Number(value || 0)
  return Number.isInteger(amount) ? String(amount) : amount.toFixed(2)
}

function formatDate(value?: string) {
  return value ? `${value}`.slice(0, 10) : '待定'
}

async function loadUserState() {
  role.value = uni.getStorageSync('role') || ''
  if (!role.value) return

  try {
    const userRes: any = await api.getUserProfile()
    currentUserId.value = Number(userRes.data?.id || 0)
  } catch {}

  if (role.value === 'blogger') {
    try {
      const [profileRes, applicationsRes]: any = await Promise.all([
        api.getBloggerProfile(),
        api.listMyApplications(),
      ])
      isApprovedBlogger.value = profileRes.data?.verify_status === 'approved'
      const myApplications = normalizeApplications(applicationsRes)
      hasApplied.value = myApplications.some((item) => Number(item.order_id || item.order?.id) === orderId.value)
    } catch {
      isApprovedBlogger.value = false
      hasApplied.value = false
    }
  }
}

async function loadOrderDetail() {
  if (!orderId.value || loading.value) return
  loading.value = true
  try {
    const res = await api.getOrder(orderId.value)
    Object.assign(order, normalizeOrder(res))
  } catch {
    uni.showToast({ title: '加载详情失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

async function loadData() {
  await Promise.all([loadOrderDetail(), loadUserState()])
}

function openApplyDialog() {
  if (hasApplied.value) return
  showApplyPopup.value = true
}

function closeApplyDialog() {
  showApplyPopup.value = false
}

async function submitApply() {
  if (!orderId.value || submitting.value) return
  submitting.value = true
  try {
    await api.applyOrder(orderId.value, { message: applyMessage.value.trim() || undefined })
    hasApplied.value = true
    showApplyPopup.value = false
    applyMessage.value = ''
    uni.showToast({ title: '申请已提交', icon: 'success' })
  } catch {
    uni.showToast({ title: '申请失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

function goApplicants() {
  uni.navigateTo({ url: `/pages/merchant/applicants?order_id=${orderId.value}` })
}

onLoad((options) => {
  orderId.value = Number(options?.id || 0)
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
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx 24rpx 140rpx; }
.hero-card, .info-card, .dialog-card { background: #fff; border-radius: 20rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.hero-card { padding: 32rpx; background: linear-gradient(135deg, rgba(102,126,234,0.12), rgba(118,75,162,0.12)), #fff; }
.hero-top { display: flex; justify-content: space-between; gap: 16rpx; }
.hero-title { flex: 1; font-size: 36rpx; font-weight: 700; color: #303133; line-height: 1.5; }
.status-badge { color: #fff; font-size: 22rpx; padding: 8rpx 18rpx; border-radius: 24rpx; height: fit-content; }
.hero-meta { display: flex; align-items: center; gap: 12rpx; margin-top: 16rpx; }
.category-tag { background: #f3f0ff; color: #764ba2; font-size: 22rpx; padding: 6rpx 16rpx; border-radius: 24rpx; }
.hero-city, .hero-deadline { color: #606266; font-size: 24rpx; }
.hero-budget { font-size: 44rpx; color: #f56c6c; font-weight: 700; margin-top: 24rpx; }
.hero-deadline { margin-top: 10rpx; }
.info-card { padding: 32rpx; margin-top: 24rpx; }
.section-title { font-size: 32rpx; font-weight: 700; color: #303133; margin-bottom: 20rpx; }
.info-row { display: flex; justify-content: space-between; gap: 24rpx; padding: 20rpx 0; border-bottom: 1rpx solid #f5f7fa; }
.info-row:last-child { border-bottom: none; }
.info-block { display: block; }
.label { min-width: 140rpx; color: #909399; font-size: 26rpx; }
.value { flex: 1; text-align: right; color: #303133; font-size: 28rpx; }
.value-multiline { text-align: right; line-height: 1.6; }
.value-block { display: block; color: #303133; font-size: 28rpx; line-height: 1.7; margin-top: 14rpx; }
.action-bar { position: fixed; left: 24rpx; right: 24rpx; bottom: 24rpx; }
.primary-btn, .ghost-btn { width: 100%; height: 92rpx; line-height: 92rpx; border-radius: 46rpx; border: none; font-size: 32rpx; }
.primary-btn { background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; }
.ghost-btn { background: #fff; color: #909399; }
.primary-btn::after, .ghost-btn::after, .cancel-btn::after, .confirm-btn::after { border: none; }
.dialog-mask { position: fixed; inset: 0; background: rgba(0,0,0,0.45); display: flex; align-items: flex-end; justify-content: center; padding: 24rpx; }
.dialog-card { width: 100%; padding: 32rpx; }
.dialog-title { font-size: 32rpx; color: #303133; font-weight: 700; margin-bottom: 20rpx; }
.dialog-textarea { width: 100%; height: 220rpx; background: #f5f7fa; border-radius: 16rpx; padding: 20rpx 24rpx; box-sizing: border-box; font-size: 28rpx; }
.dialog-actions { display: flex; gap: 16rpx; margin-top: 24rpx; }
.cancel-btn, .confirm-btn { flex: 1; height: 84rpx; line-height: 84rpx; border-radius: 42rpx; border: none; font-size: 28rpx; }
.cancel-btn { background: #f5f7fa; color: #606266; }
.confirm-btn { background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; }
</style>
